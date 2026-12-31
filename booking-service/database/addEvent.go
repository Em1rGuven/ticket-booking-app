package database

import (
	"context"

	_ "embed"

	"github.com/Em1rGuven/ticketBooking/booking-service/rooms"
)

//go:embed queries/addEvent.sql
var addEventString string

func (d *DatabaseContainer) AddEventDB(ctx context.Context, data rooms.RoomData, durationMs int64) error {
	_, err := d.db.Exec(ctx, addEventString, data.RoomID, data.RoomTitle, data.RoomDesc, data.TotalRow, data.TotalCol, durationMs, data.Expires)
	return err
}
