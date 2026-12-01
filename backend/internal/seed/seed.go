// Package seed loads the demo catalog and the homepage blocks' demo data on startup.
//
// It is a startup step and not a migration: migrations describe the schema and
// must never change once applied, while demo data keeps evolving and should be
// optional (SEED_DEMO_DATA=false) in a real environment.
//
// The seed is idempotent. Every INSERT targets a natural unique key (slug, name,
// (product, seller), key code) with ON CONFLICT DO NOTHING, and the data itself is
// deterministic, so a second run inserts nothing. Rows that changed after seeding
// (for example keys that were sold) are left alone, never reset.
//
// The one exception is a backfill: columns added by a later migration (edition_group) are
// filled in on existing rows, but only where they are still NULL, so a value is written at
// most once and re-running the seed still changes nothing.
package seed

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Autornas/Eneba/backend/internal/home/banners"
	"github.com/Autornas/Eneba/backend/internal/home/bestsellers"
	"github.com/Autornas/Eneba/backend/internal/home/deals"
	"github.com/Autornas/Eneba/backend/internal/home/giftcards"
	"github.com/Autornas/Eneba/backend/internal/home/layout"
	"github.com/Autornas/Eneba/backend/internal/home/shortcuts"
)

// Run seeds the demo catalog, then each homepage block's own data.
func Run(ctx context.Context, pool *pgxpool.Pool) error {
	if err := runCatalog(ctx, pool); err != nil {
		return err
	}
	return runHome(ctx, pool)
}

// homeSeeds: every homepage block seeds its own schema with its own Seed function; this list
// only decides the order. Each one is idempotent on its own (see the functions).
var homeSeeds = []struct {
	name string
	fn   func(context.Context, *pgxpool.Pool) error
}{
	{"homepage layout", layout.Seed},
	{"banners", banners.Seed},
	{"shortcuts", shortcuts.Seed},
	{"deals", deals.Seed},
	{"bestsellers", bestsellers.Seed},
	{"gift cards", giftcards.Seed},
}

func runHome(ctx context.Context, pool *pgxpool.Pool) error {
	for _, s := range homeSeeds {
		if err := s.fn(ctx, pool); err != nil {
			return fmt.Errorf("seed %s: %w", s.name, err)
		}
	}
	return nil
}

// runCatalog inserts the demo catalog in one transaction. Each table is one set-based
// INSERT ... SELECT FROM unnest(arrays), so the whole catalog is 7 round trips.
func runCatalog(ctx context.Context, pool *pgxpool.Pool) error {
	c, err := BuildCatalog()
	if err != nil {
		return fmt.Errorf("build catalog: %w", err)
	}

	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		steps := []struct {
			name string
			fn   func(context.Context, pgx.Tx, Catalog) error
		}{
			{"platforms", insertPlatforms},
			{"regions", insertRegions},
			{"sellers", insertSellers},
			{"products", insertProducts},
			{"edition groups", backfillEditionGroups},
			{"offers", insertOffers},
			{"keys", insertKeys},
		}
		for _, s := range steps {
			if err := s.fn(ctx, tx, c); err != nil {
				return fmt.Errorf("seed %s: %w", s.name, err)
			}
		}
		return nil
	})
}

func insertPlatforms(ctx context.Context, tx pgx.Tx, _ Catalog) error {
	slugs, names := make([]string, len(platforms)), make([]string, len(platforms))
	for i, p := range platforms {
		slugs[i], names[i] = p.Slug, p.Name
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO platforms (slug, name)
		SELECT * FROM unnest($1::text[], $2::text[])
		ON CONFLICT (slug) DO NOTHING`, slugs, names)
	return err
}

func insertRegions(ctx context.Context, tx pgx.Tx, _ Catalog) error {
	slugs, names := make([]string, len(regions)), make([]string, len(regions))
	for i, r := range regions {
		slugs[i], names[i] = r.Slug, r.Name
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO regions (slug, name)
		SELECT * FROM unnest($1::text[], $2::text[])
		ON CONFLICT (slug) DO NOTHING`, slugs, names)
	return err
}

