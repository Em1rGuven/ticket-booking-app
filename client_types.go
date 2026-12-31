package main

type endpointConfig struct {
	userServiceURL     string
	bookingServiceAddr string
	bookingUseTLS      bool
}

type SessionInfo struct {
	LoggedIn  bool   `json:"loggedIn"`
	UserID    int    `json:"userId"`
	Username  string `json:"username"`
	IsAdmin   bool   `json:"isAdmin"`
	ExpiresAt int64  `json:"expiresAt"`
}

type SeatDTO struct {
	Row int32 `json:"row"`
	Col int32 `json:"col"`
}

type RoomSummaryDTO struct {
	RoomID          string `json:"roomId"`
	RoomTitle       string `json:"roomTitle"`
	RoomDescription string `json:"roomDescription"`
	ExpiresAtMs     int64  `json:"expiresAtMs"`
}

type CreateRoomInput struct {
	RoomTitle       string `json:"roomTitle"`
	RoomDescription string `json:"roomDescription"`
	RowCount        int32  `json:"rowCount"`
	ColCount        int32  `json:"colCount"`
	DurationMs      int64  `json:"durationMs"`
}

type RoomDetailsDTO struct {
	RoomID          string    `json:"roomId"`
	RoomTitle       string    `json:"roomTitle"`
	RoomDescription string    `json:"roomDescription"`
	RowCount        int32     `json:"rowCount"`
	ColCount        int32     `json:"colCount"`
	ExpiresAtMs     int64     `json:"expiresAtMs"`
	BookedSeats     []SeatDTO `json:"bookedSeats"`
	StreamGen       uint64    `json:"streamGen"`
}

type CardInput struct {
	Holder string `json:"holder"`
	Number string `json:"number"`
	Expiry string `json:"expiry"`
	CVV    string `json:"cvv"`
}

type TicketDTO struct {
	RoomID        string `json:"roomId"`
	RoomTitle     string `json:"roomTitle"`
	ExpiresAtMs   int64  `json:"expiresAtMs"`
	Row           int32  `json:"row"`
	Col           int32  `json:"col"`
	PurchasedAtMs int64  `json:"purchasedAtMs"`
}

type BookSeatResultDTO struct {
	Status  string     `json:"status"`
	Message string     `json:"message"`
	Row     int32      `json:"row"`
	Col     int32      `json:"col"`
	Ticket  *TicketDTO `json:"ticket,omitempty"`
}

type SeatUpdateEvent struct {
	RoomID string    `json:"roomId"`
	Gen    uint64    `json:"gen"`
	Seats  []SeatDTO `json:"seats"`
}

type StreamClosedEvent struct {
	RoomID string `json:"roomId"`
	Gen    uint64 `json:"gen"`
	Reason string `json:"reason"`
}
