package main

import (
	"context"

	"github.com/Em1rGuven/ticketBooking/booking-service/rooms"
	"github.com/Em1rGuven/ticketBooking/booking-service/types"

	"github.com/Em1rGuven/ticketBooking/booking-service/errs"
	booking "github.com/Em1rGuven/ticketBooking/booking-service/service"
)

func (b *BookingService) CreateRoom(ctx context.Context, req *booking.CreateRoomRequest) (*booking.CreateRoomResponse, error) {
	claims, err := CheckMetadata(ctx)
	if err != nil {
		return nil, err
	}
	if !claims.IsAdmin {
		return nil, errs.UserUnauthorized
	}

	var (
		roomID string
	)
	if roomID, err = b.manager.AddRoomToManager(req.RoomTitle, req.RoomDescription, req.RowCount, req.ColCount, req.DurationMs); err != nil {
		return nil, err
	}

	return &booking.CreateRoomResponse{
		RoomId: roomID,
	}, nil
}

func (b *BookingService) ListRooms(ctx context.Context, req *booking.ListRoomsRequest) (*booking.ListRoomsResponse, error) {
	rooms, err := b.manager.ListAllRooms()
	if err != nil {
		return nil, err
	}

	roomsSummary := make([]*booking.RoomSummary, 0, len(rooms))
	for i := range rooms {
		roomsSummary = append(roomsSummary, &booking.RoomSummary{
			RoomId:          rooms[i].RoomID,
			RoomTitle:       rooms[i].RoomTitle,
			RoomDescription: rooms[i].RoomDesc,
			ExpiresAtMs:     rooms[i].Expires,
		})
	}
	return &booking.ListRoomsResponse{
		Rooms: roomsSummary,
	}, nil
}

// Bu fonksiyon çok da gerekli değildi, tasarım hatası
// Kullanıcıyı odaya bağlamaz, sadece odadaki Snapshot'u alır
// Client bir odanın görüntüsünü alabilmek için Stream başlatmadan önce kesinlikle bu fonksiyonu çağırmalı
// Odaya bağlanıp canlı durumları görebilmek ve işlem yapabilmek için hemen arkasından Client bir Stream başlatmalı
func (b *BookingService) JoinRoom(ctx context.Context, req *booking.JoinRoomRequest) (*booking.JoinRoomResponse, error) {
	room, ok := b.manager.GetRoom(req.RoomId)
	if !ok {
		return nil, errs.RoomNotExist
	}

	data := room.NewRoomData()
	resp := &booking.JoinRoomResponse{
		RowCount:    data.TotalRow,
		ColCount:    data.TotalCol,
		ExpiresAtMs: data.Expires,
	}
	seats, err := room.GetBookedSeats()
	if err != nil {
		return nil, err
	}
	for _, v := range seats {
		resp.BookedSeats = append(resp.BookedSeats, &booking.Seat{
			Row: v.Row,
			Col: v.Col,
		})
	}
	return resp, nil
}

func (b *BookingService) StreamSeatUpdates(req *booking.StreamSeatUpdatesRequest, stream types.ClientStream) error {
	claims, err := CheckMetadata(stream.Context())
	if err != nil {
		return err
	}

	var (
		client *rooms.Client
	)
	if client, err = b.manager.JoinRoom(claims.UserID, stream, req.RoomId); err != nil {
		return err
	}
	defer b.manager.LeaveClient(claims.UserID, req.RoomId, client)

	bookedSeats, err := b.manager.BookedSeats(req.RoomId)
	if err != nil {
		return err
	}
	firstPackage := &booking.StreamSeatUpdatesResponse{}
	for i := range bookedSeats {
		firstPackage.Seat = append(firstPackage.Seat, &booking.Seat{
			Row: bookedSeats[i].Row,
			Col: bookedSeats[i].Col,
		})
	}
	if err := stream.Send(firstPackage); err != nil {
		return err
	}
	go client.Sender(b.manager.AllBookedSeats(req.RoomId))

outer:
	for {
		select {
		case <-stream.Context().Done():
			break outer
		case <-client.Done:
			break outer
		}
	}
	return nil
}

func (b *BookingService) LeaveRoom(ctx context.Context, req *booking.LeaveRoomRequest) (*booking.LeaveRoomResponse, error) {
	claims, err := CheckMetadata(ctx)
	if err != nil {
		return nil, err
	}

	err = b.manager.LeaveRoom(claims.UserID, req.RoomId)
	return &booking.LeaveRoomResponse{}, err
}
