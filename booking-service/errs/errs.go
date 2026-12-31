package errs

import "errors"

var (
	UserAlreadyJoined          = errors.New("this user already joined to this event")
	EventAlreadyExist          = errors.New("this event already exist")
	RoomNotExist               = errors.New("this event doesn't exist")
	UserNotExist               = errors.New("this user doesn't exist")
	UserUnauthorized           = errors.New("unauthorized user")
	MetadataNotFound           = errors.New("no metadata found")
	CannotGetMetadata          = errors.New("cannot take metadata")
	InvalidAuthorizationFormat = errors.New("invalid authorization format")
	InvalidSignMethod          = errors.New("invalid sign method")
	InvalidToken               = errors.New("invalid token")
	SeatAlreadyTaken           = errors.New("seat already taken")
	EventExpired               = errors.New("event expired")
	BookingFailed              = errors.New("booking failed")
	InvalidSeat                = errors.New("invalid seat")
	ConnectionClosed           = errors.New("conn closed")
	InvalidRowColValues        = errors.New("invalid row or col values")
	InvalidDurationMs          = errors.New("invalid duration ms")
	PaymentFailed              = errors.New("payment failed")
)
