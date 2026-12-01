// Package banners serves GET /api/home/banners: the hero banner and the side banners next to
// it. It owns the banners schema and nothing else.
package banners

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Autornas/Eneba/backend/internal/home"
	"github.com/Autornas/Eneba/backend/internal/httpx"
)

// MaxSide is how many side banners the layout has room for (three, like the reference).
const MaxSide = 3

// Banner is one promotional tile. Colours are "#rrggbb"; the frontend paints a gradient from
// ColorFrom to ColorTo and draws the images (our generated covers) on top.
type Banner struct {
	ID        string     `json:"id"`
	Title     string     `json:"title"`
	Subtitle  string     `json:"subtitle"`
	CTAText   string     `json:"cta_text"`
	Href      string     `json:"href"`
	ColorFrom string     `json:"color_from"`
	ColorTo   string     `json:"color_to"`
	Accent    string     `json:"accent"`
	ImageURLs []string   `json:"image_urls"`
	EndsAt    *time.Time `json:"ends_at"` // null = no end date
}

// Response is the block's payload. Hero is null when no hero banner is active.
type Response struct {
	Hero *Banner  `json:"hero"`
	Side []Banner `json:"side"`
}

type banner struct {
	Banner
	slot string
}

// Store reads banners.banners.
type Store struct{ db *pgxpool.Pool }

func NewStore(db *pgxpool.Pool) *Store { return &Store{db: db} }

// Active returns the banners whose window contains now, hero first, then by position.
func (s *Store) Active(ctx context.Context, now time.Time) ([]banner, error) {
	rows, err := s.db.Query(ctx, `
		SELECT slot, id, title, subtitle, cta_text, href, color_from, color_to, accent, image_urls, ends_at
		FROM banners.banners
		WHERE starts_at <= $1 AND (ends_at IS NULL OR ends_at > $1)
		ORDER BY slot = 'hero' DESC, position, id`, now)
	if err != nil {
		return nil, fmt.Errorf("load banners: %w", err)
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (banner, error) {
		var b banner
		err := row.Scan(&b.slot, &b.ID, &b.Title, &b.Subtitle, &b.CTAText, &b.Href,
			&b.ColorFrom, &b.ColorTo, &b.Accent, &b.ImageURLs, &b.EndsAt)
		return b, err
	})
	if err != nil {
		return nil, fmt.Errorf("load banners: %w", err)
	}
	return out, nil
}

// Service picks one hero and up to MaxSide side banners out of the active ones.
type Service struct {
	store *Store
	now   func() time.Time
}

func NewService(store *Store) *Service { return &Service{store: store, now: time.Now} }

func (s *Service) Banners(ctx context.Context) (Response, error) {
	all, err := s.store.Active(ctx, s.now())
	if err != nil {
		return Response{}, err
	}
	res := Response{Side: []Banner{}}
	for _, b := range all {
		b.ImageURLs = siteRelative(b.ImageURLs)
		switch {
		case b.slot == "hero" && res.Hero == nil:
			hero := b.Banner
			res.Hero = &hero
		case b.slot == "side" && len(res.Side) < MaxSide:
			res.Side = append(res.Side, b.Banner)
		}
	}
	return res, nil
}

// siteRelative drops image URLs that are not paths on this site (defence in depth: the
// table has no CHECK on array elements).
func siteRelative(urls []string) []string {
	out := []string{}
	for _, u := range urls {
		if strings.HasPrefix(u, "/") && !strings.HasPrefix(u, "//") && !strings.Contains(u, `\`) {
			out = append(out, u)
		}
	}
	return out
}

// Handler exposes the block over HTTP.
type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) Register(r chi.Router) { r.Get("/home/banners", h.get) }

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.Banners(r.Context())
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.CachePublic(w, home.CacheFor)
	httpx.WriteJSON(w, http.StatusOK, res)
}
