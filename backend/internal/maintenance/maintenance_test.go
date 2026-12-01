package maintenance

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync/atomic"
	"testing"
	"time"
)

var quiet = slog.New(slog.NewTextHandler(io.Discard, nil))

func TestRunOnceKeepsGoingAfterAFailure(t *testing.T) {
	var ran []string
	task := func(name string, err error, panics bool) Task {
		return Task{Name: name, Run: func(context.Context) (int64, error) {
			ran = append(ran, name)
			if panics {
				panic("boom")
			}
			return 1, err
		}}
	}
	l := &Loop{Logger: quiet, Tasks: []Task{
		task("a", nil, false),
		task("b", errors.New("db down"), false),
		task("c", nil, true),
		task("d", nil, false),
	}}
	if failed := l.RunOnce(context.Background()); failed != 2 {
		t.Fatalf("failed = %d, want 2 (an error and a panic)", failed)
	}
	if len(ran) != 4 || ran[3] != "d" {
		t.Fatalf("ran %v, want all four in order", ran)
	}
}

func TestRunOnceGivesEachTaskADeadline(t *testing.T) {
	l := &Loop{Logger: quiet, Tasks: []Task{{Name: "deadline", Run: func(ctx context.Context) (int64, error) {
		if _, ok := ctx.Deadline(); !ok {
			return 0, errors.New("no deadline")
		}
		return 0, nil
	}}}}
	if l.RunOnce(context.Background()) != 0 {
		t.Fatal("task ran without a deadline")
	}
}

func TestRunTicksUntilCancelled(t *testing.T) {
	var runs atomic.Int64
	ctx, cancel := context.WithCancel(context.Background())
	l := &Loop{Interval: 5 * time.Millisecond, Logger: quiet, Tasks: []Task{{Name: "count", Run: func(context.Context) (int64, error) {
		if runs.Add(1) == 3 {
			cancel()
		}
		return 0, nil
	}}}}

	done := make(chan struct{})
	go func() { l.Run(ctx); close(done) }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not stop after cancel")
	}
	if n := runs.Load(); n != 3 {
		t.Fatalf("runs = %d, want 3", n)
	}
}

func TestRunDoesNotStartTasksAfterCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	called := false
	l := &Loop{Logger: quiet, Tasks: []Task{{Name: "x", Run: func(context.Context) (int64, error) {
		called = true
		return 0, nil
	}}}}
	l.RunOnce(ctx)
	if called {
		t.Fatal("a task started after shutdown began")
	}
}
