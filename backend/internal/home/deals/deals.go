// Package deals serves GET /api/home/deals: curated products with an end time, shown with a
// countdown. It owns the deals schema. Product data (name, price, stock) comes from the
// catalog through the Products interface; this package never reads catalog tables.
package deals

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Autornas/Eneba/backend/internal/catalog"
	"github.com/Autornas/Eneba/backend/internal/home"
	"github.com/Autornas/Eneba/backend/internal/httpx"
)

// MaxItems is the length of the deals row.
const MaxItems = 12

// Products is what this block needs from the catalog (catalog.Service implements it).
type Products interface {
	Cards(ctx context.Context, slugs []string) ([]catalog.ProductSummary, error)
}

// Deal is one product in the row. The price is the product's current cheapest offer (the
// price checkout charges), not a price stored with the deal.
type Deal struct {
	EndsAt  time.Time              `json:"ends_at"`
	Product catalog.ProductSummary `json:"product"`
}

type Response struct {
	Items []Deal `json:"items"`
}

type running struct {
	slug   string
	endsAt time.Time
}

// Store reads deals.deals.
type Store struct{ db *pgxpool.Pool }

func NewStore(db *pgxpool.Pool) *Store { return &Store{db: db} }

// Running returns the deals whose window contains now, in display order, up to limit.
func (s *Store) Running(ctx context.Context, now time.Time, limit int) ([]running, error) {
	rows, err := s.db.Query(ctx, `
		SELECT product_slug, ends_at
		FROM deals.deals
		WHERE starts_at <= $1 AND ends_at > $1
		ORDER BY position, ends_at, product_slug
		LIMIT $2`, now, limit)
	if err != nil {
		return nil, fmt.Errorf("load deals: %w", err)
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (running, error) {
		var d running
		err := row.Scan(&d.slug, &d.endsAt)
		return d, err
	})
	if err != nil {
		return nil, fmt.Errorf("load deals: %w", err)
	}
	return out, nil
}

type Service struct {
	store    *Store
	products Products
	now      func() time.Time
}

func NewService(store *Store, products Products) *Service {
	return &Service{store: store, products: products, now: time.Now}
}

// Deals returns the running deals whose product is in stock: a deal you can't buy is noise.
// It asks for more than MaxItems so sold-out ones can be skipped without leaving the row short.
func (s *Service) Deals(ctx context.Context) (Response, error) {
	list, err := s.store.Running(ctx, s.now(), catalog.MaxCards)
	if err != nil {
		return Response{}, err
	}
	slugs := make([]string, len(list))
	endsAt := make(map[string]time.Time, len(list))
	for i, d := range list {
		slugs[i] = d.slug
		endsAt[d.slug] = d.endsAt
	}
	cards, err := s.products.Cards(ctx, slugs)
	if err != nil {
		return Response{}, fmt.Errorf("deals: %w", err)
	}
	res := Response{Items: []Deal{}}
	for _, c := range cards {
		if c.InStock && len(res.Items) < MaxItems {
			res.Items = append(res.Items, Deal{EndsAt: endsAt[c.Slug], Product: c})
		}
	}
	return res, nil
}

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) Register(r chi.Router) { r.Get("/home/deals", h.get) }

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.Deals(r.Context())
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.CachePublic(w, home.CacheFor)
	httpx.WriteJSON(w, http.StatusOK, res)
}
