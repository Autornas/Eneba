package orders_test

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"github.com/Autornas/Eneba/backend/internal/auth"
	"github.com/Autornas/Eneba/backend/internal/database/dbtest"
	"github.com/Autornas/Eneba/backend/internal/httpx"
	"github.com/Autornas/Eneba/backend/internal/orders"
	"github.com/Autornas/Eneba/backend/internal/seed"
)

// ---- fixtures -------------------------------------------------------------------------------

type env struct {
	t       *testing.T
	pool    *pgxpool.Pool
	authSvc *auth.Service
	sellerN *atomic.Int64
}

func newEnv(t *testing.T) *env {
	t.Helper()
	pool := dbtest.New(t)
	if err := seed.Run(context.Background(), pool); err != nil {
		t.Fatalf("seed: %v", err)
	}
	return &env{t: t, pool: pool, sellerN: new(atomic.Int64), authSvc: auth.NewService(auth.NewStore(pool), auth.NewHasher(bcrypt.MinCost))}
}

// newOffer creates a fresh seller with one offer (on an existing seeded product) holding nKeys
// available keys, so every test controls its own stock exactly.
func (e *env) newOffer(priceCents int64, nKeys int) int64 {
	e.t.Helper()
	ctx := context.Background()
	n := e.sellerN.Add(1)
	var offerID int64
	err := e.pool.QueryRow(ctx, `
		WITH s AS (INSERT INTO sellers (name) VALUES ($1) RETURNING id)
		INSERT INTO offers (product_id, seller_id, price_cents)
		SELECT (SELECT min(id) FROM products), s.id, $2 FROM s
		RETURNING id`, fmt.Sprintf("Test Seller %s %d", e.t.Name(), n), priceCents).Scan(&offerID)
	if err != nil {
		e.t.Fatalf("create offer: %v", err)
	}
	if _, err := e.pool.Exec(ctx, `
		INSERT INTO keys (offer_id, code)
		SELECT $1::bigint, 'TEST-' || $1::bigint || '-' || g FROM generate_series(1, $2::int) g`, offerID, nKeys); err != nil {
		e.t.Fatalf("create keys: %v", err)
	}
	return offerID
}

// user registers a user and returns its id and session cookie.
func (e *env) user(email string) (int64, *http.Cookie) {
	e.t.Helper()
	u, token, err := e.authSvc.Register(context.Background(), email, "correct horse battery")
	if err != nil {
		e.t.Fatalf("register %s: %v", email, err)
	}
	return u.ID, &http.Cookie{Name: auth.CookieName, Value: token}
}

func (e *env) keyStatuses(offerID int64) map[string]int {
	e.t.Helper()
	rows, err := e.pool.Query(context.Background(),
		`SELECT status, count(*) FROM keys WHERE offer_id = $1 GROUP BY status`, offerID)
	if err != nil {
		e.t.Fatal(err)
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var s string
		var n int
		if err := rows.Scan(&s, &n); err != nil {
			e.t.Fatal(err)
		}
		out[s] = n
	}
	return out
}

func uuid() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

func req(payment string, items ...orders.CheckoutItem) orders.CheckoutRequest {
	return orders.CheckoutRequest{Items: items, Payment: payment}
}

func item(offerID int64, qty int) orders.CheckoutItem {
	return orders.CheckoutItem{OfferID: offerID, Quantity: qty}
}

// providerFunc adapts a function to orders.PaymentProvider.
type providerFunc func(ctx context.Context, p orders.Payment) (orders.PaymentResult, error)

func (f providerFunc) Charge(ctx context.Context, p orders.Payment) (orders.PaymentResult, error) {
	return f(ctx, p)
}

// newAPI builds the /api router like production: RequireJSON + LoadUser + the orders routes.
func (e *env) newAPI(svc *orders.Service) http.Handler {
	r := chi.NewRouter()
	r.Route("/api", func(r chi.Router) {
		r.Use(httpx.RequireJSON)
		r.Use(auth.LoadUser(e.authSvc))
		orders.NewHandler(svc).Register(r)
	})
	return r
}

type resp struct {
	status   int
	body     string
	replayed bool
}

