package payment

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/Em1rGuven/ticketBooking/booking-service/errs"
	"github.com/Em1rGuven/ticketBooking/booking-service/rooms"
)

type PaymentContainer struct {
	baseURL string
	client  *http.Client
}

func NewPaymentContainer(baseURL string) *PaymentContainer {
	return &PaymentContainer{
		baseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		client:  &http.Client{Timeout: 6 * time.Second},
	}
}

func (p *PaymentContainer) Charge(ctx context.Context, userID int, roomID string, seat rooms.Seat) error {
	payload, err := json.Marshal(map[string]any{
		"user_id": userID,
		"room_id": roomID,
		"row":     seat.Row,
		"col":     seat.Col,
	})
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/pay", bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return errs.PaymentFailed
	}
	return nil
}
