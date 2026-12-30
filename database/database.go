package database

import (
	"context"
	"log"
	"time"

	"github.com/Em1rGuven/ticketBooking/booking-service/rooms"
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

	eventRows, err := d.db.Query(ctx, getEventsQuery, currentTimeMs)
	if err != nil {
		return nil, err
	}
	defer eventRows.Close()

	for eventRows.Next() {
		event := &rooms.Room{
			Users:  make(map[int]*rooms.Client),
			Booked: make(map[rooms.Seat]rooms.SeatStatus),
		}
		if err = eventRows.Scan(&event.RoomID, &event.RoomTitle, &event.RoomDesc, &event.TotalRow, &event.TotalCol, &event.Expires); err != nil {
			return nil, err
		}

		eventIDs = append(eventIDs, event.RoomID)
		events[event.RoomID] = event
	}
	if err = eventRows.Err(); err != nil {
		return nil, err
	}
	eventRows.Close()

	if len(eventIDs) == 0 {
		return events, nil
	}

	seatRows, err := d.db.Query(ctx, seatsQuery, eventIDs)
	if err != nil {
		return nil, err
	}
	defer seatRows.Close()

	for seatRows.Next() {
		var (
			eventID          string
			seatRow, seatCol int32
		)
		if err = seatRows.Scan(&eventID, &seatRow, &seatCol); err != nil {
			return nil, err
		}
		events[eventID].Booked[rooms.Seat{
			Row: seatRow,
			Col: seatCol,
		}] = rooms.BOOKED
	}
	if err = seatRows.Err(); err != nil {
		return nil, err
	}

	return events, nil
}
