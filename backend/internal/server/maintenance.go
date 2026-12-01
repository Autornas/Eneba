package server

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Autornas/Eneba/backend/internal/catalog"
	"github.com/Autornas/Eneba/backend/internal/home/deals"
	"github.com/Autornas/Eneba/backend/internal/maintenance"
	"github.com/Autornas/Eneba/backend/internal/orders"
)

// LoopReplayWindow is how far back the periodic replay looks. A notification lost to a
// database hiccup is repaired within one interval, so a day is plenty. The startup replay
// still covers orders.ReplayWindow (30 days), for a crash or a long outage.
const LoopReplayWindow = 24 * time.Hour

// MaintenanceTasks is the periodic housekeeping, in order. main runs it in a maintenance.Loop;
// tests run it with RunOnce. All three tasks are idempotent.
func MaintenanceTasks(db *pgxpool.Pool, seedDemo bool) []maintenance.Task {
	ordersStore := orders.NewStore(db)
	replayer := orders.NewService(db, nil, NewBestsellers(db, catalog.NewService(catalog.NewStore(db))))

	tasks := []maintenance.Task{
		{
			// Keys of checkouts that died mid-way (already done before every checkout; this also
			// frees them when nobody is buying).
			Name: "release stale reservations",
			Run: func(ctx context.Context) (int64, error) {
				return ordersStore.ExpireStale(ctx, orders.ReservationTTL)
			},
		},
		{
			// Re-send recent fulfilled orders to the bestsellers block; it skips orders it has
			// counted, so this only fills gaps. The count is orders that were actually missing.
			Name: "replay fulfilled orders",
			Run: func(ctx context.Context) (int64, error) {
				n, err := replayer.ReplayFulfilled(ctx, time.Now().Add(-LoopReplayWindow))
				return int64(n), err
			},
		},
	}
	if seedDemo {
		// Demo data only: with SEED_DEMO_DATA=false nothing renews deals behind an editor's back.
		tasks = append(tasks, maintenance.Task{
			Name: "renew ended demo deals",
			Run:  func(ctx context.Context) (int64, error) { return deals.RenewEndedDemoDeals(ctx, db) },
		})
	}
	return tasks
}
