package server

import (
	"log/slog"
	"net/http"
	"strings"
)

// TEMPORARY: checks that TRUSTED_PROXY_HOPS matches the real proxy chain on Render.
// Logs only the NUMBER of X-Forwarded-For entries for GET /api/filters (not used by the
// keep-warm ping or Render's health check, so these are real requests through Vercel).
// Never logs any address. Remove after the check.
func xffCount(logger *slog.Logger, trustedHops int) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodGet && r.URL.Path == "/api/filters" {
				n := 0
				for _, h := range r.Header.Values("X-Forwarded-For") {
					for _, p := range strings.Split(h, ",") {
						if strings.TrimSpace(p) != "" {
							n++
						}
					}
				}
				logger.Info("xff check", "xff_entries", n, "trusted_hops", trustedHops,
					"client_from_xff", trustedHops > 0 && n >= trustedHops)
			}
			next.ServeHTTP(w, r)
		})
	}
}
