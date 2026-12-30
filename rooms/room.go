package rooms

import (
	"sync"
	"sync/atomic"
	"time"

	"github.com/Em1rGuven/ticketBooking/booking-service/errs"
	"github.com/Em1rGuven/ticketBooking/booking-service/types"
	"github.com/google/uuid"
)

type SeatStatus uint8

const (
	EMPTY SeatStatus = iota
	PENDING
	BOOKED
)

type Client struct {
	NeedSync atomic.Bool
	IsClosed atomic.Bool
	Stream   types.ClientStream
	Done     chan struct{}
	Ch       chan Seat
	once     sync.Once
}

type Seat struct {
	Row, Col int32
}

type RoomKey struct {
	title, desc        string
	totalRow, totalCol int32
	duration_ms        int64
}

type Room struct {
	RoomID              string
	RoomTitle, RoomDesc string
	TotalRow, TotalCol  int32
	Expires             int64
	Users               map[int]*Client
	Booked              map[Seat]SeatStatus
	mu                  sync.RWMutex
}

type RoomData struct {
	RoomID              string
	RoomTitle, RoomDesc string
	TotalRow, TotalCol  int32
	Expires             int64
}

func NewRoom(title, desc string, row, col int32, expires int64) *Room {
	return &Room{
		RoomID:    uuid.New().String(),
		RoomTitle: title,
		RoomDesc:  desc,
		TotalRow:  row,
		TotalCol:  col,
		Expires:   expires,
		Booked:    make(map[Seat]SeatStatus),
		Users:     make(map[int]*Client),
	}
}

func (r *Room) NewRoomData() RoomData {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return RoomData{
		RoomID:    r.RoomID,
		RoomTitle: r.RoomTitle,
		RoomDesc:  r.RoomDesc,
		TotalRow:  r.TotalRow,
		TotalCol:  r.TotalCol,
		Expires:   r.Expires,
	}
}

func (r *Room) JoinRoom(userID int, stream types.ClientStream) (*Client, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.Users[userID]; ok {
		return nil, errs.UserAlreadyJoined
	}

	client := &Client{
		Stream: stream,
		Done:   make(chan struct{}),
		Ch:     make(chan Seat, min(max(3, r.TotalCol*r.TotalRow), 20)),
		once:   sync.Once{},
	}
	r.Users[userID] = client
	return client, nil
}

func (r *Room) LeaveRoom(userID int) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.Users[userID]; !ok {
		return errs.UserNotExist
	}

	r.Users[userID].Close()
	delete(r.Users, userID)
	return nil
}

func (r *Room) GetBookedSeats() ([]Seat, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	s := make([]Seat, 0, len(r.Booked))
	for i, st := range r.Booked {
		if st == EMPTY || st == PENDING {
			continue
		}
		s = append(s, Seat{
			Row: i.Row,
			Col: i.Col,
		})
	}
	return s, nil
}

func (r *Room) IsExpired() bool {
	return time.Now().UnixMilli() > r.Expires
}

func (r *Room) RoomBookingSeat(userID int, seat Seat) error {
	if r.IsExpired() {
		return errs.EventExpired
	}
	if seat.Row > r.TotalRow || seat.Row <= 0 || seat.Col > r.TotalCol || seat.Col <= 0 {
		return errs.InvalidSeat
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Booked[seat] == PENDING || r.Booked[seat] == BOOKED {
		return errs.SeatAlreadyTaken
	}
	r.Booked[seat] = PENDING

	return nil
}

func (r *Room) SeatStatus(seat Seat, status SeatStatus) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.Booked[seat] = status
}

func (r *Room) BroadcastDelta(seat Seat) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for i := range r.Users {
		select {
		case r.Users[i].Ch <- seat:
		default:
			r.Users[i].NeedSync.Store(true)
		}
	}
}

func (r *Room) LeaveClient(userID int, target *Client) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	cur, ok := r.Users[userID]
	if !ok || cur != target {
		return errs.UserNotExist
	}

	cur.Close()
	delete(r.Users, userID)
	return nil
}
