package catalog

import (
	"context"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Autornas/Eneba/backend/internal/httpx"
)

// MaxSuggestions is how many products the header dropdown shows.
const MaxSuggestions = 6

// suggestCache: suggestions are the same for every visitor and only change when stock or
// prices do, so a browser may reuse them briefly (typing "eld" → "eldn" → backspace → "eld"
// costs one request, not two). Short, because the price shown should be close to current.
const suggestCache = 30 * time.Second

// Suggest returns the top matches for the header search dropdown.
//
// It is NOT a second search: it runs the store's own listing query (List with q and the
// default "relevance" sort), so the dropdown and /store?q= always agree on what matches and in
// which order (in stock first, then prefix > contains > fuzzy word similarity).
//
// A query shorter than MinQueryLen returns an empty list instead of a 400: the dropdown asks
// while the user is still typing, and one letter is a normal state, not a client error.
func (s *Service) Suggest(ctx context.Context, q string) (Suggestions, error) {
	q = strings.Join(strings.Fields(q), " ") // the same normalisation List applies
	res := Suggestions{Query: q, Items: []Suggestion{}}
	if utf8.RuneCountInString(q) < MinQueryLen {
		return res, nil
	}
	size := MaxSuggestions
	page, err := s.List(ctx, ListQuery{Query: q, PageSize: &size})
	if err != nil {
		return Suggestions{}, err // includes the 400 for q longer than MaxQueryLen
	}
	res.Total = page.Total
	for _, p := range page.Items {
		res.Items = append(res.Items, Suggestion{
			Slug: p.Slug, Name: p.Name, ImageURL: p.ImageURL,
			Platform: p.Platform, LowestPriceCents: p.LowestPriceCents,
		})
	}
	return res, nil
}

// GET /api/search/suggest?q=eldn%20ring
func (h *Handler) suggest(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.Suggest(r.Context(), r.URL.Query().Get("q"))
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.CachePublic(w, suggestCache)
	httpx.WriteJSON(w, http.StatusOK, res)
}
