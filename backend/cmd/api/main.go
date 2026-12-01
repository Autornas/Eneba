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
	"github.com/Autornas/Eneba/backend/internal/maintenance"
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

	// Re-send the last 30 days of fulfilled orders to the bestsellers block. It ignores orders it
	// has already counted, so this only fills gaps: a notification lost to a crash, or orders
	// placed before the block existed. Not fatal: the maintenance loop retries every interval.
	bestsellersSvc := server.NewBestsellers(pool, catalog.NewService(catalog.NewStore(pool)))
	if missing, err := orders.NewService(pool, nil, bestsellersSvc).ReplayFulfilled(ctx, time.Now().Add(-orders.ReplayWindow)); err != nil {
		logger.Error("replay fulfilled orders", "err", err)
	} else {
		logger.Info("fulfilled orders replayed to listeners", "newly_recorded", missing)
	}

	// Housekeeping every MAINTENANCE_INTERVAL_MIN (default 15): the same jobs as above plus
	// renewing ended demo deals. Needed because with the keep-warm ping the server rarely
	// restarts. Errors are logged; the loop never stops the server (internal/maintenance).
	loop := &maintenance.Loop{
		Interval: cfg.MaintenanceInterval,
		Tasks:    server.MaintenanceTasks(pool, cfg.SeedDemo),
		Logger:   logger,
	}
	loopDone := make(chan struct{})
	go func() {
		defer close(loopDone)
		loop.Run(ctx)
	}()
	logger.Info("maintenance loop started", "interval", cfg.MaintenanceInterval.String(), "tasks", len(loop.Tasks))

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

	var serveErr error
	select {
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			serveErr = err
		}
	case <-ctx.Done():
		logger.Info("shutting down")
	}

	// Stop the loop (cancels a task in progress) and the HTTP server, and wait for the loop to
	// return before the deferred pool.Close runs, so no task uses a closed pool.
	stop()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	shutdownErr := srv.Shutdown(shutdownCtx)
	<-loopDone
	return errors.Join(serveErr, shutdownErr)
}
