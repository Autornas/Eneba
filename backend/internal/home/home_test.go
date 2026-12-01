package home_test

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Autornas/Eneba/backend/internal/auth"
	"github.com/Autornas/Eneba/backend/internal/catalog"
	"github.com/Autornas/Eneba/backend/internal/database/dbtest"
	"github.com/Autornas/Eneba/backend/internal/maintenance"
	"github.com/Autornas/Eneba/backend/internal/orders"
	"github.com/Autornas/Eneba/backend/internal/seed"
	"github.com/Autornas/Eneba/backend/internal/server"
)

// ---- fixtures -------------------------------------------------------------------------------

type env struct {
	t    *testing.T
	pool *pgxpool.Pool
	api  http.Handler
}

// newEnv: a fresh migrated + seeded database behind the production router (same wiring,
// including the orders -> bestsellers listener), with instant test payments.
func newEnv(t *testing.T) *env {
	t.Helper()
	pool := dbtest.New(t)
	if err := seed.Run(context.Background(), pool); err != nil {
		t.Fatalf("seed: %v", err)
	}
	api := server.NewRouter(server.Deps{
		Logger:     slog.New(slog.NewTextHandler(io.Discard, nil)),
		DB:         pool,
		BcryptCost: bcrypt.MinCost, AuthRatePerMin: 1000,
		Payments: orders.SimulatedProvider{},
	})
	return &env{t: t, pool: pool, api: api}
}

func (e *env) exec(sql string, args ...any) {
	e.t.Helper()
	if _, err := e.pool.Exec(context.Background(), sql, args...); err != nil {
		e.t.Fatalf("exec %q: %v", sql, err)
	}
}

// get calls the API and decodes a 200 JSON answer into out.
func (e *env) get(path string, out any) http.Header {
	e.t.Helper()
	rec := httptest.NewRecorder()
	e.api.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	if rec.Code != http.StatusOK {
		e.t.Fatalf("GET %s: %d %s", path, rec.Code, rec.Body)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), out); err != nil {
		e.t.Fatalf("GET %s: decode: %v", path, err)
	}
	return rec.Header()
}

type layoutBlock struct {
	ID, Type, Title, Endpoint string
	ShowAll                   *string `json:"show_all"`
}

func (e *env) layoutIDs() []string {
	var blocks []layoutBlock
	e.get("/api/home", &blocks)
	ids := make([]string, len(blocks))
	for i, b := range blocks {
		ids[i] = b.ID
	}
	return ids
}

type productRow struct {
	Items []struct {
		Rank    int    `json:"rank"`
		EndsAt  string `json:"ends_at"`
		Product catalog.ProductSummary
	}
}

func (r productRow) slugs() []string {
	out := make([]string, len(r.Items))
	for i, it := range r.Items {
		out[i] = it.Product.Slug
	}
	return out
}

// ---- layout ---------------------------------------------------------------------------------

func TestLayout(t *testing.T) {
	e := newEnv(t)

	t.Run("enabled blocks in position order, each with its own endpoint", func(t *testing.T) {
		var blocks []layoutBlock
		h := e.get("/api/home", &blocks)
		want := []string{"banners", "shortcuts", "deals", "bestsellers", "gift-cards"}
		if got := e.layoutIDs(); !slices.Equal(got, want) {
			t.Fatalf("order = %v, want %v", got, want)
		}
		for _, b := range blocks {
			if !strings.HasPrefix(b.Endpoint, "/api/home/") || b.Type == "" {
				t.Errorf("block %+v: bad endpoint/type", b)
			}
		}
		if blocks[3].ShowAll == nil || *blocks[3].ShowAll != "/store" || blocks[0].ShowAll != nil {
			t.Errorf("show_all: bestsellers %v, banners %v", blocks[3].ShowAll, blocks[0].ShowAll)
		}
		if cc := h.Get("Cache-Control"); cc != "public, max-age=60" {
			t.Errorf("Cache-Control = %q", cc)
		}
	})

	t.Run("a disabled block is not in the layout", func(t *testing.T) {
		e.exec(`UPDATE layout.blocks SET enabled = false WHERE id = 'deals'`)
		t.Cleanup(func() { e.exec(`UPDATE layout.blocks SET enabled = true WHERE id = 'deals'`) })
		if got := e.layoutIDs(); slices.Contains(got, "deals") || len(got) != 4 {
			t.Fatalf("layout = %v, want no deals", got)
		}
	})

	t.Run("reordering is a database update", func(t *testing.T) {
		e.exec(`UPDATE layout.blocks SET position = 5 WHERE id = 'gift-cards'`)
		if got := e.layoutIDs(); got[0] != "gift-cards" {
			t.Fatalf("layout = %v, want gift-cards first", got)
		}
	})

	t.Run("the seed keeps database edits", func(t *testing.T) {
		e.exec(`UPDATE layout.blocks SET enabled = false, title = 'Edited' WHERE id = 'bestsellers'`)
		if err := seed.Run(context.Background(), e.pool); err != nil {
			t.Fatal(err)
		}
		var enabled bool
		var title string
		if err := e.pool.QueryRow(context.Background(),
			`SELECT enabled, title FROM layout.blocks WHERE id = 'bestsellers'`).Scan(&enabled, &title); err != nil {
			t.Fatal(err)
		}
		if enabled || title != "Edited" {
			t.Fatalf("seed reset the block: enabled=%v title=%q", enabled, title)
		}
	})

	t.Run("show_all must be a site-relative path", func(t *testing.T) {
		for _, href := range []string{"https://evil.example", "//evil.example", `/\evil.example`, "javascript:alert(1)"} {
			_, err := e.pool.Exec(context.Background(),
				`UPDATE layout.blocks SET show_all_href = $1 WHERE id = 'deals'`, href)
			if err == nil {
				t.Errorf("show_all_href %q was accepted", href)
			}
		}
	})
}

