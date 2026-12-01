package catalog

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// SearchThreshold is the minimum pg_trgm word_similarity for a fuzzy match.
// Measured on the seed: every intended match of a 1-2 letter typo scores >= 0.571
// ("mario cart", "mincraft", "cybrpunk"), while unrelated names stay <= 0.5.
// Postgres' default (0.6) would miss those typos.
const SearchThreshold = "0.5"

// Store runs the catalog SQL. It does no validation; Service does that first.
type Store struct{ db *pgxpool.Pool }

func NewStore(db *pgxpool.Pool) *Store { return &Store{db: db} }

// ListParams are validated listing parameters (see Service.List).
type ListParams struct {
	Platforms, Regions, Kinds []string
	Slugs                     []string // only these products (homepage blocks ask for cards by slug)
	MinPrice, MaxPrice        *int64
	Query                     string
	Sort                      string // a key of sortSQL
	Page, PageSize            int
}

// sortSQL is the whitelist of ORDER BY fragments. The client only picks a key; the SQL
// text always comes from this map, never from the request.
var sortSQL = map[string]string{
	"relevance":  "relevance DESC, name",
	"price_asc":  "lowest_price_cents ASC NULLS LAST",
	"price_desc": "lowest_price_cents DESC NULLS LAST",
	"newest":     "release_date DESC NULLS LAST",
	"discount":   "discount_percent DESC NULLS LAST",
	"name":       "name",
}

// sqlArgs collects query arguments. arg() appends a value and returns its "$n"
// placeholder, so user input is only ever sent as a bound parameter, never as SQL text.
type sqlArgs []any

func (a *sqlArgs) arg(v any) string {
	*a = append(*a, v)
	return "$" + strconv.Itoa(len(*a))
}

// escapeLike makes user text literal inside a LIKE pattern: \ % _ lose their meaning.
func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

// buildListQuery returns the listing query (with LIMIT/OFFSET), a count-only query
// over the same filters, and their arguments (the count query uses a prefix of them).
func buildListQuery(p ListParams) (listSQL, countSQL string, args sqlArgs) {
	// 1. Product-level filters: applied before offers are aggregated.
	where := []string{"true"}
	if len(p.Platforms) > 0 {
		where = append(where, "pl.slug = ANY("+args.arg(p.Platforms)+"::text[])")
	}
	if len(p.Regions) > 0 {
		where = append(where, "r.slug = ANY("+args.arg(p.Regions)+"::text[])")
	}
	if len(p.Kinds) > 0 {
		where = append(where, "p.kind = ANY("+args.arg(p.Kinds)+"::text[])")
	}
	if len(p.Slugs) > 0 {
		where = append(where, "p.slug = ANY("+args.arg(p.Slugs)+"::text[])")
	}

	// 2. Search: substring match OR fuzzy word match; rank prefix > substring > fuzzy.
	relevance := "0::float8"
	if p.Query != "" {
		q := args.arg(p.Query)
		prefix := args.arg(escapeLike(p.Query) + "%")
		contains := args.arg("%" + escapeLike(p.Query) + "%")
		where = append(where, fmt.Sprintf(`(p.name ILIKE %s ESCAPE '\' OR %s <%% p.name)`, contains, q))
		relevance = fmt.Sprintf(`CASE WHEN p.name ILIKE %s ESCAPE '\' THEN 2
		                              WHEN p.name ILIKE %s ESCAPE '\' THEN 1
		                              ELSE 0 END + word_similarity(%s, p.name)`, prefix, contains, q)
	}

	// 3. Price filters: applied to the aggregated lowest price, so they live in the outer query.
	priceWhere := []string{"true"}
	if p.MinPrice != nil {
		priceWhere = append(priceWhere, "lowest_price_cents >= "+args.arg(*p.MinPrice))
	}
	if p.MaxPrice != nil {
		priceWhere = append(priceWhere, "lowest_price_cents <= "+args.arg(*p.MaxPrice))
	}

	base := fmt.Sprintf(`
WITH listing AS (
    SELECT p.id, p.slug, p.name, p.image_url, p.kind, p.release_date, p.retail_price_cents,
           pl.slug AS platform_slug, pl.name AS platform_name,
           r.slug  AS region_slug,   r.name  AS region_name,
           st.lowest_price_cents, st.offer_count,
           %s AS relevance
    FROM products p
    JOIN platforms pl ON pl.id = p.platform_id
    JOIN regions   r  ON r.id  = p.region_id
    CROSS JOIN LATERAL (
        SELECT min(o.price_cents) AS lowest_price_cents,
               count(*)           AS offer_count
        FROM offers o
        WHERE o.product_id = p.id
          AND EXISTS (SELECT 1 FROM keys k
                      WHERE k.offer_id = o.id AND k.status = 'available')
    ) st
    WHERE %s
),
priced AS (
    SELECT *,
           lowest_price_cents IS NOT NULL AS in_stock,
           CASE WHEN lowest_price_cents IS NOT NULL
                THEN greatest(0, (200 * (retail_price_cents - lowest_price_cents) + retail_price_cents)
                                 / (2 * retail_price_cents))
           END AS discount_percent
    FROM listing
    WHERE %s
)`, relevance, strings.Join(where, "\n      AND "), strings.Join(priceWhere, " AND "))

	countSQL = base + "\nSELECT count(*) FROM priced"

	listSQL = base + fmt.Sprintf(`
SELECT slug, name, image_url, kind, to_char(release_date, 'YYYY-MM-DD'), retail_price_cents,
       platform_slug, platform_name, region_slug, region_name,
       lowest_price_cents, discount_percent, offer_count, in_stock,
       count(*) OVER () AS total
FROM priced
ORDER BY in_stock DESC, %s, id
LIMIT %s OFFSET %s`, sortSQL[p.Sort], args.arg(p.PageSize), args.arg((p.Page-1)*p.PageSize))

	return listSQL, countSQL, args
}

