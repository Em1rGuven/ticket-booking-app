package rooms

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/Em1rGuven/ticketBooking/booking-service/errs"
)

func TestManagerRoomActions(t *testing.T) {
	m := Manager{
		storage:       &mockStorage{},
		clientPayment: &mockPayment{},
		Rooms:         make(map[string]*Room),
		RoomKeys:      make(map[RoomKey]struct{}),
	}

	roomID, err := m.AddRoomToManager("test_room", "a test room", 5, 3, 500000)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.RoomKeys) != 1 {
		t.Fatalf("expected 1 room key, got %d", len(m.RoomKeys))
	}

	const workers = 50
	target := Seat{Row: 1, Col: 1}

	var (
		wg      sync.WaitGroup
		start   = make(chan struct{})
		success atomic.Int32
		taken   atomic.Int32
	)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(userID int) {
			defer wg.Done()
			<-start

			err := m.BookSeat(roomID, userID, target)
			if err == nil {
				success.Add(1)
			} else if errors.Is(err, errs.SeatAlreadyTaken) {
				taken.Add(1)
			} else {
				t.Errorf("unexpected error: %v", err)
			}
		}(i)
	}
	close(start)
	wg.Wait()

	if success.Load() != 1 {
		t.Fatalf("expected 1 success, got %d", success.Load())
	}
	if taken.Load() != workers-1 {
		t.Fatalf("expected %d SeatAlreadyTaken, got %d", workers-1, taken.Load())
	}
}
