// Package shortcuts serves GET /api/home/shortcuts: the row of icons under the banners, each
// a link into the store with a filter applied. It owns the shortcuts schema.
package shortcuts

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

// Shortcut is one icon link. Icon names a generic glyph the frontend draws.
type Shortcut struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Icon  string `json:"icon"`
	Href  string `json:"href"`
}

type Response struct {
	Items []Shortcut `json:"items"`
}

// Store reads shortcuts.shortcuts.
type Store struct{ db *pgxpool.Pool }

func NewStore(db *pgxpool.Pool) *Store { return &Store{db: db} }

func (s *Store) All(ctx context.Context) ([]Shortcut, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, label, icon, href FROM shortcuts.shortcuts ORDER BY position, id`)
	if err != nil {
		return nil, fmt.Errorf("load shortcuts: %w", err)
	}
	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Shortcut])
	if err != nil {
		return nil, fmt.Errorf("load shortcuts: %w", err)
	}
	return items, nil
}

type Service struct{ store *Store }

func NewService(store *Store) *Service { return &Service{store: store} }

func (s *Service) Shortcuts(ctx context.Context) (Response, error) {
	items, err := s.store.All(ctx)
	return Response{Items: items}, err
}

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) Register(r chi.Router) { r.Get("/home/shortcuts", h.get) }

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.Shortcuts(r.Context())
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.CachePublic(w, home.CacheFor)
	httpx.WriteJSON(w, http.StatusOK, res)
}

// Seed inserts the demo shortcuts (ON CONFLICT DO NOTHING: database edits survive restarts).
// The hrefs use the store's public filter parameters; slugs match the catalog's platforms.
func Seed(ctx context.Context, db *pgxpool.Pool) error {
	_, err := db.Exec(ctx, `
		INSERT INTO shortcuts.shortcuts (id, position, label, icon, href)
		VALUES ('games',         10, 'Games',         'gamepad',      '/store?kind=game'),
		       ('gift-cards',    20, 'Gift cards',    'gift-card',    '/store?kind=gift_card'),
		       ('subscriptions', 30, 'Subscriptions', 'subscription', '/store?kind=subscription'),
		       ('dlc',           40, 'DLC',           'puzzle',       '/store?kind=dlc'),
		       ('steam',         50, 'Steam',         'monitor',      '/store?platform=steam'),
		       ('psn',           60, 'PSN',           'gamepad',      '/store?platform=playstation'),
		       ('xbox',          70, 'Xbox',          'gamepad',      '/store?platform=xbox'),
		       ('nintendo',      80, 'Nintendo',      'handheld',     '/store?platform=nintendo'),
		       ('epic-games',    90, 'Epic Games',    'monitor',      '/store?platform=epic-games'),
		       ('gog',          100, 'GOG',           'monitor',      '/store?platform=gog'),
		       ('deals',        110, 'Top deals',     'tag',          '/store?sort=discount')
		ON CONFLICT (id) DO NOTHING`)
	if err != nil {
		return fmt.Errorf("seed shortcuts: %w", err)
	}
	return nil
}