// ---- blocks ---------------------------------------------------------------------------------

func TestBanners(t *testing.T) {
	e := newEnv(t)
	var res struct {
		Hero *struct{ ID, Href string }
		Side []struct {
			ID        string
			ImageURLs []string `json:"image_urls"`
		}
	}
	h := e.get("/api/home/banners", &res)
	if res.Hero == nil || res.Hero.ID != "winter-sale" || len(res.Side) != 3 {
		t.Fatalf("banners = %+v", res)
	}
	if h.Get("Cache-Control") != "public, max-age=60" {
		t.Errorf("no cache header")
	}

	// A side banner outside its window disappears; a scheduled one appears only when due.
	e.exec(`UPDATE banners.banners SET starts_at = now() - interval '2 days', ends_at = now() - interval '1 day' WHERE id = 'nintendo'`)
	e.exec(`INSERT INTO banners.banners (id, slot, position, title, cta_text, href, color_from, color_to, accent, starts_at)
	        VALUES ('future', 'side', 0, 'Soon', 'Go', '/store', '#000000', '#111111', '#ffffff', now() + interval '1 day')`)
	e.get("/api/home/banners", &res)
	var ids []string
	for _, s := range res.Side {
		ids = append(ids, s.ID)
	}
	if want := []string{"gift-cards", "subscriptions"}; !slices.Equal(ids, want) {
		t.Fatalf("side banners = %v, want %v", ids, want)
	}
}

func TestShortcuts(t *testing.T) {
	e := newEnv(t)
	var res struct {
		Items []struct{ ID, Label, Icon, Href string }
	}
	e.get("/api/home/shortcuts", &res)
	if len(res.Items) != 11 || res.Items[0].ID != "games" || res.Items[4].Href != "/store?platform=steam" {
		t.Fatalf("shortcuts = %+v", res.Items)
	}
}

func TestDeals(t *testing.T) {
	e := newEnv(t)
	var res productRow
	e.get("/api/home/deals", &res)
	if len(res.Items) != 12 {
		t.Fatalf("deals = %d, want 12", len(res.Items))
	}
	for _, it := range res.Items {
		end, err := time.Parse(time.RFC3339Nano, it.EndsAt)
		if err != nil || !end.After(time.Now()) || !it.Product.InStock || it.Product.LowestPriceCents == nil {
			t.Fatalf("deal %s: ends %q, in stock %v", it.Product.Slug, it.EndsAt, it.Product.InStock)
		}
	}
	first, second := res.Items[0].Product.Slug, res.Items[1].Product.Slug

	// Sold out -> hidden. Ended -> hidden.
	e.exec(`UPDATE keys SET status = 'sold' WHERE offer_id IN
	          (SELECT o.id FROM offers o JOIN products p ON p.id = o.product_id WHERE p.slug = $1)`, first)
	e.exec(`UPDATE deals.deals SET starts_at = now() - interval '2 hours', ends_at = now() - interval '1 hour' WHERE product_slug = $1`, second)
	e.get("/api/home/deals", &res)
	if got := res.slugs(); slices.Contains(got, first) || slices.Contains(got, second) || len(got) != 10 {
		t.Fatalf("deals = %v: sold-out %s or ended %s still shown", got, first, second)
	}

	// Re-seeding gives the ended demo deal a new window; running deals keep theirs.
	running, before := res.Items[0].Product.Slug, res.Items[0].EndsAt
	if err := seed.Run(context.Background(), e.pool); err != nil {
		t.Fatal(err)
	}
	e.get("/api/home/deals", &res)
	if !slices.Contains(res.slugs(), second) {
		t.Fatalf("after reseed the ended deal %s is still missing: %v", second, res.slugs())
	}
	for _, it := range res.Items {
		if it.Product.Slug == running && it.EndsAt != before {
			t.Fatalf("reseed moved the running deal %s: %s -> %s", running, before, it.EndsAt)
		}
	}
}

