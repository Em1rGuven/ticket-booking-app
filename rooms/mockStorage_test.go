package rooms

import "context"

type mockStorage struct {
	bookErr error
}

func (m *mockStorage) GetEventsDB(ctx context.Context) (map[string]*Room, error) {
	return make(map[string]*Room), nil
}

func (m *mockStorage) AddEventDB(ctx context.Context, data RoomData, durationMs int64) error {
	return nil
}

func (m *mockStorage) BookSeatDB(ctx context.Context, eventID string, userID int, seat Seat) error {
	return m.bookErr
}
