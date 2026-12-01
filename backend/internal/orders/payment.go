package orders

import (
	"context"
	"fmt"
	"time"
)

// PaymentProvider charges an order. A real implementation (Stripe, a bank) is a slow network
// call that can fail or time out, which is why the checkout calls it OUTSIDE any database
// transaction: holding row locks while waiting on the network would block other buyers.
type PaymentProvider interface {
	Charge(ctx context.Context, p Payment) (PaymentResult, error)
}

type Payment struct {
	OrderID     int64
	AmountCents int64
	Method      string // "success" | "decline"
}

type PaymentResult struct {
	Approved  bool
	Reference string // provider's transaction id
	Reason    string // why it was declined
}

// SimulatedProvider is the demo payment: no card data, no money. The buyer picks the outcome
// ("Test payment – succeeds" / "– declined"); Delay imitates network latency.
type SimulatedProvider struct{ Delay time.Duration }

func (p SimulatedProvider) Charge(ctx context.Context, pay Payment) (PaymentResult, error) {
	select {
	case <-time.After(p.Delay):
	case <-ctx.Done():
		return PaymentResult{}, ctx.Err()
	}
	switch pay.Method {
	case "success":
		return PaymentResult{Approved: true, Reference: fmt.Sprintf("sim_%d", pay.OrderID)}, nil
	case "decline":
		return PaymentResult{Approved: false, Reason: "payment declined (test payment)"}, nil
	default:
		return PaymentResult{}, fmt.Errorf("unknown payment method %q", pay.Method)
	}
}
