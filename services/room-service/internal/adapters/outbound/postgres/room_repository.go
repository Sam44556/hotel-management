package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Sam44556/hotel-management/services/room-service/internal/application/ports"
	"github.com/Sam44556/hotel-management/services/room-service/internal/domain"
)

type RoomRepository struct {
	pool *pgxpool.Pool
}

func NewRoomRepository(pool *pgxpool.Pool) *RoomRepository {
	return &RoomRepository{
		pool: pool,
	}
}

// Create inserts a new room into PostgreSQL.
func (r *RoomRepository) Create(
	ctx context.Context,
	room *domain.Room,
) error {

	query := `
		INSERT INTO rooms (
			room_number,
			floor,
			room_type,
			capacity,
			price_per_night,
			status
		)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id::text, created_at, updated_at
	`

	err := r.pool.QueryRow(
		ctx,
		query,
		room.RoomNumber,
		room.Floor,
		room.RoomType,
		room.Capacity,
		room.PricePerNight,
		room.Status,
	).Scan(
		&room.ID,
		&room.CreatedAt,
		&room.UpdatedAt,
	)

	if err != nil {
		return mapDatabaseError(err)
	}

	return nil
}

// GetByID retrieves one room using its UUID.
func (r *RoomRepository) GetByID(
	ctx context.Context,
	id string,
) (*domain.Room, error) {

	query := `
		SELECT
			id::text,
			room_number,
			floor,
			room_type,
			capacity,
			price_per_night,
			status,
			created_at,
			updated_at
		FROM rooms
		WHERE id = $1
	`

	var room domain.Room

	err := r.pool.QueryRow(ctx, query, id).Scan(
		&room.ID,
		&room.RoomNumber,
		&room.Floor,
		&room.RoomType,
		&room.Capacity,
		&room.PricePerNight,
		&room.Status,
		&room.CreatedAt,
		&room.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrRoomNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("get room: %w", err)
	}

	return &room, nil
}

// List retrieves rooms with pagination.
func (r *RoomRepository) List(
	ctx context.Context,
	limit int,
	offset int,
) ([]domain.Room, error) {

	query := `
		SELECT
			id::text,
			room_number,
			floor,
			room_type,
			capacity,
			price_per_night,
			status,
			created_at,
			updated_at
		FROM rooms
		ORDER BY floor, room_number
		LIMIT $1 OFFSET $2
	`

	rows, err := r.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list rooms: %w", err)
	}
	defer rows.Close()

	rooms := make([]domain.Room, 0)

	for rows.Next() {
		var room domain.Room

		err := rows.Scan(
			&room.ID,
			&room.RoomNumber,
			&room.Floor,
			&room.RoomType,
			&room.Capacity,
			&room.PricePerNight,
			&room.Status,
			&room.CreatedAt,
			&room.UpdatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("scan room: %w", err)
		}

		rooms = append(rooms, room)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate rooms: %w", err)
	}

	return rooms, nil
}

// Update modifies an existing room.
func (r *RoomRepository) Update(
	ctx context.Context,
	room *domain.Room,
) error {

	query := `
		UPDATE rooms
		SET
			room_number = $1,
			floor = $2,
			room_type = $3,
			capacity = $4,
			price_per_night = $5,
			status = $6,
			updated_at = NOW()
		WHERE id = $7
		RETURNING updated_at
	`

	err := r.pool.QueryRow(
		ctx,
		query,
		room.RoomNumber,
		room.Floor,
		room.RoomType,
		room.Capacity,
		room.PricePerNight,
		room.Status,
		room.ID,
	).Scan(&room.UpdatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrRoomNotFound
	}

	if err != nil {
		return mapDatabaseError(err)
	}

	return nil
}

// Delete removes a room.
func (r *RoomRepository) Delete(
	ctx context.Context,
	id string,
) error {

	query := `DELETE FROM rooms WHERE id = $1`

	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete room: %w", err)
	}

	if result.RowsAffected() == 0 {
		return domain.ErrRoomNotFound
	}

	return nil
}

// mapDatabaseError translates PostgreSQL errors into domain errors.
func mapDatabaseError(err error) error {
	var pgErr *pgconn.PgError

	if errors.As(err, &pgErr) {
		if pgErr.Code == "23505" {
			return domain.ErrRoomNumberExists
		}
	}

	return fmt.Errorf("database operation: %w", err)
}

// Compile-time check: RoomRepository must implement the port.
var _ ports.RoomRepository = (*RoomRepository)(nil)