func insertSellers(ctx context.Context, tx pgx.Tx, _ Catalog) error {
	names, ratings := make([]string, len(sellers)), make([]float64, len(sellers))
	for i, s := range sellers {
		names[i], ratings[i] = s.Name, s.Rating
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO sellers (name, rating)
		SELECT name, rating::numeric(3, 2)
		FROM unnest($1::text[], $2::float8[]) AS t(name, rating)
		ON CONFLICT (name) DO NOTHING`, names, ratings)
	return err
}

// Products reference platforms and regions by slug in the seed data; the JOINs
// translate slugs into the generated ids.
func insertProducts(ctx context.Context, tx pgx.Tx, c Catalog) error {
	n := len(c.Products)
	slugs, names, descs, images := make([]string, n), make([]string, n), make([]string, n), make([]string, n)
	plats, regs, kinds := make([]string, n), make([]string, n), make([]string, n)
	released, retail := make([]pgtype.Date, n), make([]int64, n)
	groups := make([]string, n)
	for i, p := range c.Products {
		slugs[i], names[i], descs[i], images[i] = p.Slug, p.Name, p.Description, p.ImageURL
		plats[i], regs[i], kinds[i], retail[i] = p.Platform, p.Region, p.Kind, p.RetailCents
		groups[i] = p.EditionGroup
		if p.Released != nil {
			released[i] = pgtype.Date{Time: *p.Released, Valid: true} // Valid=false -> NULL
		}
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO products (slug, name, description, image_url, platform_id, region_id,
		                      kind, release_date, retail_price_cents, edition_group)
		SELECT t.slug, t.name, t.description, t.image_url, pl.id, r.id,
		       t.kind, t.release_date, t.retail_price_cents, t.edition_group
		FROM unnest($1::text[], $2::text[], $3::text[], $4::text[], $5::text[], $6::text[],
		            $7::text[], $8::date[], $9::int8[], $10::text[])
		     AS t(slug, name, description, image_url, platform, region,
		          kind, release_date, retail_price_cents, edition_group)
		JOIN platforms pl ON pl.slug = t.platform
		JOIN regions   r  ON r.slug  = t.region
		ON CONFLICT (slug) DO NOTHING`,
		slugs, names, descs, images, plats, regs, kinds, released, retail, groups)
	return err
}

// backfillEditionGroups sets edition_group on products created before migration 00003
// (e.g. the live Neon database). "IS NULL" makes it write-once: never overwrites a value.
func backfillEditionGroups(ctx context.Context, tx pgx.Tx, c Catalog) error {
	slugs, groups := make([]string, len(c.Products)), make([]string, len(c.Products))
	for i, p := range c.Products {
		slugs[i], groups[i] = p.Slug, p.EditionGroup
	}
	_, err := tx.Exec(ctx, `
		UPDATE products p
		SET edition_group = t.edition_group
		FROM unnest($1::text[], $2::text[]) AS t(slug, edition_group)
		WHERE p.slug = t.slug AND p.edition_group IS NULL`, slugs, groups)
	return err
}

func insertOffers(ctx context.Context, tx pgx.Tx, c Catalog) error {
	n := len(c.Offers)
	products, sellerNames, prices := make([]string, n), make([]string, n), make([]int64, n)
	for i, o := range c.Offers {
		products[i], sellerNames[i], prices[i] = o.ProductSlug, o.Seller, o.PriceCents
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO offers (product_id, seller_id, price_cents)
		SELECT p.id, s.id, t.price_cents
		FROM unnest($1::text[], $2::text[], $3::int8[]) AS t(product_slug, seller_name, price_cents)
		JOIN products p ON p.slug = t.product_slug
		JOIN sellers  s ON s.name = t.seller_name
		ON CONFLICT (product_id, seller_id) DO NOTHING`, products, sellerNames, prices)
	return err
}

func insertKeys(ctx context.Context, tx pgx.Tx, c Catalog) error {
	var products, sellerNames, codes []string
	for _, o := range c.Offers {
		for _, k := range o.Keys {
			products = append(products, o.ProductSlug)
			sellerNames = append(sellerNames, o.Seller)
			codes = append(codes, k)
		}
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO keys (offer_id, code)
		SELECT o.id, t.code
		FROM unnest($1::text[], $2::text[], $3::text[]) AS t(product_slug, seller_name, code)
		JOIN products p ON p.slug = t.product_slug
		JOIN sellers  s ON s.name = t.seller_name
		JOIN offers   o ON o.product_id = p.id AND o.seller_id = s.id
		ON CONFLICT (code) DO NOTHING`, products, sellerNames, codes)
	return err
}

// Counts summarises the catalog tables; printed on startup and used by tests.
type Counts struct {
	Platforms, Regions, Sellers, Products, Offers int64
	Keys, AvailableKeys, OutOfStockOffers         int64
}

func Count(ctx context.Context, db interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}) (Counts, error) {
	var c Counts
	err := db.QueryRow(ctx, `
		SELECT (SELECT count(*) FROM platforms),
		       (SELECT count(*) FROM regions),
		       (SELECT count(*) FROM sellers),
		       (SELECT count(*) FROM products),
		       (SELECT count(*) FROM offers),
		       (SELECT count(*) FROM keys),
		       (SELECT count(*) FROM keys WHERE status = 'available'),
		       (SELECT count(*) FROM offers o
		         WHERE NOT EXISTS (SELECT 1 FROM keys k
		                            WHERE k.offer_id = o.id AND k.status = 'available'))`,
	).Scan(&c.Platforms, &c.Regions, &c.Sellers, &c.Products, &c.Offers,
		&c.Keys, &c.AvailableKeys, &c.OutOfStockOffers)
	if err != nil {
		return Counts{}, fmt.Errorf("count catalog: %w", err)
	}
	return c, nil
}
