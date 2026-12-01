package orders

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	errNotFound     = errors.New("order not found")
	errDuplicateKey = errors.New("idempotency key already used")
	errNotPending   = errors.New("order is no longer pending")
)

type Store struct{ db *pgxpool.Pool }

func NewStore(db *pgxpool.Pool) *Store { return &Store{db: db} }

// ExpireStale releases reservations of checkouts that never finished (older than ttl) and
// marks those orders expired. One statement: the CTE updates the orders and hands their ids to
// the outer UPDATE, which frees the keys. Both happen atomically.
func (s *Store) ExpireStale(ctx context.Context, ttl time.Duration) (int64, error) {
	tag, err := s.db.Exec(ctx, `
		WITH expired AS (
		    UPDATE orders
		    SET status = 'expired', failure_reason = 'reservation expired', updated_at = now()
		    WHERE status = 'pending' AND created_at < now() - make_interval(secs => $1)
		    RETURNING id
		)
		UPDATE keys k
		SET status = 'available', order_item_id = NULL
		FROM order_items oi
		WHERE k.order_item_id = oi.id
		  AND oi.order_id IN (SELECT id FROM expired)
		  AND k.status = 'reserved'`, ttl.Seconds())
	if err != nil {
		return 0, fmt.Errorf("expire stale reservations: %w", err)
	}
	return tag.RowsAffected(), nil
}

// existingOrder looks up an order by the user's idempotency key.
func existingOrder(ctx context.Context, q pgx.Tx, userID int64, key string) (id int64, hash []byte, err error) {
	err = q.QueryRow(ctx, `SELECT id, request_hash FROM orders WHERE user_id = $1 AND idempotency_key = $2`,
		userID, key).Scan(&id, &hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil, errNotFound
	}
	return id, hash, err
}

type offerInfo struct {
	ID          int64
	PriceCents  int64
	ProductSlug string
	ProductName string
	SellerName  string
}

// loadOffers reads the CURRENT price and names of the requested offers. The client never sends
// prices; whatever the cart showed, the order uses these.
func loadOffers(ctx context.Context, q pgx.Tx, ids []int64) (map[int64]offerInfo, error) {
	rows, err := q.Query(ctx, `
		SELECT o.id, o.price_cents, p.slug, p.name, s.name
		FROM offers o
		JOIN products p ON p.id = o.product_id
		JOIN sellers  s ON s.id = o.seller_id
		WHERE o.id = ANY($1)`, ids)
	if err != nil {
		return nil, err
	}
	out := map[int64]offerInfo{}
	for rows.Next() {
		var o offerInfo
		if err := rows.Scan(&o.ID, &o.PriceCents, &o.ProductSlug, &o.ProductName, &o.SellerName); err != nil {
			return nil, err
		}
		out[o.ID] = o
	}
	return out, rows.Err()
}

func insertOrder(ctx context.Context, q pgx.Tx, userID int64, key string, hash []byte, total int64) (int64, error) {
	var id int64
	err := q.QueryRow(ctx, `
		INSERT INTO orders (user_id, idempotency_key, request_hash, total_cents)
		VALUES ($1, $2, $3, $4) RETURNING id`, userID, key, hash, total).Scan(&id)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return 0, errDuplicateKey // a concurrent request with the same key committed first
	}
	return id, err
}

// lockFreeKeys picks up to n available keys of an offer and locks them for this transaction.
//
// FOR UPDATE SKIP LOCKED: rows another checkout has already locked are skipped instead of waited
// for. With plain FOR UPDATE, ten buyers of the same offer would queue on the same first key:
// each waits for the previous transaction (including its round trips) to finish, and the
// "LIMIT n" could still return rows that the earlier buyer has just reserved, so it would have
// to re-check. SKIP LOCKED lets each buyer grab different free keys immediately, and a buyer who
// finds too few unlocked keys gets a fast "not enough stock" instead of a long wait.
func lockFreeKeys(ctx context.Context, q pgx.Tx, offerID int64, n int) ([]int64, error) {
	rows, err := q.Query(ctx, `
		SELECT id FROM keys
		WHERE offer_id = $1 AND status = 'available'
		ORDER BY id
		LIMIT $2
		FOR UPDATE SKIP LOCKED`, offerID, n)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[int64])
}

func insertItem(ctx context.Context, q pgx.Tx, orderID int64, o offerInfo, qty int) (int64, error) {
	var id int64
	err := q.QueryRow(ctx, `
		INSERT INTO order_items (order_id, offer_id, quantity, unit_price_cents, product_slug, product_name, seller_name)
		VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`,
		orderID, o.ID, qty, o.PriceCents, o.ProductSlug, o.ProductName, o.SellerName).Scan(&id)
	return id, err
}

