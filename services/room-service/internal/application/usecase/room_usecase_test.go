package usecase

import (
	"context"
	"testing"

	"github.com/Sam44556/hotel-management/services/room-service/internal/domain"
)

type mockRoomRepository struct {
	rooms map[string]*domain.Room
}

func newMockRepository() *mockRoomRepository {
	return &mockRoomRepository{
		rooms: make(map[string]*domain.Room),
	}
}

func (m *mockRoomRepository) Create(
	ctx context.Context,
	room *domain.Room,
) error {
	room.ID = "test-room-id"
	m.rooms[room.ID] = room
	return nil
}

func (m *mockRoomRepository) GetByID(
	ctx context.Context,
	id string,
) (*domain.Room, error) {
	room, exists := m.rooms[id]
	if !exists {
		return nil, domain.ErrRoomNotFound
	}
	return room, nil
}

func (m *mockRoomRepository) List(
	ctx context.Context,
	limit, offset int,
) ([]domain.Room, error) {
	result := make([]domain.Room, 0)

	for _, room := range m.rooms {
		result = append(result, *room)
	}

	if offset >= len(result) {
		return result[:0], nil
	}

	end := offset + limit
	if end > len(result) {
		end = len(result)
	}

	return result[offset:end], nil
}

func (m *mockRoomRepository) Update(
	ctx context.Context,
	room *domain.Room,
) error {
	if _, exists := m.rooms[room.ID]; !exists {
		return domain.ErrRoomNotFound
	}

	m.rooms[room.ID] = room
	return nil
}

func (m *mockRoomRepository) Delete(
	ctx context.Context,
	id string,
) error {
	if _, exists := m.rooms[id]; !exists {
		return domain.ErrRoomNotFound
	}

	delete(m.rooms, id)
	return nil
}

func TestCreateRoom(t *testing.T) {
	repo := newMockRepository()
	uc := NewRoomUseCase(repo)

	room, err := uc.CreateRoom(context.Background(), CreateRoomInput{
		RoomNumber:    "101",
		Floor:         1,
		RoomType:      domain.Standard,
		Capacity:      2,
		PricePerNight: 100,
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if room.RoomNumber != "101" {
		t.Errorf("expected room 101, got %s", room.RoomNumber)
	}

	if room.Status != domain.Available {
		t.Errorf("expected AVAILABLE status, got %s", room.Status)
	}
}

func TestCreateRoomInvalidCapacity(t *testing.T) {
	repo := newMockRepository()
	uc := NewRoomUseCase(repo)

	_, err := uc.CreateRoom(context.Background(), CreateRoomInput{
		RoomNumber:    "102",
		Floor:         1,
		RoomType:      domain.Standard,
		Capacity:      0,
		PricePerNight: 100,
	})

	if err != domain.ErrInvalidCapacity {
		t.Errorf("expected invalid capacity error, got %v", err)
	}
}

func TestCannotDeleteOccupiedRoom(t *testing.T) {
	repo := newMockRepository()
	uc := NewRoomUseCase(repo)

	repo.rooms["occupied-room"] = &domain.Room{
		ID:     "occupied-room",
		Status: domain.Occupied,
	}

	err := uc.DeleteRoom(context.Background(), "occupied-room")

	if err != ErrCannotDeleteOccupiedRoom {
		t.Errorf("expected occupied room error, got %v", err)
	}
}
