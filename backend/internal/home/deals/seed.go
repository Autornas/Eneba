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

func seedArrays() (slugs []string, hours []int32) {
	slugs = make([]string, len(seedDeals))
	hours = make([]int32, len(seedDeals))
	for i, d := range seedDeals {
		slugs[i], hours[i] = d.slug, d.hours
	}
	return slugs, hours
}

// Seed inserts the demo deals with staggered end times, then renews any that have ended.
// Existing rows are never overwritten (ON CONFLICT DO NOTHING), so running it twice in a row
// changes nothing.
func Seed(ctx context.Context, db *pgxpool.Pool) error {
	slugs, hours := seedArrays()
	if _, err := db.Exec(ctx, `
		INSERT INTO deals.deals (product_slug, position, starts_at, ends_at)
		SELECT t.slug, t.ord::int, now(), now() + make_interval(hours => t.hours)
		FROM unnest($1::text[], $2::int[]) WITH ORDINALITY AS t(slug, hours, ord)
		ON CONFLICT (product_slug) DO NOTHING`, slugs, hours); err != nil {
		return fmt.Errorf("seed deals: %w", err)
	}
	_, err := RenewEndedDemoDeals(ctx, db)
	return err
}

// RenewEndedDemoDeals gives every seeded demo deal whose window has passed a fresh window of
// its original length, starting now. Returns how many were renewed.
//
// Real deals end; demo deals must not leave the homepage empty a week after deploying. This
// runs at startup (via Seed) AND from the maintenance loop every few minutes, because with the
// keep-warm ping the server can run for weeks without a restart.
//
// It only UPDATEs: running deals are untouched, and a demo deal deleted from the table on
// purpose stays deleted (only Seed inserts, and only at startup). Non-demo deals are never
// touched, since only the seed's own slugs are matched.
func RenewEndedDemoDeals(ctx context.Context, db *pgxpool.Pool) (int64, error) {
	slugs, hours := seedArrays()
	tag, err := db.Exec(ctx, `
		UPDATE deals.deals AS d
		SET starts_at = now(), ends_at = now() + make_interval(hours => t.hours)
		FROM unnest($1::text[], $2::int[]) AS t(slug, hours)
		WHERE d.product_slug = t.slug AND d.ends_at <= now()`, slugs, hours)
	if err != nil {
		return 0, fmt.Errorf("renew ended demo deals: %w", err)
	}
	return tag.RowsAffected(), nil
}