func reserveKeys(ctx context.Context, q pgx.Tx, itemID int64, keyIDs []int64) error {
	_, err := q.Exec(ctx, `UPDATE keys SET status = 'reserved', order_item_id = $1 WHERE id = ANY($2)`, itemID, keyIDs)
	return err
}

// markPaidAndFulfill: pending -> paid -> fulfilled, and the reserved keys become sold, in one
// transaction. The WHERE status = 'pending' guard (with the row lock it takes) means an order
// that the expiry sweep got to first is not fulfilled.
func markPaidAndFulfill(ctx context.Context, q pgx.Tx, orderID int64) error {
	tag, err := q.Exec(ctx, `
		UPDATE orders SET status = 'paid', paid_at = now(), updated_at = now()
		WHERE id = $1 AND status = 'pending'`, orderID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errNotPending
	}
	if _, err := q.Exec(ctx, `
		UPDATE keys SET status = 'sold'
		WHERE status = 'reserved'
		  AND order_item_id IN (SELECT id FROM order_items WHERE order_id = $1)`, orderID); err != nil {
		return err
	}
	_, err = q.Exec(ctx, `
		UPDATE orders SET status = 'fulfilled', fulfilled_at = now(), updated_at = now()
		WHERE id = $1`, orderID)
	return err
}

// markFailed: pending -> failed, and the reserved keys go back on sale.
func markFailed(ctx context.Context, q pgx.Tx, orderID int64, reason string) error {
	tag, err := q.Exec(ctx, `
		UPDATE orders SET status = 'failed', failure_reason = $2, updated_at = now()
		WHERE id = $1 AND status = 'pending'`, orderID, reason)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errNotPending
	}
	_, err = q.Exec(ctx, `
		UPDATE keys SET status = 'available', order_item_id = NULL
		WHERE status = 'reserved'
		  AND order_item_id IN (SELECT id FROM order_items WHERE order_id = $1)`, orderID)
	return err
}

// Order loads one order of one user. Another user's order is "not found" (see docs/architecture.md).
func (s *Store) Order(ctx context.Context, userID, orderID int64) (Order, error) {
	var o Order
	err := s.db.QueryRow(ctx, `
		SELECT id, status, total_cents, failure_reason, created_at, paid_at, fulfilled_at
		FROM orders WHERE id = $1 AND user_id = $2`, orderID, userID).
		Scan(&o.ID, &o.Status, &o.TotalCents, &o.FailureReason, &o.CreatedAt, &o.PaidAt, &o.FulfilledAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Order{}, errNotFound
	}
	if err != nil {
		return Order{}, fmt.Errorf("load order %d: %w", orderID, err)
	}

	// Keys are aggregated per item and only returned once the order is fulfilled.
	rows, err := s.db.Query(ctx, `
		SELECT oi.offer_id, oi.product_slug, oi.product_name, oi.seller_name, oi.quantity, oi.unit_price_cents,
		       coalesce(array_agg(k.code ORDER BY k.id) FILTER (WHERE k.id IS NOT NULL AND $2), '{}')
		FROM order_items oi
		LEFT JOIN keys k ON k.order_item_id = oi.id AND k.status = 'sold'
		WHERE oi.order_id = $1
		GROUP BY oi.id
		ORDER BY oi.id`, orderID, o.Status == StatusFulfilled)
	if err != nil {
		return Order{}, fmt.Errorf("load order items %d: %w", orderID, err)
	}
	o.Items = []OrderItem{}
	for rows.Next() {
		var it OrderItem
		if err := rows.Scan(&it.OfferID, &it.ProductSlug, &it.ProductName, &it.SellerName, &it.Quantity,
			&it.UnitPriceCents, &it.Keys); err != nil {
			return Order{}, err
		}
		o.Items = append(o.Items, it)
	}
	return o, rows.Err()
}

// Orders lists one user's orders, newest first.
func (s *Store) Orders(ctx context.Context, userID int64) ([]OrderSummary, error) {
	rows, err := s.db.Query(ctx, `
		SELECT o.id, o.status, o.total_cents, coalesce(sum(oi.quantity), 0)::int, o.created_at
		FROM orders o
		LEFT JOIN order_items oi ON oi.order_id = o.id
		WHERE o.user_id = $1
		GROUP BY o.id
		ORDER BY o.created_at DESC, o.id DESC`, userID)
	if err != nil {
		return nil, fmt.Errorf("list orders: %w", err)
	}
	out := []OrderSummary{}
	for rows.Next() {
		var s OrderSummary
		if err := rows.Scan(&s.ID, &s.Status, &s.TotalCents, &s.ItemCount, &s.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}