func call(t *testing.T, api http.Handler, method, path, body, idemKey string, cookie *http.Cookie) resp {
	t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	if idemKey != "" {
		r.Header.Set("Idempotency-Key", idemKey)
	}
	if cookie != nil {
		r.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	api.ServeHTTP(rec, r)
	return resp{status: rec.Code, body: rec.Body.String(), replayed: rec.Header().Get("Idempotent-Replayed") == "true"}
}

func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

// ---- tests ----------------------------------------------------------------------------------

func TestCheckout(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	fast := orders.SimulatedProvider{}
	svc := orders.NewService(e.pool, fast)

	t.Run("happy path: fulfilled, keys sold and returned to the buyer", func(t *testing.T) {
		e := e.sub(t)
		offer := e.newOffer(1999, 3)
		uid, _ := e.user("happy@example.com")
		res, err := svc.Checkout(ctx, uid, uuid(), req("success", item(offer, 2)))
		if err != nil {
			t.Fatal(err)
		}
		o := res.Order
		if o.Status != orders.StatusFulfilled || o.TotalCents != 3998 || o.PaidAt == nil || o.FulfilledAt == nil {
			t.Fatalf("order = %+v", o)
		}
		if len(o.Items) != 1 || len(o.Items[0].Keys) != 2 || o.Items[0].UnitPriceCents != 1999 {
			t.Fatalf("items = %+v", o.Items)
		}
		if got := e.keyStatuses(offer); got["sold"] != 2 || got["available"] != 1 {
			t.Fatalf("key statuses = %v", got)
		}
	})

	t.Run("concurrency: 1 key, 10 buyers at once -> exactly 1 order, 9 x 409, key sold once", func(t *testing.T) {
		e := e.sub(t)
		offer := e.newOffer(500, 1)
		users := make([]int64, 10)
		for i := range users {
			users[i], _ = e.user(fmt.Sprintf("race%d@example.com", i))
		}

		var wg sync.WaitGroup
		start := make(chan struct{})
		results := make([]error, len(users))
		for i, uid := range users {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start // release all goroutines at the same moment
				_, results[i] = svc.Checkout(ctx, uid, uuid(), req("success", item(offer, 1)))
			}()
		}
		close(start)
		wg.Wait()

		ok, short := 0, 0
		for _, err := range results {
			var se *orders.ShortageError
			switch {
			case err == nil:
				ok++
			case errors.As(err, &se):
				short++
				if se.Shortages[0].OfferID != offer || se.Shortages[0].Available != 0 {
					t.Errorf("shortage = %+v", se.Shortages)
				}
			default:
				t.Errorf("unexpected error: %v", err)
			}
		}
		if ok != 1 || short != 9 {
			t.Fatalf("succeeded=%d short=%d, want 1 and 9", ok, short)
		}
		if got := e.keyStatuses(offer); got["sold"] != 1 || len(got) != 1 {
			t.Fatalf("key statuses = %v", got)
		}
		var orderRows, itemRows int
		_ = e.pool.QueryRow(ctx, `SELECT count(*) FROM order_items WHERE offer_id = $1`, offer).Scan(&itemRows)
		_ = e.pool.QueryRow(ctx, `SELECT count(DISTINCT order_id) FROM order_items WHERE offer_id = $1`, offer).Scan(&orderRows)
		if orderRows != 1 || itemRows != 1 {
			t.Fatalf("orders with this offer = %d, items = %d (failed checkouts must roll back)", orderRows, itemRows)
		}
	})

	t.Run("short stock -> 409 says what is left, nothing reserved", func(t *testing.T) {
		e := e.sub(t)
		a, b := e.newOffer(100, 5), e.newOffer(200, 1)
		uid, _ := e.user("short@example.com")
		_, err := svc.Checkout(ctx, uid, uuid(), req("success", item(a, 2), item(b, 3)))
		var se *orders.ShortageError
		if !errors.As(err, &se) || len(se.Shortages) != 1 ||
			se.Shortages[0] != (orders.Shortage{OfferID: b, Requested: 3, Available: 1}) {
			t.Fatalf("err = %v (%+v)", err, se)
		}
		if got := e.keyStatuses(a); got["available"] != 5 {
			t.Fatalf("offer a keys = %v (the rollback must release them)", got)
		}
	})

	t.Run("declined payment -> order failed, keys available again", func(t *testing.T) {
		e := e.sub(t)
		offer := e.newOffer(700, 2)
		uid, _ := e.user("decline@example.com")
		res, err := svc.Checkout(ctx, uid, uuid(), req("decline", item(offer, 2)))
		if err != nil {
			t.Fatal(err)
		}
		if res.Order.Status != orders.StatusFailed || res.Order.FailureReason == nil || len(res.Order.Items[0].Keys) != 0 {
			t.Fatalf("order = %+v", res.Order)
		}
		if got := e.keyStatuses(offer); got["available"] != 2 || len(got) != 1 {
			t.Fatalf("key statuses = %v", got)
		}
		var linked int
		_ = e.pool.QueryRow(ctx, `SELECT count(*) FROM keys WHERE offer_id = $1 AND order_item_id IS NOT NULL`, offer).Scan(&linked)
		if linked != 0 {
			t.Fatalf("%d released keys still linked to the failed order", linked)
		}
	})

	t.Run("expired reservation is released and the order marked expired", func(t *testing.T) {
		e := e.sub(t)
		offer := e.newOffer(300, 1)
		uid, _ := e.user("expire@example.com")
		// The payment call fails (provider down): the order stays pending with its key reserved,
		// like a server that died between reserving and paying.
		down := orders.NewService(e.pool, providerFunc(func(context.Context, orders.Payment) (orders.PaymentResult, error) {
			return orders.PaymentResult{}, errors.New("provider unreachable")
		}))
		if _, err := down.Checkout(ctx, uid, uuid(), req("success", item(offer, 1))); err == nil {
			t.Fatal("expected the payment error")
		}
		if got := e.keyStatuses(offer); got["reserved"] != 1 {
			t.Fatalf("key statuses = %v, want reserved", got)
		}

		// Not old enough yet: the sweep leaves it alone.
		if _, err := svc.ExpireStale(ctx); err != nil {
			t.Fatal(err)
		}
		if got := e.keyStatuses(offer); got["reserved"] != 1 {
			t.Fatalf("fresh reservation was released: %v", got)
		}

		// 16 minutes later another buyer checks out; the sweep runs first and frees the key.
		if _, err := e.pool.Exec(ctx, `
			UPDATE orders SET created_at = now() - interval '16 minutes'
			WHERE id = (SELECT order_id FROM order_items WHERE offer_id = $1)`, offer); err != nil {
			t.Fatal(err)
		}
		uid2, _ := e.user("expire2@example.com")
		res, err := svc.Checkout(ctx, uid2, uuid(), req("success", item(offer, 1)))
		if err != nil || res.Order.Status != orders.StatusFulfilled {
			t.Fatalf("second buyer: %v %+v", err, res.Order)
		}
		var status, reason string
		_ = e.pool.QueryRow(ctx, `SELECT status, failure_reason FROM orders WHERE user_id = $1`, uid).Scan(&status, &reason)
		if status != orders.StatusExpired || reason == "" {
			t.Fatalf("first order = %s (%q), want expired", status, reason)
		}
	})

	t.Run("reservation that expires during payment is not fulfilled", func(t *testing.T) {
		e := e.sub(t)
		offer := e.newOffer(300, 1)
		uid, _ := e.user("slowpay@example.com")
		slow := orders.NewService(e.pool, providerFunc(func(ctx context.Context, p orders.Payment) (orders.PaymentResult, error) {
			// Simulate a payment call that outlives the reservation: the sweep runs meanwhile.
			_, _ = e.pool.Exec(ctx, `UPDATE orders SET created_at = now() - interval '1 hour' WHERE id = $1`, p.OrderID)
			if _, err := svc.ExpireStale(ctx); err != nil {
				return orders.PaymentResult{}, err
			}
			return orders.PaymentResult{Approved: true}, nil
		}))
		_, err := slow.Checkout(ctx, uid, uuid(), req("success", item(offer, 1)))
		if !errors.Is(err, httpx.ErrConflict) {
			t.Fatalf("err = %v, want conflict", err)
		}
		if got := e.keyStatuses(offer); got["available"] != 1 {
			t.Fatalf("key statuses = %v, want the key back on sale", got)
		}
	})

	t.Run("prices come from the database at checkout time", func(t *testing.T) {
		e := e.sub(t)
		offer := e.newOffer(1000, 2)
		uid, _ := e.user("price@example.com")
		if _, err := e.pool.Exec(ctx, `UPDATE offers SET price_cents = 1234 WHERE id = $1`, offer); err != nil {
			t.Fatal(err)
		}
		res, err := svc.Checkout(ctx, uid, uuid(), req("success", item(offer, 2)))
		if err != nil {
			t.Fatal(err)
		}
		if res.Order.TotalCents != 2468 || res.Order.Items[0].UnitPriceCents != 1234 {
			t.Fatalf("order = %+v", res.Order)
		}
		// The order keeps the price it was bought at even if the offer changes later.
		_, _ = e.pool.Exec(ctx, `UPDATE offers SET price_cents = 1 WHERE id = $1`, offer)
		again, err := svc.Order(ctx, uid, res.Order.ID)
		if err != nil || again.TotalCents != 2468 || again.Items[0].UnitPriceCents != 1234 {
			t.Fatalf("reloaded order = %+v (%v)", again, err)
		}
	})
}

