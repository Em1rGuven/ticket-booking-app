package main

import (
	"context"

	"github.com/Em1rGuven/ticketBooking/booking-service/errs"
	"github.com/Em1rGuven/ticketBooking/booking-service/rooms"
	booking "github.com/Em1rGuven/ticketBooking/booking-service/service"
)

func (b *BookingService) BookSeat(ctx context.Context, req *booking.BookSeatRequest) (*booking.BookSeatResponse, error) {
	claims, err := CheckMetadata(ctx)
	if err != nil {
		return nil, err
	}
	if req.Seat == nil {
		return nil, errs.InvalidSeat
	}

	if err := b.manager.BookSeat(req.RoomId, claims.UserID, rooms.Seat{Row: req.Seat.Row, Col: req.Seat.Col}); err != nil {
		if st := StatusSpecifizer(err); st != booking.BookingStatus_BOOKING_STATUS_UNSPECIFIED {
			return &booking.BookSeatResponse{Status: st, Seat: req.Seat}, nil
		}
		return nil, errs.BookingFailed
	}
	return &booking.BookSeatResponse{
		Status: booking.BookingStatus_BOOKING_STATUS_CONFIRMED,
		Seat: &booking.Seat{
			Row: req.Seat.Row,
			Col: req.Seat.Col,
		},
	}, nil
}

func StatusSpecifizer(err error) booking.BookingStatus {
	switch err {
	case errs.SeatAlreadyTaken:
		return booking.BookingStatus_BOOKING_STATUS_ALREADY_BOOKED
	case errs.EventExpired:
		return booking.BookingStatus_BOOKING_STATUS_EXPIRED
	case errs.InvalidSeat:
		return booking.BookingStatus_BOOKING_STATUS_INVALID_SEAT
	default:
		return booking.BookingStatus_BOOKING_STATUS_UNSPECIFIED
	}
}
