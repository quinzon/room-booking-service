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

type BookingsRepository struct {
	db *pgxpool.Pool
}

func NewBookingsRepository(db *pgxpool.Pool) *BookingsRepository {
	return &BookingsRepository{db: db}
}

func (repo *BookingsRepository) HasActiveBySlotID(ctx context.Context, slotID string) (bool, error) {
	const query = `
		SELECT 1
		FROM bookings
		WHERE slot_id = $1
		  AND status = $2
		LIMIT 1
	`

	executor := database.GetExecutor(ctx, repo.db)
	var exists int
	err := executor.QueryRow(ctx, query, slotID, domain.BookingStatusActive).Scan(&exists)
	if err == nil {
		return true, nil
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}

	return false, err
}

func (repo *BookingsRepository) Create(ctx context.Context, booking domain.Booking) (*domain.Booking, error) {
	const query = `
		INSERT INTO bookings (id, slot_id, user_id, status, conference_link, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, slot_id, user_id, status, conference_link, created_at
	`

	executor := database.GetExecutor(ctx, repo.db)
	return scanBooking(executor.QueryRow(
		ctx,
		query,
		booking.ID,
		booking.SlotID,
		booking.UserID,
		booking.Status,
		booking.ConferenceLink,
		booking.CreatedAt,
	))
}

func (repo *BookingsRepository) GetByID(ctx context.Context, bookingID string) (*domain.Booking, error) {
	const query = `
		SELECT id, slot_id, user_id, status, conference_link, created_at
		FROM bookings
		WHERE id = $1
	`

	executor := database.GetExecutor(ctx, repo.db)
	booking, err := scanBooking(executor.QueryRow(ctx, query, bookingID))
	if err == nil {
		return booking, nil
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}

	return nil, err
}

func (repo *BookingsRepository) ListFutureByUserID(ctx context.Context, userID string, now time.Time) ([]domain.Booking, error) {
	const query = `
		SELECT b.id, b.slot_id, b.user_id, b.status, b.conference_link, b.created_at
		FROM bookings b
		INNER JOIN slots s ON s.id = b.slot_id
		WHERE b.user_id = $1
		  AND s.start_at >= $2
		ORDER BY s.start_at, b.id
	`

	executor := database.GetExecutor(ctx, repo.db)
	rows, err := executor.Query(ctx, query, userID, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	bookings := make([]domain.Booking, 0)
	for rows.Next() {
		booking, err := scanBooking(rows)
		if err != nil {
			return nil, err
		}

		bookings = append(bookings, *booking)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return bookings, nil
}

func (repo *BookingsRepository) CountAll(ctx context.Context) (int, error) {
	const query = `
		SELECT COUNT(*)
		FROM bookings
	`

	executor := database.GetExecutor(ctx, repo.db)
	var total int
	if err := executor.QueryRow(ctx, query).Scan(&total); err != nil {
		return 0, err
	}

	return total, nil
}

func (repo *BookingsRepository) ListPage(ctx context.Context, limit int, offset int) ([]domain.Booking, error) {
	const query = `
		SELECT id, slot_id, user_id, status, conference_link, created_at
		FROM bookings
		ORDER BY created_at DESC, id DESC
		LIMIT $1 OFFSET $2
	`

	executor := database.GetExecutor(ctx, repo.db)
	rows, err := executor.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	bookings := make([]domain.Booking, 0)
	for rows.Next() {
		booking, err := scanBooking(rows)
		if err != nil {
			return nil, err
		}

		bookings = append(bookings, *booking)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return bookings, nil
}

func (repo *BookingsRepository) Cancel(ctx context.Context, bookingID string) (*domain.Booking, error) {
	const query = `
		UPDATE bookings
		SET status = $2
		WHERE id = $1
		RETURNING id, slot_id, user_id, status, conference_link, created_at
	`

	executor := database.GetExecutor(ctx, repo.db)
	booking, err := scanBooking(executor.QueryRow(ctx, query, bookingID, domain.BookingStatusCancelled))
	if err == nil {
		return booking, nil
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}

	return nil, err
}

func scanBooking(row interface{ Scan(dest ...any) error }) (*domain.Booking, error) {
	var (
		booking        domain.Booking
		status         string
		conferenceLink pgtype.Text
		createdAt      pgtype.Timestamptz
	)

	if err := row.Scan(
		&booking.ID,
		&booking.SlotID,
		&booking.UserID,
		&status,
		&conferenceLink,
		&createdAt,
	); err != nil {
		return nil, err
	}

	booking.Status = domain.BookingStatus(status)

	if conferenceLink.Valid {
		booking.ConferenceLink = new(conferenceLink.String)
	}

	if createdAt.Valid {
		booking.CreatedAt = new(createdAt.Time)
	}

	return &booking, nil
}
