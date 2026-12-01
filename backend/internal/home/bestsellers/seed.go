package bestsellers

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// baseline is the demo sales history: without it a fresh database would show an empty row
// until someone buys something. Numbers are made up; real sales are added on top.
// They are close together on purpose, so one or two real purchases visibly move a product.
var baseline = []struct {
	slug  string
	units int32
}{
	{"grand-theft-auto-v-pc-steam-key-global", 48},
	{"elden-ring-pc-steam-key-global", 45},
	{"minecraft-xbox-series-x-s-xbox-live-key-global", 43},
	{"red-dead-redemption-2-pc-steam-key-global", 40},
	{"ea-sports-fc-25-ps5-psn-key-europe", 38},
	{"cyberpunk-2077-pc-steam-key-global", 36},
	{"baldurs-gate-3-pc-steam-key-global", 34},
	{"call-of-duty-black-ops-6-pc-steam-key-global", 31},
	{"hogwarts-legacy-ps5-psn-key-europe", 29},
	{"the-legend-of-zelda-tears-of-the-kingdom-nintendo-switch-eshop-key-europe", 27},
	{"palworld-pc-steam-key-global", 25},
	{"stardew-valley-pc-steam-key-global", 22},
	{"hollow-knight-pc-steam-key-global", 20},
	{"helldivers-2-pc-steam-key-global", 18},
	{"factorio-pc-steam-key-global", 15},
	{"sea-of-thieves-pc-steam-key-global", 12},
}

// Seed sets the baseline. A row that real sales created earlier gets its baseline set too;
// units_sold is never touched. Re-running writes nothing (the WHERE skips equal values).
func Seed(ctx context.Context, db *pgxpool.Pool) error {
	slugs := make([]string, len(baseline))
	units := make([]int32, len(baseline))
	for i, b := range baseline {
		slugs[i], units[i] = b.slug, b.units
	}
	_, err := db.Exec(ctx, `
		INSERT INTO bestsellers.product_sales AS ps (product_slug, baseline_units)
		SELECT * FROM unnest($1::text[], $2::int[])
		ON CONFLICT (product_slug) DO UPDATE
		    SET baseline_units = EXCLUDED.baseline_units
		    WHERE ps.baseline_units <> EXCLUDED.baseline_units`, slugs, units)
	if err != nil {
		return fmt.Errorf("seed bestseller baseline: %w", err)
	}
	return nil
}
