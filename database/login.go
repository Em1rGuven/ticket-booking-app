package database

import (
	"context"

	"github.com/Em1rGuven/ticketBooking/user-service/errs"
	"github.com/Em1rGuven/ticketBooking/user-service/types"
)

func (d *DatabaseContainer) Login(ctx context.Context, username, password string) (*types.User, error) {
	if ctx.Err() != nil {
		return nil, errs.RequestCancelled
	}

	return nil, nil
}
