// Package server wires feature handlers into one chi router.
package server

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Autornas/Eneba/backend/internal/catalog"
	"github.com/Autornas/Eneba/backend/internal/health"
	"github.com/Autornas/Eneba/backend/internal/httpx"
)

type Deps struct {
	Logger *slog.Logger
	DB     *pgxpool.Pool
}

func NewRouter(d Deps) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(httpx.RequestLogger(d.Logger))
	r.Use(middleware.Recoverer)

	healthH := health.NewHandler(d.DB)
	coverH := catalog.NewCoverHandler(d.DB)
	catalogH := catalog.NewHandler(catalog.NewService(catalog.NewStore(d.DB)))

	r.Route("/api", func(r chi.Router) {
		r.Get("/health", healthH.Get)
		r.Get("/covers/{slug}.svg", coverH.Get)
		catalogH.Register(r)

		// Feature routes are mounted here as they are built:
		// r.Mount("/auth", auth.Routes(...))
		// r.Mount("/home", home.Routes(...))
		// r.Mount("/cart", cart.Routes(...))
		// r.Mount("/orders", orders.Routes(...))
	})

	r.NotFound(func(w http.ResponseWriter, _ *http.Request) {
		httpx.WriteError(w, httpx.ErrNotFound)
	})
	return r
}
