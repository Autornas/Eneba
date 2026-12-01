package orders

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Autornas/Eneba/backend/internal/httpx"
)

type Service struct {
	db        *pgxpool.Pool
	store     *Store
	payments  PaymentProvider
	listeners []FulfilmentListener
}

// NewService builds the orders service. listeners are told about every fulfilled order
// (events.go); the bestsellers block is one.
func NewService(db *pgxpool.Pool, payments PaymentProvider, listeners ...FulfilmentListener) *Service {
	return &Service{db: db, store: NewStore(db), payments: payments, listeners: listeners}
}

// CheckoutResult is the order plus whether it was replayed from an earlier request.
type CheckoutResult struct {
	Order    Order
	Replayed bool
}

var uuidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// Checkout runs one purchase. The steps (docs/architecture.md "Checkout" explains them in detail):
//
//  0. validate, release stale reservations
//  1. same Idempotency-Key seen before? -> return that order (or 422 if the cart differs)
//  2. TRANSACTION 1: current prices, create the pending order, reserve keys with
//     FOR UPDATE SKIP LOCKED, link them to order items. Short on stock -> roll back, 409.
//  3. charge the payment provider, OUTSIDE any transaction
//  4. TRANSACTION 2: approved -> paid, keys sold, fulfilled; declined -> keys released, failed
//  5. fulfilled -> tell the FulfilmentListeners (bestsellers), after the commit
func (s *Service) Checkout(ctx context.Context, userID int64, idemKey string, req CheckoutRequest) (CheckoutResult, error) {
	items, err := validate(idemKey, req)
	if err != nil {
		return CheckoutResult{}, err
	}
	hash := requestHash(items, req.Payment)

	if n, err := s.store.ExpireStale(ctx, ReservationTTL); err != nil {
		return CheckoutResult{}, err
	} else if n > 0 {
		slog.Info("released stale reservations", "keys", n)
	}

	var orderID int64
	var total int64
	replayed := false
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		// 1. Idempotency.
		if id, prevHash, err := existingOrder(ctx, tx, userID, idemKey); err == nil {
			if string(prevHash) != string(hash[:]) {
				return httpx.Unprocessable("this Idempotency-Key was already used for a different cart")
			}
			orderID, replayed = id, true
			return nil
		} else if !errors.Is(err, errNotFound) {
			return err
		}

		// 2a. Current prices from the database; the client never sends prices.
		ids := make([]int64, len(items))
		for i, it := range items {
			ids[i] = it.OfferID
		}
		offers, err := loadOffers(ctx, tx, ids)
		if err != nil {
			return err
		}
		for _, it := range items {
			o, ok := offers[it.OfferID]
			if !ok {
				return httpx.BadRequest("offer %d does not exist", it.OfferID)
			}
			total += o.PriceCents * int64(it.Quantity)
		}

		// 2b. The order row first: a concurrent request with the same key blocks here on the
		// unique index until this transaction ends, then gets errDuplicateKey.
		if orderID, err = insertOrder(ctx, tx, userID, idemKey, hash[:], total); err != nil {
			return err
		}

		// 2c. Reserve keys per offer (items are sorted by offer id: a stable locking order).
		var short []Shortage
		reserved := map[int64][]int64{}
		for _, it := range items {
			keyIDs, err := lockFreeKeys(ctx, tx, it.OfferID, it.Quantity)
			if err != nil {
				return err
			}
			if len(keyIDs) < it.Quantity {
				short = append(short, Shortage{OfferID: it.OfferID, Requested: it.Quantity, Available: len(keyIDs)})
			}
			reserved[it.OfferID] = keyIDs
		}
		if len(short) > 0 {
			return &ShortageError{Shortages: short} // returning an error rolls back the order too
		}

		// 2d. Items (with copied names/prices) and the key -> item link.
		for _, it := range items {
			itemID, err := insertItem(ctx, tx, orderID, offers[it.OfferID], it.Quantity)
			if err != nil {
				return err
			}
			if err := reserveKeys(ctx, tx, itemID, reserved[it.OfferID]); err != nil {
				return err
			}
		}
		return nil
	})
	if errors.Is(err, errDuplicateKey) {
		// Lost the race against a parallel request with the same key: return its order.
		return s.replay(ctx, userID, idemKey, hash[:])
	}
	if err != nil {
		return CheckoutResult{}, err
	}
	if replayed {
		o, err := s.store.Order(ctx, userID, orderID)
		return CheckoutResult{Order: o, Replayed: true}, err
	}

	// From here on the order exists with keys reserved. If the buyer closes the tab, the request
	// context is cancelled; finishing anyway (with our own deadline) avoids a paid order whose
	// keys sit reserved until the sweep, or a charge without a recorded result.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()

	// 3. Payment, outside the transaction: no locks are held while we wait on the network.
	res, payErr := s.payments.Charge(ctx, Payment{OrderID: orderID, AmountCents: total, Method: req.Payment})
	if payErr != nil {
		// Unknown outcome (timeout, provider down): keep the reservation; the order stays
		// pending and the sweep releases it after ReservationTTL if nothing else happens.
		slog.Error("payment call failed", "order_id", orderID, "err", payErr)
		return CheckoutResult{}, fmt.Errorf("payment provider: %w", payErr)
	}

	// 4. Finish.
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if res.Approved {
			return markPaidAndFulfill(ctx, tx, orderID)
		}
		return markFailed(ctx, tx, orderID, res.Reason)
	})
	if errors.Is(err, errNotPending) {
		// Only possible if the order expired while the payment call ran (> ReservationTTL).
		// A real shop would refund here; we report it instead of handing out keys.
		slog.Error("order expired during payment", "order_id", orderID, "approved", res.Approved)
		return CheckoutResult{}, httpx.Conflict("your reservation expired during payment; no keys were delivered")
	}
	if err != nil {
		return CheckoutResult{}, err
	}
	o, err := s.store.Order(ctx, userID, orderID)
	if err != nil {
		return CheckoutResult{}, err
	}
	s.notify(ctx, o) // after commit; only fulfilled orders are sent
	return CheckoutResult{Order: o}, nil
}

