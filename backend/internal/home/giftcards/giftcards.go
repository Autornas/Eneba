// Package giftcards serves GET /api/home/gift-cards: a row of large coloured tiles, one per
// gift card. It owns the giftcards schema (which cards, in which order, in which colours);
// names, prices and stock come from the catalog through the Products interface.
package giftcards

import (
	"context"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Autornas/Eneba/backend/internal/catalog"
	"github.com/Autornas/Eneba/backend/internal/home"
	"github.com/Autornas/Eneba/backend/internal/httpx"
)

// Products is what this block needs from the catalog (catalog.Service implements it).
type Products interface {
	Cards(ctx context.Context, slugs []string) ([]catalog.ProductSummary, error)
}

// Tile is one gift card. Out-of-stock cards stay in the row (shown as such): the tile is
// about the brand, and the row should not reshuffle whenever one denomination sells out.
type Tile struct {
	ColorFrom string                 `json:"color_from"`
	ColorTo   string                 `json:"color_to"`
	Product   catalog.ProductSummary `json:"product"`
}

type Response struct {
	Items []Tile `json:"items"`
}

type tile struct{ slug, from, to string }

// Store reads giftcards.tiles.
type Store struct{ db *pgxpool.Pool }

func NewStore(db *pgxpool.Pool) *Store { return &Store{db: db} }

func (s *Store) Tiles(ctx context.Context, limit int) ([]tile, error) {
	rows, err := s.db.Query(ctx, `
		SELECT product_slug, color_from, color_to
		FROM giftcards.tiles
		ORDER BY position, product_slug
		LIMIT $1`, limit)
	if err != nil {
		return nil, fmt.Errorf("load gift card tiles: %w", err)
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (tile, error) {
		var t tile
		err := row.Scan(&t.slug, &t.from, &t.to)
		return t, err
	})
	if err != nil {
		return nil, fmt.Errorf("load gift card tiles: %w", err)
	}
	return out, nil
}

type Service struct {
	store    *Store
	products Products
}

func NewService(store *Store, products Products) *Service {
	return &Service{store: store, products: products}
}

func (s *Service) GiftCards(ctx context.Context) (Response, error) {
	tiles, err := s.store.Tiles(ctx, catalog.MaxCards)
	if err != nil {
		return Response{}, err
	}
	slugs := make([]string, len(tiles))
	style := make(map[string]tile, len(tiles))
	for i, t := range tiles {
		slugs[i] = t.slug
		style[t.slug] = t
	}
	cards, err := s.products.Cards(ctx, slugs)
	if err != nil {
		return Response{}, fmt.Errorf("gift cards: %w", err)
	}
	res := Response{Items: make([]Tile, 0, len(cards))}
	for _, c := range cards { // Cards keeps our order and skips products that no longer exist
		t := style[c.Slug]
		res.Items = append(res.Items, Tile{ColorFrom: t.from, ColorTo: t.to, Product: c})
	}
	return res, nil
}

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) Register(r chi.Router) { r.Get("/home/gift-cards", h.get) }

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.GiftCards(r.Context())
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.CachePublic(w, home.CacheFor)
	httpx.WriteJSON(w, http.StatusOK, res)
}

// Seed inserts the demo tiles (ON CONFLICT DO NOTHING: database edits survive restarts).
// Colours are our own palette, not the brands'.
func Seed(ctx context.Context, db *pgxpool.Pool) error {
	_, err := db.Exec(ctx, `
		INSERT INTO giftcards.tiles (product_slug, position, color_from, color_to)
		VALUES ('steam-gift-card-20-eur-steam-key-europe',                   10, '#1d3b6e', '#0c1730'),
		       ('playstation-store-gift-card-20-eur-psn-key-europe',         20, '#2056c9', '#0d2466'),
		       ('xbox-gift-card-25-usd-xbox-live-key-united-states',         30, '#1f8f4a', '#0b3b1f'),
		       ('nintendo-eshop-card-25-eur-eshop-key-europe',               40, '#d8344a', '#5e0f1d'),
		       ('steam-gift-card-50-eur-steam-key-europe',                   50, '#3a4a63', '#141b26'),
		       ('playstation-store-gift-card-10-gbp-psn-key-united-kingdom', 60, '#6a3fd6', '#24105c')
		ON CONFLICT (product_slug) DO NOTHING`)
	if err != nil {
		return fmt.Errorf("seed gift card tiles: %w", err)
	}
	return nil
}
