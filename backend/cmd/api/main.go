// Command api is the HTTP entrypoint: it loads config, connects to Postgres,
// runs migrations and serves the REST API until it receives SIGINT/SIGTERM.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Autornas/Eneba/backend/internal/catalog"
	"github.com/Autornas/Eneba/backend/internal/config"
	"github.com/Autornas/Eneba/backend/internal/database"
	"github.com/Autornas/Eneba/backend/internal/orders"
	"github.com/Autornas/Eneba/backend/internal/seed"
	"github.com/Autornas/Eneba/backend/internal/server"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	if err := run(logger); err != nil {
		logger.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := database.Connect(ctx, cfg.DatabaseURL, cfg.DBMaxConns)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := database.Migrate(ctx, pool); err != nil {
		return err
	}

	if cfg.SeedDemo {
		if err := seed.Run(ctx, pool); err != nil {
			return err
		}
	}
	counts, err := seed.Count(ctx, pool)
	if err != nil {
		return err
	}
	logger.Info("catalog",
		"seeded", cfg.SeedDemo,
		"platforms", counts.Platforms, "regions", counts.Regions, "sellers", counts.Sellers,
		"products", counts.Products, "offers", counts.Offers, "keys", counts.Keys,
		"available_keys", counts.AvailableKeys, "out_of_stock_offers", counts.OutOfStockOffers)

	// Release keys of checkouts that died mid-way (e.g. the previous process was killed between
	// reserving and paying). The same sweep also runs before every checkout.
	released, err := orders.NewStore(pool).ExpireStale(ctx, orders.ReservationTTL)
	if err != nil {
		return err
	}
	logger.Info("stale reservations released", "keys", released)

	// Re-send recent fulfilled orders to the bestsellers block. It ignores orders it has already
	// counted, so this only fills gaps: a notification lost to a crash right after a checkout,
	// or orders placed before the block existed.
	bestsellersSvc := server.NewBestsellers(pool, catalog.NewService(catalog.NewStore(pool)))
	replayed, err := orders.NewService(pool, nil, bestsellersSvc).ReplayFulfilled(ctx, time.Now().Add(-orders.ReplayWindow))
	if err != nil {
		return err
	}
	logger.Info("fulfilled orders replayed to listeners", "orders", replayed)

	srv := &http.Server{
		Addr: ":" + cfg.Port,
		Handler: server.NewRouter(server.Deps{
			Logger: logger, DB: pool,
			CookieSecure: cfg.CookieSecure, BcryptCost: cfg.BcryptCost,
			TrustedProxyHops: cfg.TrustedProxyHops, AuthRatePerMin: cfg.AuthRatePerMin,
		}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("listening", "addr", srv.Addr, "env", cfg.Env)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		logger.Info("shutting down")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
