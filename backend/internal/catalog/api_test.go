package catalog_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Autornas/Eneba/backend/internal/catalog"
	"github.com/Autornas/Eneba/backend/internal/database/dbtest"
	"github.com/Autornas/Eneba/backend/internal/seed"
)

// One seeded database for all subtests; the only mutating subtest runs last.
func TestCatalogAPI(t *testing.T) {
	pool := dbtest.New(t)
	ctx := context.Background()
	if err := seed.Run(ctx, pool); err != nil {
		t.Fatal(err)
	}
	r := chi.NewRouter()
	r.Route("/api", catalog.NewHandler(catalog.NewService(catalog.NewStore(pool))).Register)
	api := &client{t: t, h: r}

	var dbTotal int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM products").Scan(&dbTotal); err != nil {
		t.Fatal(err)
	}
	all := api.listAll("")

	t.Run("default listing and pagination", func(t *testing.T) {
		var p catalog.ProductPage
		api.getOK("/api/products", &p)
		if p.Total != dbTotal || p.Page != 1 || p.PageSize != 24 || len(p.Items) != 24 {
			t.Fatalf("got total=%d page=%d size=%d items=%d", p.Total, p.Page, p.PageSize, len(p.Items))
		}
		if want := (dbTotal + 23) / 24; p.TotalPages != want {
			t.Errorf("total_pages = %d, want %d", p.TotalPages, want)
		}

		// Walking all pages yields every product exactly once.
		if len(all) != dbTotal {
			t.Fatalf("pages yielded %d items, want %d", len(all), dbTotal)
		}
		seen := map[string]bool{}
		for _, it := range all {
			if seen[it.Slug] {
				t.Errorf("duplicate %s across pages", it.Slug)
			}
			seen[it.Slug] = true
		}

		// Past the last page: empty items, but total/total_pages are still correct.
		api.getOK("/api/products?page=999&page_size=10", &p)
		if len(p.Items) != 0 || p.Total != dbTotal || p.TotalPages != (dbTotal+9)/10 {
			t.Errorf("page 999: items=%d total=%d pages=%d", len(p.Items), p.Total, p.TotalPages)
		}
	})

	t.Run("filters match the full listing filtered in Go", func(t *testing.T) {
		in := func(v string, set ...string) bool { return slices.Contains(set, v) }
		cases := []struct {
			query string
			keep  func(catalog.ProductSummary) bool
		}{
			{"platform=steam", func(p catalog.ProductSummary) bool { return p.Platform.Slug == "steam" }},
			{"platform=steam,xbox", func(p catalog.ProductSummary) bool { return in(p.Platform.Slug, "steam", "xbox") }},
			{"region=europe", func(p catalog.ProductSummary) bool { return p.Region.Slug == "europe" }},
			{"region=global,north-america", func(p catalog.ProductSummary) bool { return in(p.Region.Slug, "global", "north-america") }},
			{"kind=gift_card", func(p catalog.ProductSummary) bool { return p.Kind == "gift_card" }},
			{"kind=dlc,subscription", func(p catalog.ProductSummary) bool { return in(p.Kind, "dlc", "subscription") }},
			{"min_price=2000", func(p catalog.ProductSummary) bool { return p.LowestPriceCents != nil && *p.LowestPriceCents >= 2000 }},
			{"max_price=1500", func(p catalog.ProductSummary) bool { return p.LowestPriceCents != nil && *p.LowestPriceCents <= 1500 }},
			{"platform=playstation&region=europe&kind=game&min_price=1000&max_price=4000", func(p catalog.ProductSummary) bool {
				return p.Platform.Slug == "playstation" && p.Region.Slug == "europe" && p.Kind == "game" &&
					p.LowestPriceCents != nil && *p.LowestPriceCents >= 1000 && *p.LowestPriceCents <= 4000
			}},
			{"platform=STEAM,%20steam", func(p catalog.ProductSummary) bool { return p.Platform.Slug == "steam" }}, // case + dupes
		}
		for _, tc := range cases {
			got := slugs(api.listAll(tc.query))
			var want []string
			for _, p := range all {
				if tc.keep(p) {
					want = append(want, p.Slug)
				}
			}
			slices.Sort(got)
			slices.Sort(want)
			if len(want) == 0 {
				t.Errorf("%s: test data matches nothing", tc.query)
			}
			if !slices.Equal(got, want) {
				t.Errorf("%s: got %d products, want %d", tc.query, len(got), len(want))
			}
		}
	})

	t.Run("every sort order is actually sorted", func(t *testing.T) {
		for _, sortKey := range []string{"price_asc", "price_desc", "newest", "discount", "name"} {
			items := api.listAll("sort=" + sortKey)
			if len(items) != dbTotal {
				t.Fatalf("%s: %d items", sortKey, len(items))
			}
			inStock := inStockPrefix(t, sortKey, items)
			for i := 1; i < len(inStock); i++ {
				a, b := inStock[i-1], inStock[i]
				var ok bool
				switch sortKey {
				case "price_asc":
					ok = *a.LowestPriceCents <= *b.LowestPriceCents
				case "price_desc":
					ok = *a.LowestPriceCents >= *b.LowestPriceCents
				case "newest": // YYYY-MM-DD compares as text; NULL dates last
					ok = b.ReleaseDate == nil || (a.ReleaseDate != nil && *a.ReleaseDate >= *b.ReleaseDate)
				case "discount":
					ok = *a.DiscountPercent >= *b.DiscountPercent
				case "name":
					ok = true // checked below with the database's own collation
				}
				if !ok {
					t.Errorf("%s: %s before %s", sortKey, a.Slug, b.Slug)
				}
			}
			if sortKey == "name" {
				assertCollated(t, pool, inStock)
			}
		}
	})

	t.Run("search: typos, partial names, ranking, escaping", func(t *testing.T) {
		cases := []struct{ q, firstPrefix string }{
			{"eldn ring", "Elden Ring"},
			{"cyberpnk", "Cyberpunk 2077"},
			{"minecrat", "Minecraft"},
			{"mincraft", "Minecraft"},
			{"mario cart", "Mario Kart"},
			{"elden", "Elden Ring"},
			{"witcher 3", "The Witcher 3"},
			{"spider", "Marvel's Spider-Man 2"}, // substring, not prefix
		}
		for _, tc := range cases {
			var p catalog.ProductPage
			api.getOK("/api/products?q="+url.QueryEscape(tc.q), &p)
			if len(p.Items) == 0 || !strings.HasPrefix(p.Items[0].Name, tc.firstPrefix) {
				t.Errorf("q=%q: first result %v, want prefix %q", tc.q, names(p.Items), tc.firstPrefix)
			}
		}

		// Partial name: every "Elden Ring…" edition (incl. the DLC) is found, prefix hits first.
		items := api.listAll("q=elden")
		if len(items) < 6 {
			t.Errorf("q=elden found %d, want >= 6 (4 editions + 2 DLC)", len(items))
		}

		// Ranking: within in-stock results, names starting with the query come first.
		items = api.listAll("q=ring")
		seenNonPrefix := false
		for _, it := range items {
			if !it.InStock {
				break
			}
			isPrefix := strings.HasPrefix(strings.ToLower(it.Name), "ring")
			if isPrefix && seenNonPrefix {
				t.Errorf("q=ring: prefix match %s ranked after a non-prefix match", it.Name)
			}
			seenNonPrefix = seenNonPrefix || !isPrefix
		}

		// No false positives, and LIKE wildcards in user input are literal.
		for _, q := range []string{"pizza", "%%", "__", `\%`} {
			var p catalog.ProductPage
			api.getOK("/api/products?q="+url.QueryEscape(q), &p)
			if p.Total != 0 {
				t.Errorf("q=%q matched %d products: %v", q, p.Total, names(p.Items))
			}
		}
	})

	t.Run("search suggestions", func(t *testing.T) {
		suggest := func(q string) (catalog.Suggestions, http.Header) {
			t.Helper()
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/search/suggest?q="+url.QueryEscape(q), nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("q=%q: %d %s", q, rec.Code, rec.Body)
			}
			var s catalog.Suggestions
			if err := json.Unmarshal(rec.Body.Bytes(), &s); err != nil {
				t.Fatal(err)
			}
			return s, rec.Header()
		}

		// A typo still finds the product, first.
		s, h := suggest("eldn ring")
		if len(s.Items) == 0 || !strings.HasPrefix(s.Items[0].Name, "Elden Ring") {
			t.Fatalf("eldn ring: %+v", s.Items)
		}
		if cc := h.Get("Cache-Control"); cc != "public, max-age=30" {
			t.Errorf("Cache-Control = %q", cc)
		}

		// At most 6 items; total counts every match; same items and order as the store search.
		s, _ = suggest("  KEY ")
		var p catalog.ProductPage
		api.getOK("/api/products?q=key&page_size=6", &p)
		if len(s.Items) != catalog.MaxSuggestions || s.Total != p.Total || s.Total <= catalog.MaxSuggestions || s.Query != "KEY" {
			t.Fatalf("q=key: %d items, total %d (store %d), query %q", len(s.Items), s.Total, p.Total, s.Query)
		}
		for i, it := range s.Items {
			want := p.Items[i]
			samePrice := (it.LowestPriceCents == nil) == (want.LowestPriceCents == nil) &&
				(it.LowestPriceCents == nil || *it.LowestPriceCents == *want.LowestPriceCents)
			if it.Slug != want.Slug || it.Name != want.Name || it.Platform != want.Platform || !samePrice {
				t.Errorf("item %d: suggest %+v, store %s", i, it, want.Slug)
			}
		}

		// Too short (while typing) -> empty list, not an error.
		for _, q := range []string{"", " ", "e", "  e  "} {
			if s, _ := suggest(q); len(s.Items) != 0 || s.Total != 0 || s.Items == nil {
				t.Errorf("q=%q: %+v, want an empty (non-null) list", q, s)
			}
		}

		// No match: empty list, total 0.
		if s, _ := suggest("pizza"); len(s.Items) != 0 || s.Total != 0 {
			t.Errorf("q=pizza: %+v", s)
		}

		// Longer than the search allows: 400, like /api/products, and not cached.
		status, _ := api.get("/api/search/suggest?q=" + strings.Repeat("x", 101))
		if status != http.StatusBadRequest {
			t.Errorf("101 chars: %d, want 400", status)
		}
	})

	t.Run("invalid parameters return 400 with a message", func(t *testing.T) {
		for _, qs := range []string{
			"sort=bogus", "sort=price%3Bdrop", "min_price=-1", "max_price=-5", "min_price=500&max_price=100",
			"page=0", "page=-1", "page=abc", "page_size=0", "page_size=49", "min_price=1.5",
			"platform=psn", "platform=steam,nope", "region=mars", "kind=hardware", "q=a",
			"q=" + strings.Repeat("x", 101),
		} {
			status, body := api.get("/api/products?" + qs)
			var e struct{ Error string }
			_ = json.Unmarshal(body, &e)
			if status != http.StatusBadRequest || e.Error == "" {
				t.Errorf("%s: got %d %s, want 400 with error", qs, status, body)
			}
		}
	})

	t.Run("product detail", func(t *testing.T) {
		status, body := api.get("/api/products/does-not-exist")
		if status != http.StatusNotFound || !strings.Contains(string(body), `"error":"product \"does-not-exist\" not found"`) {
			t.Errorf("unknown slug: %d %s", status, body)
		}

		for _, it := range all {
			var d catalog.ProductDetail
			api.getOK("/api/products/"+it.Slug, &d)

			// Same numbers as the listing card.
			if !eqPtr(d.LowestPriceCents, it.LowestPriceCents) || !eqPtr(d.DiscountPercent, it.DiscountPercent) ||
				d.OfferCount != it.OfferCount || d.InStock != it.InStock {
				t.Errorf("%s: detail/listing mismatch", it.Slug)
			}
			if d.Description == "" || len(d.Offers) == 0 {
				t.Errorf("%s: missing description or offers", it.Slug)
			}

			// In-stock offers first, cheapest first; stock matches the keys table.
			for i, o := range d.Offers {
				var stock int
				if err := pool.QueryRow(ctx,
					"SELECT count(*) FROM keys WHERE offer_id = $1 AND status = 'available'", o.ID).Scan(&stock); err != nil {
					t.Fatal(err)
				}
				if o.Stock != stock || o.InStock != (stock > 0) {
					t.Errorf("%s offer %d: stock %d, want %d", it.Slug, o.ID, o.Stock, stock)
				}
				if i > 0 {
					prev := d.Offers[i-1]
					if !prev.InStock && o.InStock {
						t.Errorf("%s: out-of-stock offer before in-stock one", it.Slug)
					}
					if prev.InStock == o.InStock && prev.PriceCents > o.PriceCents {
						t.Errorf("%s: offers not sorted by price", it.Slug)
					}
				}
			}
		}
	})

	t.Run("product detail lists its editions", func(t *testing.T) {
		var d catalog.ProductDetail
		api.getOK("/api/products/elden-ring-pc-steam-key-global", &d)
		var got []string
		for _, e := range d.Editions {
			got = append(got, e.Slug)
		}
		want := []string{ // ordered by platform name, then region
			"elden-ring-ps5-psn-key-europe",
			"elden-ring-pc-steam-key-global",
			"elden-ring-pc-steam-key-europe",
			"elden-ring-xbox-series-x-s-xbox-live-key-global",
		}
		if !slices.Equal(got, want) {
			t.Errorf("editions = %v, want %v", got, want)
		}
		// Each edition's price agrees with that product's own listing price.
		for _, e := range d.Editions {
			var other catalog.ProductDetail
			api.getOK("/api/products/"+e.Slug, &other)
			if !eqPtr(e.LowestPriceCents, other.LowestPriceCents) || e.InStock != other.InStock {
				t.Errorf("%s: edition price/stock differs from its product page", e.Slug)
			}
		}

		// A title with a single edition lists only itself.
		api.getOK("/api/products/factorio-pc-steam-key-global", &d)
		if len(d.Editions) != 1 || d.Editions[0].Slug != "factorio-pc-steam-key-global" {
			t.Errorf("factorio editions = %+v", d.Editions)
		}
	})

	t.Run("filters endpoint", func(t *testing.T) {
		var f catalog.Filters
		api.getOK("/api/filters", &f)
		sum := func(fs []catalog.Facet) (n int) {
			for _, x := range fs {
				n += x.Count
			}
			return n
		}
		if sum(f.Platforms) != dbTotal || sum(f.Regions) != dbTotal || sum(f.Kinds) != dbTotal {
			t.Errorf("facet sums %d/%d/%d, want %d", sum(f.Platforms), sum(f.Regions), sum(f.Kinds), dbTotal)
		}
		for _, fc := range f.Platforms {
			var p catalog.ProductPage
			api.getOK("/api/products?page_size=1&platform="+fc.Slug, &p)
			if p.Total != fc.Count {
				t.Errorf("platform %s: facet %d, listing %d", fc.Slug, fc.Count, p.Total)
			}
		}
		var p catalog.ProductPage
		api.getOK("/api/products?sort=price_asc&page_size=1", &p)
		if f.PriceRange.MinCents == nil || *f.PriceRange.MinCents != *p.Items[0].LowestPriceCents ||
			*f.PriceRange.MaxCents < *f.PriceRange.MinCents {
			t.Errorf("price range %v-%v, cheapest listing %d", f.PriceRange.MinCents, f.PriceRange.MaxCents, *p.Items[0].LowestPriceCents)
		}
	})

	// Mutates data: keep last.
	t.Run("lowest price ignores offers whose keys are sold out", func(t *testing.T) {
		i := slices.IndexFunc(all, func(p catalog.ProductSummary) bool { return p.OfferCount >= 2 })
		if i < 0 {
			t.Fatal("seed has no product with 2+ in-stock offers")
		}
		slug := all[i].Slug
		var d catalog.ProductDetail
		api.getOK("/api/products/"+slug, &d)
		var inStock []catalog.Offer
		for _, o := range d.Offers {
			if o.InStock {
				inStock = append(inStock, o)
			}
		}
		if _, err := pool.Exec(ctx, "UPDATE keys SET status = 'sold' WHERE offer_id = $1", inStock[0].ID); err != nil {
			t.Fatal(err)
		}
		var after catalog.ProductDetail
		api.getOK("/api/products/"+slug, &after)
		if *after.LowestPriceCents != inStock[1].PriceCents || after.OfferCount != len(inStock)-1 {
			t.Errorf("after selling out cheapest offer: lowest=%d offers=%d, want %d and %d",
				*after.LowestPriceCents, after.OfferCount, inStock[1].PriceCents, len(inStock)-1)
		}
		if last := after.Offers[len(after.Offers)-1]; last.ID != inStock[0].ID && last.InStock {
			t.Errorf("sold-out offer should be listed after in-stock offers")
		}
	})
}

