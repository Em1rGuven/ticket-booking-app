package rooms

import (
	"log"

	booking "github.com/Em1rGuven/ticketBooking/booking-service/service"
)

func (c *Client) Close() {
	c.once.Do(func() {
		c.IsClosed.Store(true)
		close(c.Done)
	})
}

func (c *Client) Sender(snapshot func() ([]Seat, error)) {
	defer c.Close()
	seats := make([]*booking.Seat, 0, 1)
	for {
		if c.NeedSync.Swap(false) && snapshot != nil {
			booked, err := snapshot()
			if err != nil {
				log.Println(err)
				return
			}
			syncSeats := make([]*booking.Seat, 0, len(booked))
			for _, s := range booked {
				syncSeats = append(syncSeats, &booking.Seat{Row: s.Row, Col: s.Col})
			}
			if err := c.Stream.Send(&booking.StreamSeatUpdatesResponse{Seat: syncSeats}); err != nil {
				log.Println(err)
				return
			}
			continue
		}

		select {
		case data := <-c.Ch:
			seats = seats[:0]
			seats = append(seats, &booking.Seat{
				Row: data.Row,
				Col: data.Col,
			})
			if err := c.Stream.Send(&booking.StreamSeatUpdatesResponse{
				Seat: seats,
			}); err != nil {
				log.Println(err)
				return
			}
		case <-c.Done:
			return
		case <-c.Stream.Context().Done():
			return
		}
	}
}
