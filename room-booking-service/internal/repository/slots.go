package repository

import (
	"context"
	"errors"
	"time"

	"room-booking-service/internal/domain"
	database "room-booking-service/internal/infrastructure/db"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SlotsRepository struct {
	db *pgxpool.Pool
}

func NewSlotsRepository(db *pgxpool.Pool) *SlotsRepository {
	return &SlotsRepository{db: db}
}

func (repo *SlotsRepository) HasByDate(ctx context.Context, roomID string, from time.Time, to time.Time) (bool, error) {
	const query = `
		SELECT 1
		FROM slots
		WHERE room_id = $1
		  AND start_at >= $2
		  AND start_at < $3
		LIMIT 1
	`

	executor := database.GetExecutor(ctx, repo.db)
	var exists int
	err := executor.QueryRow(ctx, query, roomID, from, to).Scan(&exists)
	if err == nil {
		return true, nil
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}

	return false, err
}

func (repo *SlotsRepository) CreateMany(ctx context.Context, slots []domain.Slot) error {
	if len(slots) == 0 {
		return nil
	}

	const query = `
		INSERT INTO slots (id, room_id, start_at, end_at)
		VALUES ($1, $2, $3, $4)
	`

	executor := database.GetExecutor(ctx, repo.db)
	for _, slot := range slots {
		if _, err := executor.Exec(ctx, query, slot.ID, slot.RoomID, slot.Start, slot.End); err != nil {
			return err
		}
	}

	return nil
}

func (repo *SlotsRepository) ListExistingDates(ctx context.Context, roomID string, from time.Time, to time.Time) ([]time.Time, error) {
	const query = `
		SELECT DISTINCT ((start_at AT TIME ZONE 'UTC')::date)
		FROM slots
		WHERE room_id = $1
		  AND start_at >= $2
		  AND start_at < $3
		ORDER BY ((start_at AT TIME ZONE 'UTC')::date)
	`

	executor := database.GetExecutor(ctx, repo.db)
	rows, err := executor.Query(ctx, query, roomID, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	dates := make([]time.Time, 0)
	for rows.Next() {
		var date pgtype.Date
		if err := rows.Scan(&date); err != nil {
			return nil, err
		}

		if date.Valid {
			dates = append(dates, date.Time)
		}
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return dates, nil
}

func (repo *SlotsRepository) ListAvailableByDate(ctx context.Context, roomID string, from time.Time, to time.Time) ([]domain.Slot, error) {
	const query = `
		SELECT s.id, s.room_id, s.start_at, s.end_at
		FROM slots s
		WHERE s.room_id = $1
		  AND s.start_at >= $2
		  AND s.start_at < $3
		  AND NOT EXISTS (
			SELECT 1
			FROM bookings b
			WHERE b.slot_id = s.id
			  AND b.status = 'active'
		  )
		ORDER BY s.start_at, s.id
	`

	executor := database.GetExecutor(ctx, repo.db)
	rows, err := executor.Query(ctx, query, roomID, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	slots := make([]domain.Slot, 0)
	for rows.Next() {
		slot, err := scanSlot(rows)
		if err != nil {
			return nil, err
		}

		slots = append(slots, *slot)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return slots, nil
}

func scanSlot(row interface{ Scan(dest ...any) error }) (*domain.Slot, error) {
	var slot domain.Slot

	if err := row.Scan(&slot.ID, &slot.RoomID, &slot.Start, &slot.End); err != nil {
		return nil, err
	}

	return &slot, nil
}
