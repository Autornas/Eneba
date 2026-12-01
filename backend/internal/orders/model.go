package orders

import "time"

// Order statuses (see migration 00005 for the state machine).
const (
	StatusPending   = "pending"
	StatusPaid      = "paid"
	StatusFulfilled = "fulfilled"
	StatusFailed    = "failed"
	StatusExpired   = "expired"
)

// ReservationTTL is how long keys stay reserved for an unfinished checkout before they are
// released and the order is marked expired.
const ReservationTTL = 15 * time.Minute

// Limits on one checkout request.
const (
	MaxLines            = 20
	MaxQuantityPerOffer = 10
)

// CheckoutItem is one line the client wants to buy. Deliberately no price: the server decides.
type CheckoutItem struct {
	OfferID  int64 `json:"offer_id"`
	Quantity int   `json:"quantity"`
}

// CheckoutRequest is the POST /api/checkout body.
type CheckoutRequest struct {
	Items   []CheckoutItem `json:"items"`
	Payment string         `json:"payment"` // "success" | "decline" (simulated test payments)
}

// OrderItem is one bought offer. Names and price are the copies taken at purchase time.
type OrderItem struct {
	OfferID        int64    `json:"offer_id"`
	ProductSlug    string   `json:"product_slug"`
	ProductName    string   `json:"product_name"`
	SellerName     string   `json:"seller_name"`
	Quantity       int      `json:"quantity"`
	UnitPriceCents int64    `json:"unit_price_cents"`
	Keys           []string `json:"keys"` // only for fulfilled orders, only to their owner
}

// Order is the full order as returned by GET /api/orders/{id} and POST /api/checkout.
type Order struct {
	ID            int64       `json:"id"`
	Status        string      `json:"status"`
	TotalCents    int64       `json:"total_cents"`
	FailureReason *string     `json:"failure_reason"`
	CreatedAt     time.Time   `json:"created_at"`
	PaidAt        *time.Time  `json:"paid_at"`
	FulfilledAt   *time.Time  `json:"fulfilled_at"`
	Items         []OrderItem `json:"items"`
}

// OrderSummary is one row of GET /api/orders.
type OrderSummary struct {
	ID         int64     `json:"id"`
	Status     string    `json:"status"`
	TotalCents int64     `json:"total_cents"`
	ItemCount  int       `json:"item_count"` // keys in the order (sum of quantities)
	CreatedAt  time.Time `json:"created_at"`
}

// Shortage says an offer couldn't be reserved in the requested quantity.
type Shortage struct {
	OfferID   int64 `json:"offer_id"`
	Requested int   `json:"requested"`
	Available int   `json:"available"` // keys this checkout could reserve right now
}

// ShortageError is returned when at least one offer doesn't have enough free keys (-> 409).
type ShortageError struct{ Shortages []Shortage }

func (e *ShortageError) Error() string { return "not enough keys in stock" }
