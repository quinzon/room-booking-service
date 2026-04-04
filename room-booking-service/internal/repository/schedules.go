package repository

import (
	"context"
	"errors"

	"room-booking-service/internal/apperrors"
	"room-booking-service/internal/domain"
	database "room-booking-service/internal/infrastructure/db"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SchedulesRepository struct {
	db *pgxpool.Pool
}

func NewSchedulesRepository(db *pgxpool.Pool) *SchedulesRepository {
	return &SchedulesRepository{db: db}
}

func (repo *SchedulesRepository) ExistsByRoomID(ctx context.Context, roomID string) (bool, error) {
	const query = `
		SELECT 1
		FROM schedules
		WHERE room_id = $1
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

func (repo *SchedulesRepository) GetByRoomID(ctx context.Context, roomID string) (*domain.Schedule, error) {
	const query = `
		SELECT id, room_id, days_of_week, to_char(start_time, 'HH24:MI'), to_char(end_time, 'HH24:MI')
		FROM schedules
		WHERE room_id = $1
	`

	executor := database.GetExecutor(ctx, repo.db)
	schedule, err := scanSchedule(executor.QueryRow(ctx, query, roomID))
	if err == nil {
		return schedule, nil
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}

	return nil, err
}

func (repo *SchedulesRepository) Create(ctx context.Context, schedule domain.Schedule) (*domain.Schedule, error) {
	const query = `
		INSERT INTO schedules (id, room_id, days_of_week, start_time, end_time)
		VALUES ($1, $2, $3, $4::time, $5::time)
		RETURNING id, room_id, days_of_week, to_char(start_time, 'HH24:MI'), to_char(end_time, 'HH24:MI')
	`

	daysOfWeek := make([]int16, 0, len(schedule.DaysOfWeek))
	for _, day := range schedule.DaysOfWeek {
		daysOfWeek = append(daysOfWeek, int16(day))
	}

	executor := database.GetExecutor(ctx, repo.db)
	createdSchedule, err := scanSchedule(executor.QueryRow(ctx, query, schedule.ID, schedule.RoomID, daysOfWeek, schedule.StartTime, schedule.EndTime))
	if err == nil {
		return createdSchedule, nil
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return nil, apperrors.ErrInvalidRequest
	}

	return nil, err
}

func scanSchedule(row interface{ Scan(dest ...any) error }) (*domain.Schedule, error) {
	var (
		schedule   domain.Schedule
		daysOfWeek []int16
		startTime  pgtype.Text
		endTime    pgtype.Text
	)

	if err := row.Scan(&schedule.ID, &schedule.RoomID, &daysOfWeek, &startTime, &endTime); err != nil {
		return nil, err
	}

	schedule.DaysOfWeek = make([]int, 0, len(daysOfWeek))
	for _, day := range daysOfWeek {
		schedule.DaysOfWeek = append(schedule.DaysOfWeek, int(day))
	}

	if startTime.Valid {
		schedule.StartTime = startTime.String
	}

	if endTime.Valid {
		schedule.EndTime = endTime.String
	}

	return &schedule, nil
}