// ListProducts returns one page of products and the total number of matches.
func (s *Store) ListProducts(ctx context.Context, p ListParams) ([]ProductSummary, int, error) {
	listSQL, countSQL, args := buildListQuery(p)
	items := []ProductSummary{}
	total := 0

	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if p.Query != "" {
			// Transaction-local (is_local = true): the threshold is reset at COMMIT, so it
			// never leaks to other requests sharing the pooled connection (Neon's PgBouncer).
			if _, err := tx.Exec(ctx,
				"SELECT set_config('pg_trgm.word_similarity_threshold', $1, true)", SearchThreshold); err != nil {
				return err
			}
		}

		rows, err := tx.Query(ctx, listSQL, args...)
		if err != nil {
			return err
		}
		for rows.Next() {
			var it ProductSummary
			var discount *int32
			var offers int64
			if err := rows.Scan(&it.Slug, &it.Name, &it.ImageURL, &it.Kind, &it.ReleaseDate,
				&it.RetailPriceCents, &it.Platform.Slug, &it.Platform.Name, &it.Region.Slug, &it.Region.Name,
				&it.LowestPriceCents, &discount, &offers, &it.InStock, &total); err != nil {
				return err
			}
			if discount != nil {
				d := int(*discount)
				it.DiscountPercent = &d
			}
			it.OfferCount = int(offers)
			items = append(items, it)
		}
		if err := rows.Err(); err != nil {
			return err
		}

		// Past the last page the window count has no row to ride on; count separately.
		if len(items) == 0 && p.Page > 1 {
			nCount := len(args) - 2 // the count query doesn't use LIMIT/OFFSET
			return tx.QueryRow(ctx, countSQL, args[:nCount]...).Scan(&total)
		}
		return nil
	})
	if err != nil {
		return nil, 0, fmt.Errorf("list products: %w", err)
	}
	return items, total, nil
}

