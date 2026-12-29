package database

import (
	"context"

	_ "embed"

	"github.com/Em1rGuven/ticketBooking/booking-service/rooms"
)

//go:embed queries/booking.sql
var bookString string

func (d *DatabaseContainer) BookSeatDB(ctx context.Context, eventID string, userID int, seat rooms.Seat) error {
	_, err := d.db.Exec(ctx, bookString, userID, eventID, seat.Row, seat.Col)
	return err
}
