package domain

import "time"

// RoomType represents the category of a hotel room.
type RoomType string

const (
	Standard RoomType = "STANDARD"
	Deluxe   RoomType = "DELUXE"
	Suite    RoomType = "SUITE"
)

// RoomStatus represents the physical condition of a room.
type RoomStatus string

const (
	Available   RoomStatus = "AVAILABLE"
	Occupied    RoomStatus = "OCCUPIED"
	Maintenance RoomStatus = "MAINTENANCE"
	Cleaning    RoomStatus = "CLEANING"
)

// Room represents a hotel room.
type Room struct {
	ID            string
	RoomNumber    string
	Floor         int
	RoomType      RoomType
	Capacity      int
	PricePerNight float64
	Status        RoomStatus
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// NewRoom creates a new room with default status.
func NewRoom(
	roomNumber string,
	floor int,
	roomType RoomType,
	capacity int,
	pricePerNight float64,
) (*Room, error) {

	room := &Room{
		RoomNumber:    roomNumber,
		Floor:         floor,
		RoomType:      roomType,
		Capacity:      capacity,
		PricePerNight: pricePerNight,
		Status:        Available,
	}

	if err := room.Validate(); err != nil {
		return nil, err
	}

	return room, nil
}

// Validate checks the room's business rules.
func (r *Room) Validate() error {
	if r.RoomNumber == "" {
		return ErrInvalidRoomNumber
	}

	if r.Floor < 0 {
		return ErrInvalidFloor
	}

	if r.Capacity <= 0 {
		return ErrInvalidCapacity
	}

	if r.PricePerNight < 0 {
		return ErrInvalidPrice
	}

	switch r.RoomType {
	case Standard, Deluxe, Suite:
		// Valid room type.
	default:
		return ErrInvalidRoomType
	}

	return nil
}

// ChangeStatus changes the physical condition of a room.
func (r *Room) ChangeStatus(status RoomStatus) error {
	switch status {
	case Available, Occupied, Maintenance, Cleaning:
		r.Status = status
		return nil
	default:
		return ErrInvalidRoomStatus
	}
}
