package database

import (
	"context"
	"errors"

	"github.com/Em1rGuven/ticketBooking/user-service/errs"
	"github.com/Em1rGuven/ticketBooking/user-service/types"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

func (d *DatabaseContainer) Register(ctx context.Context, username, password string) (*types.User, error) {
	if ctx.Err() != nil {
		return nil, errs.RequestCancelled
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	var userID int
	err = d.db.QueryRow(
		ctx,
		"INSERT INTO users (username, password_hash) VALUES ($1, $2) RETURNING user_id",
		username,
		string(hashedPassword),
	).Scan(&userID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, errs.UserAlreadyExist
		}
		return nil, err
	}

	return &types.User{
		UserID:   userID,
		Username: username,
	}, nil
}
