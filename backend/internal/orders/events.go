package orders

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

// SoldLine is one product of a fulfilled order, as other modules see it: no prices, no keys,
// no buyer. Just what sold and how many.
type SoldLine struct {
	ProductSlug string
	Quantity    int
}

// FulfilledOrder is the "an order was fulfilled" event.
type FulfilledOrder struct {
	ID          int64
	FulfilledAt time.Time
	Lines       []SoldLine
}

// FulfilmentListener is told about every fulfilled order. Other modules (the bestsellers
// block) implement it instead of querying the orders tables.
//
// Delivery is at least once: the same order can arrive more than once (the periodic and the
// startup replay, see ReplayFulfilled), so implementations must be idempotent per order ID.
// applied reports whether this delivery changed anything (false for an order already seen).
type FulfilmentListener interface {
	OrderFulfilled(ctx context.Context, o FulfilledOrder) (applied bool, err error)
}

// ReplayWindow is how far back ReplayFulfilled looks on startup.
const ReplayWindow = 30 * 24 * time.Hour

// notify tells the listeners about a fulfilled order. It runs AFTER the order's transaction
// has committed, and a listener error is only logged: the buyer has paid and has the keys;
// a bestseller counter being late must never turn that into a failed checkout. A notification
// lost here (database hiccup, crash) is recovered by ReplayFulfilled, which the maintenance
// loop runs every few minutes and main runs at startup.
func (s *Service) notify(ctx context.Context, o Order) {
	if len(s.listeners) == 0 || o.Status != StatusFulfilled || o.FulfilledAt == nil {
		return
	}
	ev := FulfilledOrder{ID: o.ID, FulfilledAt: *o.FulfilledAt, Lines: make([]SoldLine, len(o.Items))}
	for i, it := range o.Items {
		ev.Lines[i] = SoldLine{ProductSlug: it.ProductSlug, Quantity: it.Quantity}
	}
	for _, l := range s.listeners {
		if _, err := l.OrderFulfilled(ctx, ev); err != nil {
			slog.Error("fulfilment listener failed", "order_id", o.ID, "err", err)
		}
	}
}

// ReplayFulfilled sends every order fulfilled since `since` to the listeners again. It repairs
// notifications lost between commit and notify, and backfills a listener that was added after
// orders already existed. Listeners ignore orders they have already seen.
// It returns how many deliveries actually changed something (0 when nothing was missing).
func (s *Service) ReplayFulfilled(ctx context.Context, since time.Time) (int, error) {
	if len(s.listeners) == 0 {
		return 0, nil
	}
	events, err := s.store.FulfilledSince(ctx, since)
	if err != nil {
		return 0, err
	}
	applied := 0
	for _, ev := range events {
		for _, l := range s.listeners {
			ok, err := l.OrderFulfilled(ctx, ev)
			if err != nil {
				return applied, fmt.Errorf("replay order %d: %w", ev.ID, err)
			}
			if ok {
				applied++
			}
		}
	}
	return applied, nil
}

// FulfilledSince loads the fulfilled orders (oldest first) with their sold lines.
func (s *Store) FulfilledSince(ctx context.Context, since time.Time) ([]FulfilledOrder, error) {
	rows, err := s.db.Query(ctx, `
		SELECT o.id, o.fulfilled_at, oi.product_slug, oi.quantity
		FROM orders o
		JOIN order_items oi ON oi.order_id = o.id
		WHERE o.status = 'fulfilled' AND o.fulfilled_at >= $1
		ORDER BY o.fulfilled_at, o.id, oi.id`, since)
	if err != nil {
		return nil, fmt.Errorf("load fulfilled orders: %w", err)
	}
	defer rows.Close()
	var out []FulfilledOrder
	for rows.Next() {
		var id int64
		var at time.Time
		var line SoldLine
		if err := rows.Scan(&id, &at, &line.ProductSlug, &line.Quantity); err != nil {
			return nil, fmt.Errorf("load fulfilled orders: %w", err)
		}
		if n := len(out); n == 0 || out[n-1].ID != id {
			out = append(out, FulfilledOrder{ID: id, FulfilledAt: at})
		}
		out[len(out)-1].Lines = append(out[len(out)-1].Lines, line)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("load fulfilled orders: %w", err)
	}
	return out, nil
}
