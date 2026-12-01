package layout

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Seed creates the default homepage layout. ON CONFLICT DO NOTHING: a block that already
// exists keeps its current position, title and enabled flag, so a layout changed in the
// database survives restarts (the seed runs on every start).
func Seed(ctx context.Context, db *pgxpool.Pool) error {
	_, err := db.Exec(ctx, `
		INSERT INTO layout.blocks (id, type, title, endpoint, show_all_href, position)
		VALUES ('banners',     'banners',     '',                     '/api/home/banners',     NULL,                     10),
		       ('shortcuts',   'shortcuts',   '',                     '/api/home/shortcuts',   NULL,                     20),
		       ('deals',       'deals',       'Deals of the day',     '/api/home/deals',       '/store?sort=discount',   30),
		       ('bestsellers', 'bestsellers', 'Bestsellers',          '/api/home/bestsellers', '/store',                 40),
		       ('gift-cards',  'gift_cards',  'Popular gift cards',   '/api/home/gift-cards',  '/store?kind=gift_card',  50)
		ON CONFLICT (id) DO NOTHING`)
	if err != nil {
		return fmt.Errorf("seed homepage layout: %w", err)
	}
	return nil
}
