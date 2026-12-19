package checkout

import (
	"context"
	"fmt"
)

// PaymentProvider is the company that takes the money. Afterwards it tells us how
// it went, and that ends up in Fulfil.
type PaymentProvider interface {
	// CreatePayment returns the address of the page where the buyer pays.
	CreatePayment(ctx context.Context, paymentID, amountCents int64, currency string) (redirectURL string, err error)
}

// FakeProvider is a simulated provider: its page is one of our own, with a Pay
// and a Decline button. No money moves.
type FakeProvider struct{}

// CreatePayment has nothing to set up, so it only returns the address.
func (FakeProvider) CreatePayment(_ context.Context, paymentID, _ int64, _ string) (string, error) {
	return fmt.Sprintf("/pay/%d", paymentID), nil
}
