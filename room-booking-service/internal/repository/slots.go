package repository

import (
	"context"
	"errors"
	"time"

	"room-booking-service/internal/apperrors"
	"room-booking-service/internal/domain"
	database "room-booking-service/internal/infrastructure/db"

	"github.com/jackc/pgx/v5"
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

func (repo *SlotsRepository) GetByIDForUpdate(ctx context.Context, slotID string) (*domain.Slot, error) {
	const query = `
		SELECT id, room_id, start_at, end_at
		FROM slots
		WHERE id = $1
		FOR UPDATE
	`

	executor := database.GetExecutor(ctx, repo.db)
	slot, err := scanSlot(executor.QueryRow(ctx, query, slotID))
	if err == nil {
		return slot, nil
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperrors.ErrSlotNotFound
	}

	return nil, err
}

func (repo *SlotsRepository) CreateMany(ctx context.Context, slots []domain.Slot) error {
	if len(slots) == 0 {
		return nil
	}

	const query = `
		INSERT INTO slots (id, room_id, start_at, end_at)
		SELECT *
		FROM unnest(
			$1::uuid[],
			$2::uuid[],
			$3::timestamptz[],
			$4::timestamptz[]
		) AS slots(id, room_id, start_at, end_at)
		ON CONFLICT (room_id, start_at) DO NOTHING
	`

	ids := make([]string, 0, len(slots))
	roomIDs := make([]string, 0, len(slots))
	starts := make([]time.Time, 0, len(slots))
	ends := make([]time.Time, 0, len(slots))
	for _, slot := range slots {
		ids = append(ids, slot.ID)
		roomIDs = append(roomIDs, slot.RoomID)
		starts = append(starts, slot.Start)
		ends = append(ends, slot.End)
	}

	executor := database.GetExecutor(ctx, repo.db)
	if _, err := executor.Exec(ctx, query, ids, roomIDs, starts, ends); err != nil {
		return err
	}

	return nil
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
			  AND b.status = $4
		  )
		ORDER BY s.start_at, s.id
	`

	executor := database.GetExecutor(ctx, repo.db)
	rows, err := executor.Query(ctx, query, roomID, from, to, domain.BookingStatusActive)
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
