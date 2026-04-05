package service

import (
	"context"
	"slices"

	"room-booking-service/internal/apperrors"
	"room-booking-service/internal/domain"

	"github.com/google/uuid"
)

type SchedulesRepository interface {
	Create(ctx context.Context, schedule domain.Schedule) (*domain.Schedule, error)
}

type SchedulesService struct {
	schedulesRepository SchedulesRepository
}

func NewSchedulesService(
	schedulesRepository SchedulesRepository,
) *SchedulesService {
	return &SchedulesService{
		schedulesRepository: schedulesRepository,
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

	return s.schedulesRepository.Create(ctx, *schedule)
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
