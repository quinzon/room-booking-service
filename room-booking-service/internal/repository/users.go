package repository

import (
	"context"
	"errors"
	"fmt"

	"room-booking-service/internal/apperrors"
	"room-booking-service/internal/domain"
	database "room-booking-service/internal/infrastructure/db"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UsersRepository struct {
	db *pgxpool.Pool
}

func NewUsersRepository(db *pgxpool.Pool) *UsersRepository {
	return &UsersRepository{db: db}
}

func (repo *UsersRepository) Create(ctx context.Context, user domain.User) (*domain.User, error) {
	const query = `
		INSERT INTO users (id, email, password_hash, role, created_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, email, password_hash, role, created_at
	`

	executor := database.GetExecutor(ctx, repo.db)

	createdUser, err := scanUser(executor.QueryRow(
		ctx,
		query,
		user.ID,
		user.Email,
		user.PasswordHash,
		user.Role,
		user.CreatedAt,
	))
	if err == nil {
		return createdUser, nil
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return nil, fmt.Errorf("%w: %s", apperrors.ErrEmailAlreadyExists, user.Email)
	}

	return nil, err
}

func (repo *UsersRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	const query = `
		SELECT id, email, password_hash, role, created_at
		FROM users
		WHERE email = $1
	`

	executor := database.GetExecutor(ctx, repo.db)
	user, err := scanUser(executor.QueryRow(ctx, query, email))
	if err == nil {
		return user, nil
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("%w: %s", apperrors.ErrUserNotFound, email)
	}

	return nil, err
}

func (repo *UsersRepository) Upsert(ctx context.Context, user domain.User) error {
	const query = `
		INSERT INTO users (id, email, password_hash, role, created_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (id) DO UPDATE
		SET
			email = EXCLUDED.email,
			role = EXCLUDED.role
	`

	executor := database.GetExecutor(ctx, repo.db)

	_, err := executor.Exec(
		ctx,
		query,
		user.ID,
		user.Email,
		user.PasswordHash,
		user.Role,
		user.CreatedAt,
	)
	if err != nil {
		return err
	}

	return nil
}

func scanUser(row pgx.Row) (*domain.User, error) {
	var (
		user         domain.User
		role         string
		passwordHash pgtype.Text
		createdAt    pgtype.Timestamptz
	)

	if err := row.Scan(&user.ID, &user.Email, &passwordHash, &role, &createdAt); err != nil {
		return nil, err
	}

	user.Role = domain.UserRole(role)

	if passwordHash.Valid {
		user.PasswordHash = passwordHash.String
	}

	if createdAt.Valid {
		timestamp := createdAt.Time
		user.CreatedAt = &timestamp
	}

	return &user, nil
}