func TestCheckoutAPI(t *testing.T) {
	e := newEnv(t)
	api := e.newAPI(orders.NewService(e.pool, orders.SimulatedProvider{}))

	t.Run("requires sign-in", func(t *testing.T) {
		r := call(t, api, http.MethodPost, "/api/checkout", `{"items":[{"offer_id":1,"quantity":1}],"payment":"success"}`, uuid(), nil)
		if r.status != http.StatusUnauthorized {
			t.Fatalf("status = %d", r.status)
		}
	})

	t.Run("idempotency: same key twice -> one order, same response; other cart -> 422", func(t *testing.T) {
		e := e.sub(t)
		offer := e.newOffer(999, 5)
		_, cookie := e.user("idem@example.com")
		key := uuid()
		body := mustJSON(req("success", item(offer, 2)))

		first := call(t, api, http.MethodPost, "/api/checkout", body, key, cookie)
		second := call(t, api, http.MethodPost, "/api/checkout", body, key, cookie)
		if first.status != http.StatusCreated || second.status != http.StatusCreated {
			t.Fatalf("statuses = %d, %d: %s", first.status, second.status, second.body)
		}
		if first.body != second.body || first.replayed || !second.replayed {
			t.Fatalf("responses differ or replay header wrong:\n%s\n%s", first.body, second.body)
		}
		if got := e.keyStatuses(offer); got["sold"] != 2 || got["available"] != 3 {
			t.Fatalf("key statuses = %v (a replay must not buy again)", got)
		}

		other := call(t, api, http.MethodPost, "/api/checkout", mustJSON(req("success", item(offer, 1))), key, cookie)
		if other.status != http.StatusUnprocessableEntity {
			t.Fatalf("different cart, same key: %d %s", other.status, other.body)
		}
	})

	t.Run("idempotency: parallel double click -> one order", func(t *testing.T) {
		e := e.sub(t)
		offer := e.newOffer(999, 5)
		_, cookie := e.user("doubleclick@example.com")
		key := uuid()
		body := mustJSON(req("success", item(offer, 1)))
		var wg sync.WaitGroup
		out := make([]resp, 5)
		for i := range out {
			wg.Add(1)
			go func() { defer wg.Done(); out[i] = call(t, api, http.MethodPost, "/api/checkout", body, key, cookie) }()
		}
		wg.Wait()
		for _, r := range out {
			if r.status != http.StatusCreated && r.status != http.StatusAccepted {
				t.Fatalf("status = %d %s", r.status, r.body)
			}
		}
		if got := e.keyStatuses(offer); got["sold"] != 1 {
			t.Fatalf("key statuses = %v, want exactly one sold", got)
		}
	})

	t.Run("bad requests", func(t *testing.T) {
		e := e.sub(t)
		offer := e.newOffer(100, 1)
		_, cookie := e.user("bad@example.com")
		cases := []struct {
			name, body, key string
			want            int
		}{
			{"no idempotency key", mustJSON(req("success", item(offer, 1))), "", 400},
			{"key not a uuid", mustJSON(req("success", item(offer, 1))), "abc", 400},
			{"client sends a price", fmt.Sprintf(`{"items":[{"offer_id":%d,"quantity":1,"unit_price_cents":1}],"payment":"success"}`, offer), uuid(), 400},
			{"unknown payment", mustJSON(req("card", item(offer, 1))), uuid(), 400},
			{"empty cart", `{"items":[],"payment":"success"}`, uuid(), 400},
			{"quantity 0", mustJSON(req("success", item(offer, 0))), uuid(), 400},
			{"quantity 11", mustJSON(req("success", item(offer, 11))), uuid(), 400},
			{"duplicate offer", mustJSON(req("success", item(offer, 1), item(offer, 1))), uuid(), 400},
			{"unknown offer", mustJSON(req("success", item(999999, 1))), uuid(), 400},
		}
		for _, c := range cases {
			if r := call(t, api, http.MethodPost, "/api/checkout", c.body, c.key, cookie); r.status != c.want {
				t.Errorf("%s: %d %s", c.name, r.status, r.body)
			}
		}
	})

	t.Run("out of stock -> 409 with shortages; declined -> 402", func(t *testing.T) {
		e := e.sub(t)
		offer := e.newOffer(100, 1)
		_, cookie := e.user("codes@example.com")
		r := call(t, api, http.MethodPost, "/api/checkout", mustJSON(req("success", item(offer, 2))), uuid(), cookie)
		want := fmt.Sprintf(`"shortages":[{"offer_id":%d,"requested":2,"available":1}]`, offer)
		if r.status != http.StatusConflict || !strings.Contains(r.body, want) {
			t.Fatalf("409: %d %s", r.status, r.body)
		}
		r = call(t, api, http.MethodPost, "/api/checkout", mustJSON(req("decline", item(offer, 1))), uuid(), cookie)
		if r.status != http.StatusPaymentRequired || !strings.Contains(r.body, `"status":"failed"`) {
			t.Fatalf("402: %d %s", r.status, r.body)
		}
	})

	t.Run("orders list and detail; user B can't see user A's order", func(t *testing.T) {
		e := e.sub(t)
		offer := e.newOffer(450, 3)
		_, alice := e.user("alice@example.com")
		_, bob := e.user("bob@example.com")

		var ids []int64
		for range 2 {
			r := call(t, api, http.MethodPost, "/api/checkout", mustJSON(req("success", item(offer, 1))), uuid(), alice)
			var b struct{ Order orders.Order }
			if err := json.Unmarshal([]byte(r.body), &b); err != nil || r.status != http.StatusCreated {
				t.Fatalf("checkout: %d %s", r.status, r.body)
			}
			ids = append(ids, b.Order.ID)
		}

		list := call(t, api, http.MethodGet, "/api/orders", "", "", alice)
		var l struct{ Orders []orders.OrderSummary }
		if err := json.Unmarshal([]byte(list.body), &l); err != nil || len(l.Orders) != 2 {
			t.Fatalf("list: %d %s", list.status, list.body)
		}
		if l.Orders[0].ID != ids[1] || l.Orders[1].ID != ids[0] || l.Orders[0].ItemCount != 1 {
			t.Fatalf("not newest first: %+v (ids %v)", l.Orders, ids)
		}

		detail := call(t, api, http.MethodGet, fmt.Sprintf("/api/orders/%d", ids[0]), "", "", alice)
		if detail.status != http.StatusOK || !strings.Contains(detail.body, `"keys":["TEST-`) {
			t.Fatalf("detail: %d %s", detail.status, detail.body)
		}

		// Bob: someone else's order looks exactly like one that doesn't exist.
		stolen := call(t, api, http.MethodGet, fmt.Sprintf("/api/orders/%d", ids[0]), "", "", bob)
		missing := call(t, api, http.MethodGet, "/api/orders/99999999", "", "", bob)
		if stolen.status != http.StatusNotFound || missing.status != http.StatusNotFound || strings.Contains(stolen.body, "TEST-") {
			t.Fatalf("bob: %d %s / %d", stolen.status, stolen.body, missing.status)
		}
		if bl := call(t, api, http.MethodGet, "/api/orders", "", "", bob); bl.body != `{"orders":[]}`+"\n" {
			t.Fatalf("bob's list: %q", bl.body)
		}
	})
}

// sub returns the env bound to a subtest's t, so helper failures stop that subtest only.
func (e *env) sub(t *testing.T) *env {
	c := *e
	c.t = t
	return &c
}