func (s *Service) replay(ctx context.Context, userID int64, idemKey string, hash []byte) (CheckoutResult, error) {
	var id int64
	var prevHash []byte
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		var err error
		id, prevHash, err = existingOrder(ctx, tx, userID, idemKey)
		return err
	})
	if err != nil {
		return CheckoutResult{}, err
	}
	if string(prevHash) != string(hash) {
		return CheckoutResult{}, httpx.Unprocessable("this Idempotency-Key was already used for a different cart")
	}
	o, err := s.store.Order(ctx, userID, id)
	return CheckoutResult{Order: o, Replayed: true}, err
}

// validate checks the request and returns the items sorted by offer id.
func validate(idemKey string, req CheckoutRequest) ([]CheckoutItem, error) {
	if !uuidRe.MatchString(idemKey) {
		return nil, httpx.BadRequest("an Idempotency-Key header with a UUID is required")
	}
	if req.Payment != "success" && req.Payment != "decline" {
		return nil, httpx.BadRequest(`payment must be "success" or "decline" (test payments)`)
	}
	if len(req.Items) == 0 || len(req.Items) > MaxLines {
		return nil, httpx.BadRequest("the cart must have 1-%d lines", MaxLines)
	}
	items := slices.Clone(req.Items)
	slices.SortFunc(items, func(a, b CheckoutItem) int { return int(a.OfferID - b.OfferID) })
	for i, it := range items {
		if it.OfferID <= 0 {
			return nil, httpx.BadRequest("invalid offer_id %d", it.OfferID)
		}
		if it.Quantity < 1 || it.Quantity > MaxQuantityPerOffer {
			return nil, httpx.BadRequest("quantity for offer %d must be 1-%d", it.OfferID, MaxQuantityPerOffer)
		}
		if i > 0 && items[i-1].OfferID == it.OfferID {
			return nil, httpx.BadRequest("offer %d appears twice", it.OfferID)
		}
	}
	return items, nil
}

// requestHash fingerprints the normalised request, to tell "same retry" from "different cart".
func requestHash(items []CheckoutItem, payment string) [32]byte {
	var b strings.Builder
	for _, it := range items {
		fmt.Fprintf(&b, "%d:%d;", it.OfferID, it.Quantity)
	}
	b.WriteString(payment)
	return sha256.Sum256([]byte(b.String()))
}

// Orders and Order: read-only, always scoped to the signed-in user.
func (s *Service) Orders(ctx context.Context, userID int64) ([]OrderSummary, error) {
	return s.store.Orders(ctx, userID)
}

func (s *Service) Order(ctx context.Context, userID, orderID int64) (Order, error) {
	o, err := s.store.Order(ctx, userID, orderID)
	if errors.Is(err, errNotFound) {
		return Order{}, httpx.NotFound("order %d not found", orderID)
	}
	return o, err
}

// ExpireStale is exposed for startup.
func (s *Service) ExpireStale(ctx context.Context) (int64, error) {
	return s.store.ExpireStale(ctx, ReservationTTL)
}
