package rooms

import "time"

func (m *Manager) ExpiredRoomsCycle() {
	roomTicker := time.NewTicker(5 * time.Second)

	roomKeysTicker := time.NewTicker(20 * time.Second)
	defer func() {
		roomTicker.Stop()
		roomKeysTicker.Stop()
	}()

	for {
		select {
		case <-roomTicker.C:
			m.mu.Lock()
			for id := range m.Rooms {
				room := m.Rooms[id]
				if room.IsExpired() {
					room.mu.Lock()
					for _, c := range room.Users {
						c.IsClosed.Store(true)
						close(c.Done)
					}
					clear(room.Users)
					room.mu.Unlock()
					delete(m.Rooms, id)
				}
			}
			m.mu.Unlock()
		case <-roomKeysTicker.C:
			m.mu.Lock()
			clear(m.RoomKeys)
			m.mu.Unlock()
		}
	}
}
