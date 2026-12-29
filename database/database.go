package database

import (
	"context"
	"log"
	"time"

	"github.com/Em1rGuven/ticketBooking/booking-service/rooms"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	_ "embed"
)

//go:embed queries/getEvents.sql
var getEventsQuery string

//go:embed queries/seats.sql
var seatsQuery string

type DatabaseContainer struct {
	db *pgxpool.Pool
}

func NewDatabaseContainer(DB_URL string) (*DatabaseContainer, error) {
	db, err := pgxpool.New(context.Background(), DB_URL)
	if err != nil {
		log.Println(err)
		return nil, err
	}

	if err = db.Ping(context.Background()); err != nil {
		log.Println(err)
		db.Close()
		return nil, err
	}

	return &DatabaseContainer{db: db}, nil
}

func (d *DatabaseContainer) Stop() {
	d.db.Close()
}

func (d *DatabaseContainer) GetEventsDB(ctx context.Context) (events map[string]*rooms.Room, err error) {
	events = make(map[string]*rooms.Room)
	eventIDs := make([]string, 0)
	currentTimeMs := time.Now().UnixMilli()
	var rows pgx.Rows
	rows, err = d.db.Query(ctx, getEventsQuery, currentTimeMs)
	if err != nil {
		return
	}

	for rows.Next() {
		event := &rooms.Room{
			Users:  make(map[int]*rooms.Client),
			Booked: make(map[rooms.Seat]rooms.SeatStatus),
		}
		if err = rows.Scan(&event.RoomID, &event.RoomTitle, &event.RoomDesc, &event.TotalRow, &event.TotalCol, &event.Expires); err != nil {
			return
		}

		eventIDs = append(eventIDs, event.RoomID)
		events[event.RoomID] = event
	}
	if err = rows.Err(); err != nil {
		return
	}
	rows.Close()

	if len(eventIDs) == 0 {
		return
	}
	rows, err = d.db.Query(ctx, seatsQuery, eventIDs)
	if err != nil {
		return
	}
	for rows.Next() {
		var (
			eventID          string
			seatRow, seatCol int32
		)
		if err = rows.Scan(&eventID, &seatRow, &seatCol); err != nil {
			return
		}
		events[eventID].Booked[rooms.Seat{
			Row: seatRow,
			Col: seatCol,
		}] = rooms.BOOKED
	}
	if err = rows.Err(); err != nil {
		return
	}
	rows.Close()

	return
}
