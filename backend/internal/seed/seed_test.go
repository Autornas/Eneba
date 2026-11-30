package seed

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/Autornas/Eneba/backend/internal/database/dbtest"
)

// Runs migrations + seed on an empty database, seeds again, and checks nothing changed.
func TestRunIsIdempotent(t *testing.T) {
	pool := dbtest.New(t)
	ctx := context.Background()

	if err := Run(ctx, pool); err != nil {
		t.Fatalf("first seed: %v", err)
	}
	first, err := Count(ctx, pool)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("after first seed:  %+v", first)

	// What we inserted must match what BuildCatalog generated.
	c, _ := BuildCatalog()
	var wantOffers, wantKeys int64
	for _, o := range c.Offers {
		wantOffers++
		wantKeys += int64(len(o.Keys))
	}
	want := Counts{
		Platforms: int64(len(platforms)), Regions: int64(len(regions)), Sellers: int64(len(sellers)),
		Products: int64(len(c.Products)), Offers: wantOffers, Keys: wantKeys, AvailableKeys: wantKeys,
		OutOfStockOffers: first.OutOfStockOffers,
	}
	if first != want {
		t.Fatalf("counts after first seed = %+v, want %+v", first, want)
	}
	if first.OutOfStockOffers == 0 {
		t.Error("expected some offers without available keys")
	}

	if err := Run(ctx, pool); err != nil {
		t.Fatalf("second seed: %v", err)
	}
	second, err := Count(ctx, pool)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("after second seed: %+v", second)
	if second != first {
		t.Fatalf("seed is not idempotent: %+v -> %+v", first, second)
	}
}

// A sold key must stay sold when the seed runs again (ON CONFLICT DO NOTHING never updates).
func TestRunDoesNotResetSoldKeys(t *testing.T) {
	pool := dbtest.New(t)
	ctx := context.Background()

	if err := Run(ctx, pool); err != nil {
		t.Fatal(err)
	}
	var code string
	if err := pool.QueryRow(ctx,
		`UPDATE keys SET status = 'sold' WHERE id = (SELECT min(id) FROM keys) RETURNING code`,
	).Scan(&code); err != nil {
		t.Fatal(err)
	}
	if err := Run(ctx, pool); err != nil {
		t.Fatal(err)
	}
	var status string
	if err := pool.QueryRow(ctx, `SELECT status FROM keys WHERE code = $1`, code).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "sold" {
		t.Errorf("key status after re-seed = %q, want sold", status)
	}
}

// Every seeded product gets an edition_group, editions of one title share it, and a database
// seeded before migration 00003 (groups NULL) is backfilled without overwriting anything.
func TestEditionGroups(t *testing.T) {
	pool := dbtest.New(t)
	ctx := context.Background()
	if err := Run(ctx, pool); err != nil {
		t.Fatal(err)
	}

	var missing, groups int
	if err := pool.QueryRow(ctx,
		`SELECT count(*) FILTER (WHERE edition_group IS NULL), count(DISTINCT edition_group) FROM products`,
	).Scan(&missing, &groups); err != nil {
		t.Fatal(err)
	}
	if missing != 0 || groups != len(titles) {
		t.Fatalf("missing=%d groups=%d, want 0 and %d (one per title)", missing, groups, len(titles))
	}

	rows, _ := pool.Query(ctx, `SELECT slug FROM products WHERE edition_group = 'elden-ring' ORDER BY slug`)
	elden, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	if len(elden) != 4 {
		t.Errorf("elden-ring editions = %v, want the 4 base-game editions (DLC is its own title)", elden)
	}

	// Simulate the live database before 00003: groups unset, plus one hand-edited value.
	if _, err := pool.Exec(ctx, `UPDATE products SET edition_group = NULL`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx,
		`UPDATE products SET edition_group = 'custom' WHERE slug = 'minecraft-ps5-psn-key-europe'`); err != nil {
		t.Fatal(err)
	}
	if err := Run(ctx, pool); err != nil {
		t.Fatal(err)
	}
	var custom string
	if err := pool.QueryRow(ctx, `SELECT count(*) FILTER (WHERE edition_group IS NULL),
	                                     max(edition_group) FILTER (WHERE slug = 'minecraft-ps5-psn-key-europe')
	                              FROM products`).Scan(&missing, &custom); err != nil {
		t.Fatal(err)
	}
	if missing != 0 || custom != "custom" {
		t.Errorf("after backfill: missing=%d, minecraft group=%q; want 0 and the untouched 'custom'", missing, custom)
	}
}
