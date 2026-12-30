package database

import (
	"context"

	"github.com/Em1rGuven/ticketBooking/user-service/errs"
	"github.com/Em1rGuven/ticketBooking/user-service/types"
	"golang.org/x/crypto/bcrypt"
)

func (d *DatabaseContainer) Login(ctx context.Context, username, password string) (*types.User, error) {
	if ctx.Err() != nil {
		return nil, errs.RequestCancelled
	}

	var (
		userID       int
		passwordHash string
	)
	err := d.db.QueryRow(ctx, "SELECT user_id, passwordHash FROM users WHERE username = $1", username).Scan(&userID, &passwordHash)
	if err != nil {
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(password)); err != nil {
		return nil, errs.InvalidLoginInfo
	}
	return &types.User{
		UserID:   userID,
		Username: username,
	}, nil
}