// --- helpers ---

type client struct {
	t *testing.T
	h http.Handler
}

func (c *client) get(path string) (int, []byte) {
	rec := httptest.NewRecorder()
	c.h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec.Code, rec.Body.Bytes()
}

func (c *client) getOK(path string, dst any) {
	c.t.Helper()
	status, body := c.get(path)
	if status != http.StatusOK {
		c.t.Fatalf("GET %s: %d %s", path, status, body)
	}
	if err := json.Unmarshal(body, dst); err != nil {
		c.t.Fatalf("GET %s: decode: %v", path, err)
	}
}

// listAll walks every page (48 per page) of a listing query.
func (c *client) listAll(query string) []catalog.ProductSummary {
	c.t.Helper()
	var out []catalog.ProductSummary
	for page := 1; ; page++ {
		var p catalog.ProductPage
		c.getOK(fmt.Sprintf("/api/products?page_size=48&page=%d&%s", page, query), &p)
		out = append(out, p.Items...)
		if page >= p.TotalPages {
			return out
		}
	}
}

// inStockPrefix checks that all in-stock items come before out-of-stock ones and returns them.
func inStockPrefix(t *testing.T, label string, items []catalog.ProductSummary) []catalog.ProductSummary {
	t.Helper()
	n := 0
	for n < len(items) && items[n].InStock {
		n++
	}
	for _, it := range items[n:] {
		if it.InStock {
			t.Errorf("%s: in-stock %s listed after out-of-stock products", label, it.Slug)
		}
	}
	return items[:n]
}

// assertCollated lets Postgres compare consecutive names, so the check uses the same
// collation as ORDER BY name.
func assertCollated(t *testing.T, pool *pgxpool.Pool, items []catalog.ProductSummary) {
	t.Helper()
	var a, b []string
	for i := 1; i < len(items); i++ {
		a, b = append(a, items[i-1].Name), append(b, items[i].Name)
	}
	var sorted bool
	if err := pool.QueryRow(context.Background(),
		"SELECT bool_and(x <= y) FROM unnest($1::text[], $2::text[]) AS t(x, y)", a, b).Scan(&sorted); err != nil {
		t.Fatal(err)
	}
	if !sorted {
		t.Error("name: not sorted by the database collation")
	}
}

func slugs(items []catalog.ProductSummary) []string {
	out := make([]string, len(items))
	for i, it := range items {
		out[i] = it.Slug
	}
	return out
}

func names(items []catalog.ProductSummary) []string {
	out := make([]string, 0, len(items))
	for _, it := range items {
		out = append(out, it.Name)
	}
	return out
}

func eqPtr[T comparable](a, b *T) bool {
	return (a == nil && b == nil) || (a != nil && b != nil && *a == *b)
}
