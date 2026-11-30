package seed

import (
	"context"
	"testing"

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
