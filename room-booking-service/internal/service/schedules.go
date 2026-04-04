package service

import (
	"context"
	"slices"
	"time"

	"room-booking-service/internal/apperrors"
	"room-booking-service/internal/domain"

	"github.com/google/uuid"
)

type SchedulesRepository interface {
	ExistsByRoomID(ctx context.Context, roomID string) (bool, error)
	Create(ctx context.Context, schedule domain.Schedule) (*domain.Schedule, error)
}

type SlotsRepository interface {
	CreateMany(ctx context.Context, slots []domain.Slot) error
}

type RoomLocker interface {
	LockByID(ctx context.Context, roomID string) error
}

type SchedulesService struct {
	roomLocker          RoomLocker
	schedulesRepository SchedulesRepository
	slotsRepository     SlotsRepository
	txManager           TransactionManager
}

func NewSchedulesService(
	roomLocker RoomLocker,
	schedulesRepository SchedulesRepository,
	slotsRepository SlotsRepository,
	txManager TransactionManager,
) *SchedulesService {
	return &SchedulesService{
		roomLocker:          roomLocker,
		schedulesRepository: schedulesRepository,
		slotsRepository:     slotsRepository,
		txManager:           txManager,
	}
}

func (s *SchedulesService) Create(
	ctx context.Context,
	authenticatedUser domain.AuthenticatedUser,
	id string,
	roomID string,
	daysOfWeek []int,
	startTime string,
	endTime string,
) (*domain.Schedule, error) {
	if authenticatedUser.Role != domain.UserRoleAdmin {
		return nil, apperrors.ErrForbidden
	}

	schedule, err := newSchedule(id, roomID, daysOfWeek, startTime, endTime)
	if err != nil {
		return nil, err
	}

	var createdSchedule *domain.Schedule
	err = s.txManager.WithTransaction(ctx, func(txCtx context.Context) error {
		if err := s.roomLocker.LockByID(txCtx, roomID); err != nil {
			return err
		}

		exists, err := s.schedulesRepository.ExistsByRoomID(txCtx, roomID)
		if err != nil {
			return err
		}

		if exists {
			return apperrors.ErrScheduleExists
		}

		createdSchedule, err = s.schedulesRepository.Create(txCtx, *schedule)
		if err != nil {
			return err
		}

		slots, err := generateSlotsWindow(*createdSchedule, time.Now().UTC(), slotsGenerationWindowDays, nil)
		if err != nil {
			return err
		}

		if err := s.slotsRepository.CreateMany(txCtx, slots); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return createdSchedule, nil
}

func newSchedule(id string, roomID string, daysOfWeek []int, startTime string, endTime string) (*domain.Schedule, error) {
	if roomID == "" {
		return nil, apperrors.ErrInvalidRequest
	}

	normalizedDays := normalizeDaysOfWeek(daysOfWeek)
	if len(normalizedDays) == 0 {
		return nil, apperrors.ErrInvalidRequest
	}

	start, err := parseClock(startTime)
	if err != nil {
		return nil, apperrors.ErrInvalidRequest
	}

	end, err := parseClock(endTime)
	if err != nil {
		return nil, apperrors.ErrInvalidRequest
	}

	if !start.Before(end) {
		return nil, apperrors.ErrInvalidRequest
	}

	if end.Sub(start) < slotDuration {
		return nil, apperrors.ErrInvalidRequest
	}

	if id == "" {
		id = uuid.NewString()
	}

	return &domain.Schedule{
		ID:         id,
		RoomID:     roomID,
		DaysOfWeek: normalizedDays,
		StartTime:  start.Format("15:04"),
		EndTime:    end.Format("15:04"),
	}, nil
}

func normalizeDaysOfWeek(daysOfWeek []int) []int {
	normalized := make([]int, 0, len(daysOfWeek))
	for _, day := range daysOfWeek {
		if slices.Contains(normalized, day) {
			continue
		}

		normalized = append(normalized, day)
	}

	slices.Sort(normalized)

	return normalized
}
