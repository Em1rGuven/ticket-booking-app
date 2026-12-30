package rooms

import (
	"context"
	"sync"
	"time"

	"github.com/Em1rGuven/ticketBooking/booking-service/errs"
	"github.com/Em1rGuven/ticketBooking/booking-service/types"
)

const (
	MAX_ROW         int32 = 200
	MAX_COL         int32 = 200
	MIN_DURATION_MS       = 1000
)

type Storage interface {
	GetEventsDB(ctx context.Context) (events map[string]*Room, err error)
	AddEventDB(ctx context.Context, data RoomData, durationMs int64) error
	BookSeatDB(ctx context.Context, eventID string, userID int, seat Seat) error
}

type ClientPayment interface {
	Charge(ctx context.Context, userID int, roomID string, seat Seat) error
}

type Manager struct {
	storage       Storage
	clientPayment ClientPayment
	Rooms         map[string]*Room
	RoomKeys      map[RoomKey]struct{}
	mu            sync.RWMutex
}

func NewManager(storage Storage, clientPayment ClientPayment) (*Manager, error) {
	manager := &Manager{
		storage:       storage,
		clientPayment: clientPayment,
		Rooms:         make(map[string]*Room),
		RoomKeys:      make(map[RoomKey]struct{}),
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	rooms, err := manager.storage.GetEventsDB(ctx)
	if err != nil {
		return nil, err
	}
	manager.Rooms = rooms
	go manager.ExpiredRoomsCycle()
	return manager, nil
}

func (m *Manager) GetRoom(roomID string) (*Room, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	room, ok := m.Rooms[roomID]
	return room, ok
}

func (m *Manager) AddRoomToManager(roomTitle, roomDesc string, row, col int32, durationMs int64) (string, error) {
	if row <= 0 || col <= 0 || row > MAX_ROW || col > MAX_COL {
		return "", errs.InvalidRowColValues
	} else if durationMs < MIN_DURATION_MS {
		return "", errs.InvalidDurationMs
	}
	roomKey := RoomKey{
		title:       roomTitle,
		desc:        roomDesc,
		totalRow:    row,
		totalCol:    col,
		duration_ms: durationMs,
	}

	m.mu.Lock()
	if _, ok := m.RoomKeys[roomKey]; ok {
		m.mu.Unlock()
		return "", errs.EventAlreadyExist
	}

	expiresAtMs := time.Now().UnixMilli() + durationMs
	room := NewRoom(roomTitle, roomDesc, row, col, expiresAtMs)
	m.RoomKeys[roomKey] = struct{}{}
	m.mu.Unlock()

	data := room.NewRoomData()
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	if err := m.storage.AddEventDB(ctx, data, durationMs); err != nil {
		m.mu.Lock()
		delete(m.RoomKeys, roomKey)
		m.mu.Unlock()
		return "", err
	}

	m.mu.Lock()
	m.Rooms[room.RoomID] = room
	m.mu.Unlock()

	return room.RoomID, nil
}

func (m *Manager) JoinRoom(userID int, stream types.ClientStream, roomID string) (*Client, error) {
	m.mu.RLock()
	var (
		room *Room
		ok   bool
	)
	if room, ok = m.Rooms[roomID]; !ok {
		m.mu.RUnlock()
		return nil, errs.RoomNotExist
	}
	m.mu.RUnlock()

	return room.JoinRoom(userID, stream)
}

func (m *Manager) LeaveRoom(userID int, roomID string) error {
	m.mu.RLock()
	room := m.Rooms[roomID]
	m.mu.RUnlock()
	if room == nil {
		return errs.RoomNotExist
	}

	if err := room.LeaveRoom(userID); err != nil {
		return err
	}
	return nil
}

func (m *Manager) BookSeat(roomID string, userID int, seat Seat) error {
	m.mu.RLock()
	room := m.Rooms[roomID]
	m.mu.RUnlock()
	if room == nil {
		return errs.RoomNotExist
	}

	if err := room.RoomBookingSeat(userID, seat); err != nil {
		return err
	}
	paymentCtx, paymentCancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer paymentCancel()
	if err := m.clientPayment.Charge(paymentCtx, userID, roomID, seat); err != nil {
		room.SeatStatus(seat, EMPTY)
		return err
	}

	dbCtx, dbCancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer dbCancel()
	if err := m.storage.BookSeatDB(dbCtx, roomID, userID, seat); err != nil {
		room.SeatStatus(seat, EMPTY)
		return err
	}
	room.SeatStatus(seat, BOOKED)
	room.BroadcastDelta(seat)
	return nil
}

func (m *Manager) AllBookedSeats(roomID string) func() ([]Seat, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	room := m.Rooms[roomID]
	if room == nil {
		return nil
	}

	return room.GetBookedSeats
}

func (m *Manager) BookedSeats(roomID string) ([]Seat, error) {
	m.mu.RLock()
	room := m.Rooms[roomID]
	m.mu.RUnlock()
	if room == nil {
		return nil, errs.RoomNotExist
	}

	return room.GetBookedSeats()
}

func (m *Manager) ListAllRooms() ([]RoomData, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	list := make([]RoomData, 0, len(m.Rooms))
	for i := range m.Rooms {
		list = append(list, m.Rooms[i].NewRoomData())
	}
	return list, nil
}

func (m *Manager) LeaveClient(userID int, roomID string, target *Client) error {
	m.mu.RLock()
	room := m.Rooms[roomID]
	m.mu.RUnlock()
	if room == nil {
		return errs.RoomNotExist
	}
	return room.LeaveClient(userID, target)
}
