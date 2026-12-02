package usecase

import (
	"context"

	"github.com/Sam44556/hotel-management/services/room-service/internal/application/ports"
	"github.com/Sam44556/hotel-management/services/room-service/internal/domain"
)

type RoomUseCase struct {
	roomRepo ports.RoomRepository
}

func NewRoomUseCase(repo ports.RoomRepository) *RoomUseCase {
	return &RoomUseCase{
		roomRepo: repo,
	}
}

type CreateRoomInput struct {
	RoomNumber    string
	Floor         int
	RoomType      domain.RoomType
	Capacity      int
	PricePerNight float64
}

type UpdateRoomInput struct {
	ID            string
	RoomNumber    string
	Floor         int
	RoomType      domain.RoomType
	Capacity      int
	PricePerNight float64
	Status        domain.RoomStatus
}

func (uc *RoomUseCase) CreateRoom(
	ctx context.Context,
	input CreateRoomInput,
) (*domain.Room, error) {

	room, err := domain.NewRoom(
		input.RoomNumber,
		input.Floor,
		input.RoomType,
		input.Capacity,
		input.PricePerNight,
	)
	if err != nil {
		return nil, err
	}

	if err := uc.roomRepo.Create(ctx, room); err != nil {
		return nil, err
	}

	return room, nil
}

func (uc *RoomUseCase) GetRoom(
	ctx context.Context,
	id string,
) (*domain.Room, error) {

	return uc.roomRepo.GetByID(ctx, id)
}

func (uc *RoomUseCase) ListRooms(
	ctx context.Context,
	page int,
	pageSize int,
) ([]domain.Room, error) {

	if page < 1 || pageSize < 1 || pageSize > 100 {
		return nil, ErrInvalidPagination
	}

	offset := (page - 1) * pageSize

	return uc.roomRepo.List(ctx, pageSize, offset)
}

func (uc *RoomUseCase) UpdateRoom(
	ctx context.Context,
	input UpdateRoomInput,
) (*domain.Room, error) {

	room, err := uc.roomRepo.GetByID(ctx, input.ID)
	if err != nil {
		return nil, err
	}

	room.RoomNumber = input.RoomNumber
	room.Floor = input.Floor
	room.RoomType = input.RoomType
	room.Capacity = input.Capacity
	room.PricePerNight = input.PricePerNight

	if err := room.ChangeStatus(input.Status); err != nil {
		return nil, err
	}

	if err := room.Validate(); err != nil {
		return nil, err
	}

	if err := uc.roomRepo.Update(ctx, room); err != nil {
		return nil, err
	}

	return room, nil
}

func (uc *RoomUseCase) DeleteRoom(
	ctx context.Context,
	id string,
) error {

	room, err := uc.roomRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if room.Status == domain.Occupied {
		return ErrCannotDeleteOccupiedRoom
	}

	return uc.roomRepo.Delete(ctx, id)
}
