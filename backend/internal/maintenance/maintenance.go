// Package maintenance runs small periodic housekeeping jobs inside the API process.
//
// Why inside the process: the free tier has one web service and no paid cron/worker. The jobs
// are cheap (a few small statements once an hour) and all idempotent, so a missed or
// repeated run never does harm. Running them in the server also means they run wherever the
// server runs, locally included.
//
// Before this loop the same jobs only ran at startup. With the keep-warm ping the server can
// run for weeks, so demo deals ran out after a few days and a lost bestseller notification
// waited for the next deploy.
package maintenance

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

// DefaultInterval is how often the loop runs when nothing else is configured. Hourly: every
// run wakes the database (Neon's free plan counts compute-hours), and every task tolerates an
// hour's delay (demo deals last 6+ hours; stale keys are also released before each checkout).
const DefaultInterval = 60 * time.Minute

// taskTimeout bounds one task, so a stuck query can't stall the loop forever.
const taskTimeout = time.Minute

// Task is one housekeeping job. Run returns how many rows it changed (logged when > 0).
// Tasks must be idempotent: the loop may run them again at any time.
type Task struct {
	Name string
	Run  func(ctx context.Context) (int64, error)
}

// Loop runs its tasks every Interval until the context is cancelled.
type Loop struct {
	Interval time.Duration
	Tasks    []Task
	Logger   *slog.Logger
}

// RunOnce runs every task once, in order. A failing (or panicking) task is logged and the
// others still run: one broken job must not stop the rest, nor crash the server. It returns
// the number of tasks that failed, which tests use.
func (l *Loop) RunOnce(ctx context.Context) (failed int) {
	for _, t := range l.Tasks {
		if ctx.Err() != nil {
			return failed // shutting down: don't start new work
		}
		n, err := l.runTask(ctx, t)
		switch {
		case err != nil:
			failed++
			l.Logger.Error("maintenance task failed", "task", t.Name, "err", err)
		case n > 0:
			l.Logger.Info("maintenance", "task", t.Name, "changed", n)
		}
	}
	return failed
}

func (l *Loop) runTask(ctx context.Context, t Task) (n int64, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	ctx, cancel := context.WithTimeout(ctx, taskTimeout)
	defer cancel()
	return t.Run(ctx)
}

// Run calls RunOnce every Interval and returns when ctx is cancelled. It does not run
// immediately: main has already done the same work at startup.
//
// A run in progress when ctx is cancelled sees the cancelled context (its queries stop) and
// Run returns after it, so main can wait for Run before closing the database pool.
func (l *Loop) Run(ctx context.Context) {
	interval := l.Interval
	if interval <= 0 {
		interval = DefaultInterval
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			l.RunOnce(ctx)
		}
	}
}
