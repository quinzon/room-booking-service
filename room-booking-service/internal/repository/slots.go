package repository

import (
	"context"

	"room-booking-service/internal/domain"
	database "room-booking-service/internal/infrastructure/db"

	"github.com/jackc/pgx/v5/pgxpool"
)

type SlotsRepository struct {
	db *pgxpool.Pool
}

func NewSlotsRepository(db *pgxpool.Pool) *SlotsRepository {
	return &SlotsRepository{db: db}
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
