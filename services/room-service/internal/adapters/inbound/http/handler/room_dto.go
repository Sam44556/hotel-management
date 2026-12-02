package handler

import (
	"time"

	"github.com/Sam44556/hotel-management/services/room-service/internal/application/usecase"
	"github.com/Sam44556/hotel-management/services/room-service/internal/domain"
)

type CreateRoomRequest struct {
	RoomNumber    string  `json:"room_number" binding:"required"`
	Floor         int     `json:"floor" binding:"gte=0"`
	RoomType      string  `json:"room_type" binding:"required,oneof=STANDARD DELUXE SUITE"`
	Capacity      int     `json:"capacity" binding:"required,gt=0"`
	PricePerNight float64 `json:"price_per_night" binding:"gte=0"`
}

type UpdateRoomRequest struct {
	RoomNumber    string  `json:"room_number" binding:"required"`
	Floor         int     `json:"floor" binding:"gte=0"`
	RoomType      string  `json:"room_type" binding:"required,oneof=STANDARD DELUXE SUITE"`
	Capacity      int     `json:"capacity" binding:"required,gt=0"`
	PricePerNight float64 `json:"price_per_night" binding:"gte=0"`
	Status        string  `json:"status" binding:"required,oneof=AVAILABLE OCCUPIED MAINTENANCE CLEANING"`
}

type RoomResponse struct {
	ID            string    `json:"id"`
	RoomNumber    string    `json:"room_number"`
	Floor         int       `json:"floor"`
	RoomType      string    `json:"room_type"`
	Capacity      int       `json:"capacity"`
	PricePerNight float64   `json:"price_per_night"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type RoomListResponse struct {
	Data     []RoomResponse `json:"data"`
	Page     int            `json:"page"`
	PageSize int            `json:"page_size"`
}

func toRoomResponse(room *domain.Room) RoomResponse {
	return RoomResponse{
		ID:            room.ID,
		RoomNumber:    room.RoomNumber,
		Floor:         room.Floor,
		RoomType:      string(room.RoomType),
		Capacity:      room.Capacity,
		PricePerNight: room.PricePerNight,
		Status:        string(room.Status),
		CreatedAt:     room.CreatedAt,
		UpdatedAt:     room.UpdatedAt,
	}
}

func toCreateRoomInput(req CreateRoomRequest) usecase.CreateRoomInput {
	return usecase.CreateRoomInput{
		RoomNumber:    req.RoomNumber,
		Floor:         req.Floor,
		RoomType:      domain.RoomType(req.RoomType),
		Capacity:      req.Capacity,
		PricePerNight: req.PricePerNight,
	}
}

func toUpdateRoomInput(
	id string,
	req UpdateRoomRequest,
) usecase.UpdateRoomInput {

	return usecase.UpdateRoomInput{
		ID:            id,
		RoomNumber:    req.RoomNumber,
		Floor:         req.Floor,
		RoomType:      domain.RoomType(req.RoomType),
		Capacity:      req.Capacity,
		PricePerNight: req.PricePerNight,
		Status:        domain.RoomStatus(req.Status),
	}
}
