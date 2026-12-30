package payment

import (
	"context"
	"errors"
	"math/rand/v2"
	"time"
)

var ErrPaymentFailed error = errors.New("payment failed")

type PaymentContainer struct{}

func NewPaymentContainer() *PaymentContainer {
	return &PaymentContainer{}
}

func (p *PaymentContainer) Pay(ctx context.Context) error {
	delay := time.Duration(1000+rand.IntN(1501)) * time.Millisecond
	timer := time.NewTimer(delay)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
	}

	if rand.Float64() < 0.8 {
		return nil
	}
	return ErrPaymentFailed
}
