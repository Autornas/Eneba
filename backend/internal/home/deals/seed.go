package deals

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// seedDeals: product slug and how long the deal runs from the moment it is (re)seeded.
// Picked among the seed's biggest discounts (44-60 % off retail), across platforms.
var seedDeals = []struct {
	slug  string
	hours int32
}{
	{"call-of-duty-black-ops-6-pc-steam-key-global", 6},
	{"cyberpunk-2077-ps5-psn-key-europe", 18},
	{"marvels-spider-man-2-ps5-psn-key-united-states", 30},
	{"hades-pc-steam-key-global", 42},
	{"starfield-pc-steam-key-global", 54},
	{"mario-kart-8-deluxe-nintendo-switch-eshop-key-europe", 66},
	{"god-of-war-ragnarok-ps5-psn-key-europe", 78},
	{"baldurs-gate-3-pc-gog-key-global", 90},
	{"forza-horizon-5-pc-steam-key-global", 102},
	{"diablo-iv-pc-steam-key-global", 114},
	{"alan-wake-2-pc-epic-games-key-global", 126},
	{"stardew-valley-nintendo-switch-eshop-key-north-america", 138},
}

// Seed inserts the demo deals with staggered end times.
//
// Real deals end; demo deals should not leave the homepage empty a week after deploying.
// So a seeded deal whose window has passed gets a fresh one on the next start (Render's free
// tier restarts the service often). A deal that is still running is never touched, which
// keeps the seed idempotent: running it twice in a row changes nothing.
func Seed(ctx context.Context, db *pgxpool.Pool) error {
	slugs := make([]string, len(seedDeals))
	hours := make([]int32, len(seedDeals))
	for i, d := range seedDeals {
		slugs[i], hours[i] = d.slug, d.hours
	}
	_, err := db.Exec(ctx, `
		INSERT INTO deals.deals AS d (product_slug, position, starts_at, ends_at)
		SELECT t.slug, t.ord::int, now(), now() + make_interval(hours => t.hours)
		FROM unnest($1::text[], $2::int[]) WITH ORDINALITY AS t(slug, hours, ord)
		ON CONFLICT (product_slug) DO UPDATE
		    SET starts_at = EXCLUDED.starts_at, ends_at = EXCLUDED.ends_at
		    WHERE d.ends_at <= now()`, slugs, hours)
	if err != nil {
		return fmt.Errorf("seed deals: %w", err)
	}
	return nil
}
