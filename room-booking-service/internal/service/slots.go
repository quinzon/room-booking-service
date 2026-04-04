package service

import (
	"context"
	"time"

	"room-booking-service/internal/apperrors"
	"room-booking-service/internal/domain"
)

type SlotsRoomsRepository interface {
	ExistsByID(ctx context.Context, roomID string) (bool, error)
	LockByID(ctx context.Context, roomID string) error
}

type SlotsSchedulesRepository interface {
	GetByRoomID(ctx context.Context, roomID string) (*domain.Schedule, error)
}

type SlotsStorage interface {
	CreateMany(ctx context.Context, slots []domain.Slot) error
	HasByDate(ctx context.Context, roomID string, from time.Time, to time.Time) (bool, error)
	ListExistingDates(ctx context.Context, roomID string, from time.Time, to time.Time) ([]time.Time, error)
	ListAvailableByDate(ctx context.Context, roomID string, from time.Time, to time.Time) ([]domain.Slot, error)
}

type SlotsService struct {
	roomsRepository     SlotsRoomsRepository
	schedulesRepository SlotsSchedulesRepository
	slotsRepository     SlotsStorage
	txManager           TransactionManager
}

func NewSlotsService(
	roomsRepository SlotsRoomsRepository,
	schedulesRepository SlotsSchedulesRepository,
	slotsRepository SlotsStorage,
	txManager TransactionManager,
) *SlotsService {
	return &SlotsService{
		roomsRepository:     roomsRepository,
		schedulesRepository: schedulesRepository,
		slotsRepository:     slotsRepository,
		txManager:           txManager,
	}
}

func (s *SlotsService) ListAvailable(ctx context.Context, roomID string, date time.Time) ([]domain.Slot, error) {
	requestedDate := normalizeUTCDate(date)
	requestedDateEnd := requestedDate.AddDate(0, 0, 1)
	requestedWindowEnd := requestedDate.AddDate(0, 0, slotsGenerationWindowDays)
	now := time.Now().UTC()
	today := normalizeUTCDate(now)
	if requestedDate.Before(today) {
		return []domain.Slot{}, nil
	}

	queryFrom := requestedDate
	if now.After(queryFrom) {
		queryFrom = now
	}

	hasSlots, err := s.slotsRepository.HasByDate(ctx, roomID, requestedDate, requestedDateEnd)
	if err != nil {
		return nil, err
	}

	if hasSlots {
		return s.slotsRepository.ListAvailableByDate(ctx, roomID, queryFrom, requestedDateEnd)
	}

	schedule, err := s.schedulesRepository.GetByRoomID(ctx, roomID)
	if err != nil {
		return nil, err
	}

	if schedule == nil {
		exists, err := s.roomsRepository.ExistsByID(ctx, roomID)
		if err != nil {
			return nil, err
		}

		if !exists {
			return nil, apperrors.ErrRoomNotFound
		}

		return []domain.Slot{}, nil
	}

	if !scheduleHasDate(*schedule, requestedDate) {
		return []domain.Slot{}, nil
	}

	err = s.generateSlots(ctx, roomID, requestedDate, requestedWindowEnd)
	if err != nil {
		return nil, err
	}

	return s.slotsRepository.ListAvailableByDate(ctx, roomID, queryFrom, requestedDateEnd)
}

func (s *SlotsService) generateSlots(
	ctx context.Context,
	roomID string,
	requestedDate time.Time,
	requestedWindowEnd time.Time,
) error {
	return s.txManager.WithTransaction(ctx, func(txCtx context.Context) error {
		if err := s.roomsRepository.LockByID(txCtx, roomID); err != nil {
			return err
		}

		txSchedule, err := s.schedulesRepository.GetByRoomID(txCtx, roomID)
		if err != nil {
			return err
		}

		if txSchedule == nil {
			return nil
		}

		txExistingDates, err := s.slotsRepository.ListExistingDates(txCtx, roomID, requestedDate, requestedWindowEnd)
		if err != nil {
			return err
		}

		slots, err := generateSlotsWindow(
			*txSchedule,
			requestedDate,
			slotsGenerationWindowDays,
			txExistingDates,
		)
		if err != nil {
			return err
		}

		return s.slotsRepository.CreateMany(txCtx, slots)
	})
}
