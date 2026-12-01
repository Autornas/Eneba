package catalog

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/Autornas/Eneba/backend/internal/httpx"
)

// Handler exposes the catalog over HTTP. It only parses and encodes; rules live in Service.
type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Register mounts the catalog routes on the /api router.
func (h *Handler) Register(r chi.Router) {
	r.Get("/products", h.list)
	r.Get("/products/{slug}", h.product)
	r.Get("/filters", h.filters)
	r.Get("/search/suggest", h.suggest)
}

// GET /api/products?platform=steam,xbox&region=global&kind=game&min_price=1000&max_price=5000
//
//	&q=elden&sort=price_asc&page=1&page_size=24
func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	q, err := parseListQuery(r.URL.Query())
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	page, err := h.svc.List(r.Context(), q)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, page)
}

func (h *Handler) product(w http.ResponseWriter, r *http.Request) {
	d, err := h.svc.Product(r.Context(), chi.URLParam(r, "slug"))
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, d)
}

func (h *Handler) filters(w http.ResponseWriter, r *http.Request) {
	f, err := h.svc.Filters(r.Context())
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, f)
}

func parseListQuery(v url.Values) (ListQuery, error) {
	q := ListQuery{
		Platforms: splitList(v.Get("platform")),
		Regions:   splitList(v.Get("region")),
		Kinds:     splitList(v.Get("kind")),
		Query:     v.Get("q"),
		Sort:      strings.TrimSpace(v.Get("sort")),
	}
	var err error
	if q.MinPrice, err = optInt64(v, "min_price"); err != nil {
		return q, err
	}
	if q.MaxPrice, err = optInt64(v, "max_price"); err != nil {
		return q, err
	}
	if q.Page, err = optInt(v, "page"); err != nil {
		return q, err
	}
	if q.PageSize, err = optInt(v, "page_size"); err != nil {
		return q, err
	}
	return q, nil
}

// splitList turns "steam, Xbox,,steam" into ["steam", "xbox"]: trimmed, lower-case, deduplicated.
func splitList(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		part = strings.ToLower(strings.TrimSpace(part))
		if part != "" && !contains(out, part) {
			out = append(out, part)
		}
	}
	return out
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func optInt64(v url.Values, name string) (*int64, error) {
	raw := strings.TrimSpace(v.Get(name))
	if raw == "" {
		return nil, nil
	}
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return nil, httpx.BadRequest("%s must be a whole number of cents, got %q", name, raw)
	}
	return &n, nil
}

func optInt(v url.Values, name string) (*int, error) {
	raw := strings.TrimSpace(v.Get(name))
	if raw == "" {
		return nil, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return nil, httpx.BadRequest("%s must be a whole number, got %q", name, raw)
	}
	return &n, nil
}
