// Package server wires feature handlers into one chi router.
package server

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Autornas/Eneba/backend/internal/auth"
	"github.com/Autornas/Eneba/backend/internal/catalog"
	"github.com/Autornas/Eneba/backend/internal/health"
	"github.com/Autornas/Eneba/backend/internal/httpx"
	"github.com/Autornas/Eneba/backend/internal/orders"
)

type Deps struct {
	Logger *slog.Logger
	DB     *pgxpool.Pool

	CookieSecure     bool
	BcryptCost       int
	TrustedProxyHops int
	AuthRatePerMin   int

	Payments orders.PaymentProvider // nil -> simulated test payments
}

func NewRouter(d Deps) http.Handler {
	r := chi.NewRouter()
	// No middleware.RealIP: it trusts client-supplied X-Forwarded-For/X-Real-IP and would make
	// the rate limit spoofable. httpx.ClientIP reads the header with a trusted hop count instead.
	r.Use(middleware.RequestID)
	r.Use(httpx.RequestLogger(d.Logger)) // logs method/path/status only: never cookies or bodies
	r.Use(middleware.Recoverer)

	healthH := health.NewHandler(d.DB)
	coverH := catalog.NewCoverHandler(d.DB)
	catalogH := catalog.NewHandler(catalog.NewService(catalog.NewStore(d.DB)))
	authSvc := auth.NewService(auth.NewStore(d.DB), auth.NewHasher(d.BcryptCost))
	authH := auth.NewHandler(authSvc, d.CookieSecure, httpx.NewRateLimiter(d.AuthRatePerMin, time.Minute), d.TrustedProxyHops)
	payments := d.Payments
	if payments == nil {
		payments = orders.SimulatedProvider{Delay: 400 * time.Millisecond}
	}
	ordersH := orders.NewHandler(orders.NewService(d.DB, payments))

	r.Route("/api", func(r chi.Router) {
		r.Use(httpx.RequireJSON)      // CSRF: mutating requests must be application/json (415 otherwise)
		r.Use(auth.LoadUser(authSvc)) // puts the signed-in user (if any) in the request context

		r.Get("/health", healthH.Get)
		r.Get("/covers/{slug}.svg", coverH.Get)
		catalogH.Register(r)
		authH.Register(r)
		ordersH.Register(r) // POST /checkout, GET /orders, GET /orders/{id}: all behind RequireAuth
	})

	r.NotFound(func(w http.ResponseWriter, _ *http.Request) {
		httpx.WriteError(w, httpx.ErrNotFound)
	})
	return r
}
