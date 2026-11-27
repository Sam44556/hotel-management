package ports

import (
	"context"

	"github.com/Sam44556/hotel-management/services/room-service/internal/domain"
)

type RoomRepository interface {
	Create(ctx context.Context, room *domain.Room) error

	GetByID(ctx context.Context, id string) (*domain.Room, error)

	List(ctx context.Context, limit, offset int) ([]domain.Room, error)

	Update(ctx context.Context, room *domain.Room) error

	Delete(ctx context.Context, id string) error
}