func TestGiftCards(t *testing.T) {
	e := newEnv(t)
	var res struct {
		Items []struct {
			ColorFrom string `json:"color_from"`
			Product   catalog.ProductSummary
		}
	}
	e.get("/api/home/gift-cards", &res)
	if len(res.Items) != 6 || res.Items[0].Product.Slug != "steam-gift-card-20-eur-steam-key-europe" || res.Items[0].ColorFrom == "" {
		t.Fatalf("gift cards = %+v", res.Items)
	}
	for _, it := range res.Items {
		if it.Product.Kind != "gift_card" {
			t.Errorf("%s is a %s", it.Product.Slug, it.Product.Kind)
		}
	}
	// A tile whose product no longer exists in the catalog simply drops out.
	e.exec(`INSERT INTO giftcards.tiles (product_slug, position, color_from, color_to) VALUES ('gone', 1, '#000000', '#000000')`)
	e.get("/api/home/gift-cards", &res)
	if len(res.Items) != 6 {
		t.Fatalf("unknown product changed the row: %d items", len(res.Items))
	}
}

func TestBestsellers(t *testing.T) {
	e := newEnv(t)

	t.Run("ranked by seeded baseline", func(t *testing.T) {
		var res productRow
		e.get("/api/home/bestsellers", &res)
		if len(res.Items) != 12 || res.Items[0].Rank != 1 || res.Items[0].Product.Slug != "grand-theft-auto-v-pc-steam-key-global" {
			t.Fatalf("bestsellers = %v", res.slugs())
		}
	})

	t.Run("a fulfilled purchase moves a product up; a declined one doesn't", func(t *testing.T) {
		const a, b = "elden-ring-pc-steam-key-global", "hades-pc-steam-key-global"
		e.exec(`UPDATE bestsellers.product_sales SET baseline_units = 0`)
		e.exec(`UPDATE bestsellers.product_sales SET baseline_units = 5 WHERE product_slug = $1`, a)
		e.exec(`INSERT INTO bestsellers.product_sales (product_slug, baseline_units) VALUES ($1, 4)`, b)

		top2 := func() []string {
			var res productRow
			e.get("/api/home/bestsellers", &res)
			return res.slugs()[:2]
		}
		if got := top2(); !slices.Equal(got, []string{a, b}) {
			t.Fatalf("before: %v", got)
		}

		cookie := e.signUp()
		offer := e.cheapestOffer(b)
		if code := e.checkout(cookie, offer, 2, "decline"); code != http.StatusPaymentRequired {
			t.Fatalf("declined checkout: %d", code)
		}
		if got := top2(); !slices.Equal(got, []string{a, b}) {
			t.Fatalf("a declined order counted: %v", got)
		}
		if code := e.checkout(cookie, offer, 2, "success"); code != http.StatusCreated {
			t.Fatalf("checkout: %d", code)
		}
		if got := top2(); !slices.Equal(got, []string{b, a}) {
			t.Fatalf("after buying 2 of %s: %v", b, got)
		}

		// Replaying all fulfilled orders (what startup does) counts nothing twice.
		svc := orders.NewService(e.pool, nil, server.NewBestsellers(e.pool, catalog.NewService(catalog.NewStore(e.pool))))
		n, err := svc.ReplayFulfilled(context.Background(), time.Now().Add(-time.Hour))
		if err != nil || n != 0 {
			t.Fatalf("replay applied %d orders (%v), want 0: the order was already counted", n, err)
		}
		var sold int
		if err := e.pool.QueryRow(context.Background(),
			`SELECT units_sold FROM bestsellers.product_sales WHERE product_slug = $1`, b).Scan(&sold); err != nil || sold != 2 {
			t.Fatalf("units_sold = %d (%v), want 2", sold, err)
		}
	})
}

func (e *env) signUp() *http.Cookie {
	e.t.Helper()
	svc := auth.NewService(auth.NewStore(e.pool), auth.NewHasher(bcrypt.MinCost))
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	_, token, err := svc.Register(context.Background(), fmt.Sprintf("buyer-%x@example.test", b), "correct horse battery")
	if err != nil {
		e.t.Fatalf("register: %v", err)
	}
	return &http.Cookie{Name: auth.CookieName, Value: token}
}

