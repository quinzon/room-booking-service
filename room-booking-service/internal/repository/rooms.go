package repository

import (
	"context"
	"errors"
	"fmt"

	"room-booking-service/internal/apperrors"
	"room-booking-service/internal/domain"
	database "room-booking-service/internal/infrastructure/db"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RoomsRepository struct {
	db *pgxpool.Pool
}

func NewRoomsRepository(db *pgxpool.Pool) *RoomsRepository {
	return &RoomsRepository{db: db}
}

func (repo *RoomsRepository) Create(ctx context.Context, room domain.Room) (*domain.Room, error) {
	const query = `
		INSERT INTO rooms (id, name, description, capacity, created_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, name, description, capacity, created_at
	`

	executor := database.GetExecutor(ctx, repo.db)
	row := executor.QueryRow(ctx, query, room.ID, room.Name, room.Description, room.Capacity, room.CreatedAt)

	createdRoom, err := scanRoom(row)
	if err != nil {
		return nil, err
	}

	return createdRoom, nil
}

func (repo *RoomsRepository) LockByID(ctx context.Context, roomID string) error {
	const query = `
		SELECT id
		FROM rooms
		WHERE id = $1
		FOR UPDATE
	`

	executor := database.GetExecutor(ctx, repo.db)
	var id string
	err := executor.QueryRow(ctx, query, roomID).Scan(&id)
	if err == nil {
		return nil
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return apperrors.ErrRoomNotFound
	}

	return err
}

func (repo *RoomsRepository) ExistsByID(ctx context.Context, roomID string) (bool, error) {
	const query = `
		SELECT 1
		FROM rooms
		WHERE id = $1
	`

	executor := database.GetExecutor(ctx, repo.db)
	var exists int
	err := executor.QueryRow(ctx, query, roomID).Scan(&exists)
	if err == nil {
		return true, nil
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}

	return false, err
}

func (repo *RoomsRepository) List(ctx context.Context) ([]domain.Room, error) {
	const query = `
		SELECT id, name, description, capacity, created_at
		FROM rooms
		ORDER BY created_at DESC, id DESC
	`

	executor := database.GetExecutor(ctx, repo.db)
	rows, err := executor.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	rooms := make([]domain.Room, 0)
	for rows.Next() {
		room, err := scanRoom(rows)
		if err != nil {
			return nil, err
		}

		rooms = append(rooms, *room)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate rooms rows: %w", err)
	}

	return rooms, nil
}

func scanRoom(row interface{ Scan(dest ...any) error }) (*domain.Room, error) {
	var (
		room        domain.Room
		description pgtype.Text
		capacity    pgtype.Int4
		createdAt   pgtype.Timestamptz
	)

	if err := row.Scan(&room.ID, &room.Name, &description, &capacity, &createdAt); err != nil {
		return nil, err
	}

	if description.Valid {
		value := description.String
		room.Description = &value
	}

	if capacity.Valid {
		value := int(capacity.Int32)
		room.Capacity = &value
	}

	if createdAt.Valid {
		value := createdAt.Time
		room.CreatedAt = &value
	}

	return &room, nil
}