// Slugs returns all slugs of a lookup table, for validating filter values.
func (s *Store) Slugs(ctx context.Context, table string) ([]string, error) {
	var q string
	switch table { // fixed whitelist: table names cannot be bound parameters
	case "platforms":
		q = "SELECT slug FROM platforms ORDER BY slug"
	case "regions":
		q = "SELECT slug FROM regions ORDER BY slug"
	default:
		return nil, fmt.Errorf("slugs: unknown table %q", table)
	}
	rows, err := s.db.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("list %s slugs: %w", table, err)
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// Filters returns facet counts and the price range for the filter panel.
func (s *Store) Filters(ctx context.Context) (Filters, error) {
	f := Filters{}
	var err error

	facets := func(sql string) ([]Facet, error) {
		rows, err := s.db.Query(ctx, sql)
		if err != nil {
			return nil, err
		}
		return pgx.CollectRows(rows, pgx.RowToStructByPos[Facet])
	}
	if f.Platforms, err = facets(`
		SELECT pl.slug, pl.name, count(p.id)::int
		FROM platforms pl LEFT JOIN products p ON p.platform_id = pl.id
		GROUP BY pl.id ORDER BY pl.name`); err != nil {
		return Filters{}, fmt.Errorf("platform facets: %w", err)
	}
	if f.Regions, err = facets(`
		SELECT r.slug, r.name, count(p.id)::int
		FROM regions r LEFT JOIN products p ON p.region_id = r.id
		GROUP BY r.id ORDER BY r.id`); err != nil {
		return Filters{}, fmt.Errorf("region facets: %w", err)
	}

	rows, err := s.db.Query(ctx, `SELECT kind, count(*)::int FROM products GROUP BY kind`)
	if err != nil {
		return Filters{}, fmt.Errorf("kind facets: %w", err)
	}
	counts := map[string]int{}
	for rows.Next() {
		var k string
		var n int
		if err := rows.Scan(&k, &n); err != nil {
			return Filters{}, err
		}
		counts[k] = n
	}
	if err := rows.Err(); err != nil {
		return Filters{}, err
	}
	for _, k := range kinds {
		f.Kinds = append(f.Kinds, Facet{Slug: k.Slug, Name: k.Name, Count: counts[k.Slug]})
	}

	// Range of the per-product lowest in-stock price (what the price filter compares against).
	err = s.db.QueryRow(ctx, `
		SELECT min(lowest), max(lowest)
		FROM (SELECT min(o.price_cents) AS lowest
		      FROM offers o
		      WHERE EXISTS (SELECT 1 FROM keys k WHERE k.offer_id = o.id AND k.status = 'available')
		      GROUP BY o.product_id) t`,
	).Scan(&f.PriceRange.MinCents, &f.PriceRange.MaxCents)
	if err != nil {
		return Filters{}, fmt.Errorf("price range: %w", err)
	}
	return f, nil
}

// ErrProductNotFound is returned by Product for an unknown slug.
var ErrProductNotFound = errors.New("product not found")

// Product returns one product with all its offers.
func (s *Store) Product(ctx context.Context, slug string) (ProductDetail, error) {
	var d ProductDetail
	var id int64
	var group *string
	err := s.db.QueryRow(ctx, `
		SELECT p.id, p.slug, p.name, p.image_url, p.kind, to_char(p.release_date, 'YYYY-MM-DD'),
		       p.retail_price_cents, p.description, p.edition_group,
		       pl.slug, pl.name, r.slug, r.name
		FROM products p
		JOIN platforms pl ON pl.id = p.platform_id
		JOIN regions   r  ON r.id  = p.region_id
		WHERE p.slug = $1`, slug,
	).Scan(&id, &d.Slug, &d.Name, &d.ImageURL, &d.Kind, &d.ReleaseDate,
		&d.RetailPriceCents, &d.Description, &group,
		&d.Platform.Slug, &d.Platform.Name, &d.Region.Slug, &d.Region.Name)
	if errors.Is(err, pgx.ErrNoRows) {
		return ProductDetail{}, ErrProductNotFound
	}
	if err != nil {
		return ProductDetail{}, fmt.Errorf("load product %q: %w", slug, err)
	}

	// Stock per offer = its available keys. LEFT JOIN keeps offers with zero stock.
	rows, err := s.db.Query(ctx, `
		SELECT o.id, s.name, s.rating::float8, o.price_cents, count(k.id)::int AS stock
		FROM offers o
		JOIN sellers s ON s.id = o.seller_id
		LEFT JOIN keys k ON k.offer_id = o.id AND k.status = 'available'
		WHERE o.product_id = $1
		GROUP BY o.id, s.name, s.rating
		ORDER BY count(k.id) > 0 DESC, o.price_cents, s.rating DESC, o.id`, id)
	if err != nil {
		return ProductDetail{}, fmt.Errorf("load offers of %q: %w", slug, err)
	}
	d.Offers = []Offer{}
	for rows.Next() {
		var o Offer
		if err := rows.Scan(&o.ID, &o.Seller.Name, &o.Seller.Rating, &o.PriceCents, &o.Stock); err != nil {
			return ProductDetail{}, err
		}
		o.InStock = o.Stock > 0
		d.Offers = append(d.Offers, o)
	}
	if err := rows.Err(); err != nil {
		return ProductDetail{}, err
	}

	// Same summary fields as the listing, derived from the in-stock offers.
	for _, o := range d.Offers {
		if !o.InStock {
			continue
		}
		d.OfferCount++
		if d.LowestPriceCents == nil || o.PriceCents < *d.LowestPriceCents {
			p := o.PriceCents
			d.LowestPriceCents = &p
		}
	}
	if d.LowestPriceCents != nil {
		d.InStock = true
		disc := discountPercent(*d.LowestPriceCents, d.RetailPriceCents)
		d.DiscountPercent = &disc
	}

	if d.Editions, err = s.editions(ctx, group); err != nil {
		return ProductDetail{}, fmt.Errorf("load editions of %q: %w", slug, err)
	}
	return d, nil
}

// editions lists every product of an edition group (including the current one) with its
// cheapest in-stock price, for the "Other editions" switcher. No group -> empty list.
func (s *Store) editions(ctx context.Context, group *string) ([]Edition, error) {
	if group == nil {
		return []Edition{}, nil
	}
	rows, err := s.db.Query(ctx, `
		SELECT p.slug, pl.slug, pl.name, r.slug, r.name, st.lowest_price_cents
		FROM products p
		JOIN platforms pl ON pl.id = p.platform_id
		JOIN regions   r  ON r.id  = p.region_id
		CROSS JOIN LATERAL (
		    SELECT min(o.price_cents) AS lowest_price_cents
		    FROM offers o
		    WHERE o.product_id = p.id
		      AND EXISTS (SELECT 1 FROM keys k WHERE k.offer_id = o.id AND k.status = 'available')
		) st
		WHERE p.edition_group = $1
		ORDER BY pl.name, r.id, p.slug`, *group)
	if err != nil {
		return nil, err
	}
	out := []Edition{}
	for rows.Next() {
		var e Edition
		if err := rows.Scan(&e.Slug, &e.Platform.Slug, &e.Platform.Name, &e.Region.Slug, &e.Region.Name,
			&e.LowestPriceCents); err != nil {
			return nil, err
		}
		e.InStock = e.LowestPriceCents != nil
		out = append(out, e)
	}
	return out, rows.Err()
}