func (e *env) cheapestOffer(slug string) int64 {
	e.t.Helper()
	var p catalog.ProductDetail
	e.get("/api/products/"+slug, &p)
	if len(p.Offers) == 0 || !p.Offers[0].InStock {
		e.t.Fatalf("%s has no offer in stock", slug)
	}
	return p.Offers[0].ID
}

func (e *env) checkout(cookie *http.Cookie, offerID int64, qty int, payment string) int {
	e.t.Helper()
	body := fmt.Sprintf(`{"items":[{"offer_id":%d,"quantity":%d}],"payment":%q}`, offerID, qty, payment)
	r := httptest.NewRequest(http.MethodPost, "/api/checkout", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6], b[8] = b[6]&0x0f|0x40, b[8]&0x3f|0x80
	r.Header.Set("Idempotency-Key", fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:]))
	r.AddCookie(cookie)
	rec := httptest.NewRecorder()
	e.api.ServeHTTP(rec, r)
	return rec.Code
}

// ---- module boundaries ----------------------------------------------------------------------

// TestBlocksOnlyQueryTheirOwnSchema reads the SQL in each block package and fails if it names
// a table outside the package's own schema: no reading the catalog's, the orders' or another
// block's tables. This is what keeps "each block could be its own service" true over time.
func TestBlocksOnlyQueryTheirOwnSchema(t *testing.T) {
	ownSchema := map[string]string{
		"layout": "layout", "banners": "banners", "bestsellers": "bestsellers",
		"deals": "deals", "shortcuts": "shortcuts", "giftcards": "giftcards",
	}
	// Our SQL writes keywords in upper case and names in lower case, so matching case-sensitively
	// skips prose in comments ("comes from the catalog") and keywords ("UPDATE SET").
	tableRef := regexp.MustCompile(`\b(?:FROM|JOIN|INTO|UPDATE)\s+([a-z_][a-z0-9_]*(?:\.[a-z_][a-z0-9_]*)?)\s*(\()?`)
	cteName := regexp.MustCompile(`\b([a-z_][a-z0-9_]*)\s+AS\s*\(`)

	for dir, schema := range ownSchema {
		own := 0 // references to the package's own schema: proves the regexp still finds SQL
		files, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil || len(files) == 0 {
			t.Fatalf("%s: no Go files (%v)", dir, err)
		}
		for _, f := range files {
			if strings.HasSuffix(f, "_test.go") {
				continue
			}
			src, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			ctes := map[string]bool{}
			for _, m := range cteName.FindAllStringSubmatch(string(src), -1) {
				ctes[strings.ToLower(m[1])] = true
			}
			for _, m := range tableRef.FindAllStringSubmatch(string(src), -1) {
				name := strings.ToLower(m[1])
				if m[2] == "(" || ctes[name] { // a function call (unnest(...)) or a CTE
					continue
				}
				if !strings.HasPrefix(name, schema+".") {
					t.Errorf("%s queries %q; block %q may only use schema %q", f, name, dir, schema)
				}
				own++
			}
		}
		if own == 0 {
			t.Errorf("%s: found no SQL table references at all; is the regexp still right?", dir)
		}
	}
}

// ---- maintenance loop -----------------------------------------------------------------------

