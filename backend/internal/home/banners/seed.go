package banners

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// cover is the catalog's public cover URL for a product. Only a URL string: the banners
// module never reads product tables.
func cover(slug string) string { return "/api/covers/" + slug + ".svg" }

// Seed inserts the demo banners. ON CONFLICT DO NOTHING: edits made in the database (copy,
// colours, dates) survive restarts.
func Seed(ctx context.Context, db *pgxpool.Pool) error {
	type row struct {
		id, slot                   string
		pos                        int
		title, subtitle, cta, href string
		from, to, accent           string
		images                     []string
	}
	rows := []row{
		{"winter-sale", "hero", 0,
			"Winter Sale", "Big discounts on top games. Keys delivered instantly.", "Shop deals", "/store?sort=discount",
			"#1b8a6b", "#0b3d5c", "#84e916",
			[]string{cover("cyberpunk-2077-pc-steam-key-global"), cover("elden-ring-pc-steam-key-global"), cover("baldurs-gate-3-pc-steam-key-global")}},
		{"gift-cards", "side", 1,
			"Gift cards", "Top up any wallet", "Browse", "/store?kind=gift_card",
			"#7a1fd1", "#2a0b63", "#fad318",
			[]string{cover("steam-gift-card-50-eur-steam-key-europe")}},
		{"nintendo", "side", 2,
			"Nintendo picks", "Switch games and eShop cards", "Explore", "/store?platform=nintendo",
			"#d12a4f", "#4a0b3a", "#ffffff",
			[]string{cover("mario-kart-8-deluxe-nintendo-switch-eshop-key-europe")}},
		{"subscriptions", "side", 3,
			"Subscriptions", "Game Pass, PS Plus & more", "See all", "/store?kind=subscription",
			"#127a3a", "#0a2f2a", "#63e3c2",
			[]string{cover("xbox-game-pass-ultimate-1-month-xbox-live-key-global")}},
	}
	for _, r := range rows {
		if _, err := db.Exec(ctx, `
			INSERT INTO banners.banners
			    (id, slot, position, title, subtitle, cta_text, href, color_from, color_to, accent, image_urls, starts_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, '2026-01-01T00:00:00Z')
			ON CONFLICT (id) DO NOTHING`,
			r.id, r.slot, r.pos, r.title, r.subtitle, r.cta, r.href, r.from, r.to, r.accent, r.images); err != nil {
			return fmt.Errorf("seed banner %q: %w", r.id, err)
		}
	}
	return nil
}
