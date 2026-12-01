// Package bestsellers serves GET /api/home/bestsellers: products ranked by units sold.
//
// It owns the bestsellers schema and keeps its own sales totals. It never queries the orders
// tables: the orders module calls OrderFulfilled (it implements orders.FulfilmentListener)
// after each fulfilled order, and replays recent orders on startup and every few minutes.
// Recording is idempotent per order id, so a repeated or replayed notification never counts a
// sale twice.
// docs/architecture.md "Bestsellers: where the sales numbers come from" explains the trade-off.
package bestsellers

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
	"github.com/Autornas/Eneba/backend/internal/orders"
)

// MaxItems is the length of the bestsellers row.
const MaxItems = 12

// Products is what this block needs from the catalog (catalog.Service implements it).
type Products interface {
	Cards(ctx context.Context, slugs []string) ([]catalog.ProductSummary, error)
}

// Item is one ranked product. Rank counts only the products shown (1..n).
type Item struct {
	Rank    int                    `json:"rank"`
	Product catalog.ProductSummary `json:"product"`
}

type Response struct {
	Items []Item `json:"items"`
}

// Store reads and writes the bestsellers schema.
type Store struct{ db *pgxpool.Pool }

func NewStore(db *pgxpool.Pool) *Store { return &Store{db: db} }

// Top returns product slugs by total units (seeded baseline + recorded sales), best first.
// Ties are broken by slug so the order is stable between requests.
func (s *Store) Top(ctx context.Context, limit int) ([]string, error) {
	rows, err := s.db.Query(ctx, `
		SELECT product_slug
		FROM bestsellers.product_sales
		ORDER BY baseline_units + units_sold DESC, product_slug
		LIMIT $1`, limit)
	if err != nil {
		return nil, fmt.Errorf("load bestsellers: %w", err)
	}
	slugs, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("load bestsellers: %w", err)
	}
	return slugs, nil
}

// Record adds an order's units in one statement. The order id goes into recorded_orders
// first; if it was already there, the CTE returns no row and nothing is added. One statement
// means one implicit transaction: the "seen" mark and the totals can't get out of step.
// It returns whether the order was new.
func (s *Store) Record(ctx context.Context, orderID int64, slugs []string, units []int32) (bool, error) {
	tag, err := s.db.Exec(ctx, `
		WITH new_order AS (
		    INSERT INTO bestsellers.recorded_orders (order_id) VALUES ($1)
		    ON CONFLICT (order_id) DO NOTHING
		    RETURNING order_id
		)
		INSERT INTO bestsellers.product_sales AS ps (product_slug, units_sold)
		SELECT t.slug, sum(t.units)
		FROM unnest($2::text[], $3::int[]) AS t(slug, units)
		WHERE EXISTS (SELECT 1 FROM new_order)
		GROUP BY t.slug -- two offers of one product in an order would otherwise hit the row twice
		ON CONFLICT (product_slug) DO UPDATE
		    SET units_sold = ps.units_sold + EXCLUDED.units_sold, updated_at = now()`,
		orderID, slugs, units)
	if err != nil {
		return false, fmt.Errorf("record sales of order %d: %w", orderID, err)
	}
	return tag.RowsAffected() > 0, nil
}

type Service struct {
	store    *Store
	products Products
}

func NewService(store *Store, products Products) *Service {
	return &Service{store: store, products: products}
}

// Bestsellers returns the top in-stock products. It reads a few more than MaxItems so the row
// stays full when some of the top sellers are sold out.
func (s *Service) Bestsellers(ctx context.Context) (Response, error) {
	slugs, err := s.store.Top(ctx, 2*MaxItems)
	if err != nil {
		return Response{}, err
	}
	cards, err := s.products.Cards(ctx, slugs)
	if err != nil {
		return Response{}, fmt.Errorf("bestsellers: %w", err)
	}
	res := Response{Items: []Item{}}
	for _, c := range cards {
		if c.InStock && len(res.Items) < MaxItems {
			res.Items = append(res.Items, Item{Rank: len(res.Items) + 1, Product: c})
		}
	}
	return res, nil
}

// OrderFulfilled implements orders.FulfilmentListener. applied is false for an order that was
// already counted.
func (s *Service) OrderFulfilled(ctx context.Context, o orders.FulfilledOrder) (applied bool, err error) {
	slugs := make([]string, len(o.Lines))
	units := make([]int32, len(o.Lines))
	for i, l := range o.Lines {
		slugs[i], units[i] = l.ProductSlug, int32(l.Quantity)
	}
	return s.store.Record(ctx, o.ID, slugs, units)
}

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) Register(r chi.Router) { r.Get("/home/bestsellers", h.get) }

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.Bestsellers(r.Context())
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.CachePublic(w, home.CacheFor)
	httpx.WriteJSON(w, http.StatusOK, res)
}
