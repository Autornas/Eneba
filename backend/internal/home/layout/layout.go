// Package layout serves GET /api/home: the ordered list of enabled homepage blocks.
// It knows nothing about what a block contains; each block entry only says which component
// renders it (type) and where that component gets its data (endpoint).
package layout

import (
	"context"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Autornas/Eneba/backend/internal/home"
	"github.com/Autornas/Eneba/backend/internal/httpx"
)

// Block is one entry of the homepage layout.
type Block struct {
	ID       string  `json:"id"`
	Type     string  `json:"type"`
	Title    string  `json:"title"`
	Endpoint string  `json:"endpoint"`
	ShowAll  *string `json:"show_all"` // "Show all" link, null for none
}

// Store reads the layout.blocks table.
type Store struct{ db *pgxpool.Pool }

func NewStore(db *pgxpool.Pool) *Store { return &Store{db: db} }

// Blocks returns the enabled blocks in display order.
func (s *Store) Blocks(ctx context.Context) ([]Block, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, type, title, endpoint, show_all_href
		FROM layout.blocks
		WHERE enabled
		ORDER BY position, id`)
	if err != nil {
		return nil, fmt.Errorf("load homepage layout: %w", err)
	}
	blocks, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Block])
	if err != nil {
		return nil, fmt.Errorf("load homepage layout: %w", err)
	}
	return blocks, nil
}

// Service is the layout's business logic (there is none beyond reading the table yet; it
// is the place where per-visitor layouts or A/B tests would go).
type Service struct{ store *Store }

func NewService(store *Store) *Service { return &Service{store: store} }

func (s *Service) Layout(ctx context.Context) ([]Block, error) { return s.store.Blocks(ctx) }

// Handler exposes the layout over HTTP.
type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) Register(r chi.Router) { r.Get("/home", h.get) }

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	blocks, err := h.svc.Layout(r.Context())
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.CachePublic(w, home.CacheFor)
	httpx.WriteJSON(w, http.StatusOK, blocks)
}
