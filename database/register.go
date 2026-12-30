package database

import (
	"context"

	"github.com/Em1rGuven/ticketBooking/user-service/types"
)

func (d *DatabaseContainer) Register(ctx context.Context, username, password string) (*types.User, error) {
	return nil, nil
}
