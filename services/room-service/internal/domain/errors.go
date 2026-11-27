package domain

import "errors"

var (
	ErrInvalidRoomNumber = errors.New("room number is required")
	ErrInvalidFloor      = errors.New("floor cannot be negative")
	ErrInvalidCapacity   = errors.New("capacity must be greater than zero")
	ErrInvalidPrice      = errors.New("price cannot be negative")
	ErrInvalidRoomType   = errors.New("invalid room type")
	ErrInvalidRoomStatus = errors.New("invalid room status")

	ErrRoomNotFound     = errors.New("room not found")
	ErrRoomNumberExists = errors.New("room number already exists")
)