// TestMaintenanceRun: one run of the production task list (what the loop does every interval)
// repairs the homepage without a restart.
func TestMaintenanceRun(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	run := func(seedDemo bool) {
		t.Helper()
		loop := &maintenance.Loop{Tasks: server.MaintenanceTasks(e.pool, seedDemo), Logger: slog.New(slog.NewTextHandler(io.Discard, nil))}
		if failed := loop.RunOnce(ctx); failed != 0 {
			t.Fatalf("%d maintenance tasks failed", failed)
		}
	}
	dealSlugs := func() []string {
		var res productRow
		e.get("/api/home/deals", &res)
		return res.slugs()
	}
	endsAt := func(slug string) time.Time {
		t.Helper()
		var at time.Time
		if err := e.pool.QueryRow(ctx, `SELECT ends_at FROM deals.deals WHERE product_slug = $1`, slug).Scan(&at); err != nil {
			t.Fatal(err)
		}
		return at
	}

	t.Run("an ended demo deal comes back after one run", func(t *testing.T) {
		slug := dealSlugs()[0]
		e.exec(`UPDATE deals.deals SET starts_at = now() - interval '7 days', ends_at = now() - interval '1 minute' WHERE product_slug = $1`, slug)
		if slices.Contains(dealSlugs(), slug) {
			t.Fatalf("ended deal %s still shown", slug)
		}

		run(false) // SEED_DEMO_DATA=false: demo deals are left alone
		if slices.Contains(dealSlugs(), slug) {
			t.Fatalf("deal %s renewed although demo data is off", slug)
		}

		run(true)
		if !slices.Contains(dealSlugs(), slug) || !endsAt(slug).After(time.Now()) {
			t.Fatalf("deal %s not renewed (ends %s)", slug, endsAt(slug))
		}
	})

	t.Run("running, deleted and non-demo deals are not touched", func(t *testing.T) {
		running := dealSlugs()[1]
		before := endsAt(running)
		deleted := dealSlugs()[2]
		e.exec(`DELETE FROM deals.deals WHERE product_slug = $1`, deleted)
		e.exec(`INSERT INTO deals.deals (product_slug, starts_at, ends_at) VALUES ('hades-pc-epic-games-key-global', now() - interval '2 days', now() - interval '1 day')`)

		run(true)
		if !endsAt(running).Equal(before) {
			t.Errorf("running deal %s moved: %s -> %s", running, before, endsAt(running))
		}
		if slices.Contains(dealSlugs(), deleted) {
			t.Errorf("deleted demo deal %s came back", deleted)
		}
		if endsAt("hades-pc-epic-games-key-global").After(time.Now()) {
			t.Error("a non-demo deal was renewed")
		}
	})

	t.Run("a lost bestseller notification is repaired", func(t *testing.T) {
		const slug = "hades-pc-steam-key-global"
		if code := e.checkout(e.signUp(), e.cheapestOffer(slug), 3, "success"); code != http.StatusCreated {
			t.Fatalf("checkout: %d", code)
		}
		sold := func() int {
			t.Helper()
			var n int
			if err := e.pool.QueryRow(ctx, `SELECT units_sold FROM bestsellers.product_sales WHERE product_slug = $1`, slug).Scan(&n); err != nil {
				t.Fatal(err)
			}
			return n
		}
		if sold() != 3 {
			t.Fatalf("units_sold = %d after checkout, want 3", sold())
		}
		// Simulate the notification never arriving.
		e.exec(`DELETE FROM bestsellers.recorded_orders`)
		e.exec(`UPDATE bestsellers.product_sales SET units_sold = 0`)

		run(true)
		if sold() != 3 {
			t.Fatalf("units_sold = %d after one run, want 3", sold())
		}
		run(true) // idempotent: a second run adds nothing
		if sold() != 3 {
			t.Fatalf("units_sold = %d after a second run, want 3", sold())
		}
	})

	t.Run("a stale reservation is released", func(t *testing.T) {
		var orderID, keyID int64
		var userID int64
		if err := e.pool.QueryRow(ctx, `SELECT id FROM users LIMIT 1`).Scan(&userID); err != nil {
			t.Fatal(err)
		}
		if err := e.pool.QueryRow(ctx, `
			INSERT INTO orders (user_id, status, total_cents, idempotency_key, request_hash, created_at)
			VALUES ($1, 'pending', 100, gen_random_uuid(), decode(repeat('00', 32), 'hex'), now() - interval '1 hour')
			RETURNING id`, userID).Scan(&orderID); err != nil {
			t.Fatal(err)
		}
		var itemID int64
		if err := e.pool.QueryRow(ctx, `
			INSERT INTO order_items (order_id, offer_id, quantity, unit_price_cents, product_slug, product_name, seller_name)
			SELECT $1, o.id, 1, 100, 'x', 'x', 'x' FROM offers o LIMIT 1 RETURNING id`, orderID).Scan(&itemID); err != nil {
			t.Fatal(err)
		}
		if err := e.pool.QueryRow(ctx, `
			UPDATE keys SET status = 'reserved', order_item_id = $1
			WHERE id = (SELECT k.id FROM keys k JOIN order_items oi ON oi.offer_id = k.offer_id
			            WHERE oi.id = $1 AND k.status = 'available' LIMIT 1)
			RETURNING id`, itemID).Scan(&keyID); err != nil {
			t.Fatal(err)
		}

		run(true)
		var status, keyStatus string
		if err := e.pool.QueryRow(ctx, `SELECT o.status, k.status FROM orders o, keys k WHERE o.id = $1 AND k.id = $2`,
			orderID, keyID).Scan(&status, &keyStatus); err != nil {
			t.Fatal(err)
		}
		if status != "expired" || keyStatus != "available" {
			t.Fatalf("order %s, key %s; want expired, available", status, keyStatus)
		}
	})
}
