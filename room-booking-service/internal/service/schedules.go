package service

import (
	"context"
	"slices"
	"time"

	"room-booking-service/internal/apperrors"
	"room-booking-service/internal/domain"

	"github.com/google/uuid"
)

const (
	slotDuration           = 30 * time.Minute
	initialSlotsWindowDays = 7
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

		slots, err := generateSlots(*createdSchedule, time.Now().UTC(), initialSlotsWindowDays)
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

func parseClock(value string) (time.Time, error) {
	if parsed, err := time.Parse("15:04", value); err == nil {
		return parsed, nil
	}

	return time.Parse("3:04", value)
}

func generateSlots(schedule domain.Schedule, from time.Time, days int) ([]domain.Slot, error) {
	startClock, err := parseClock(schedule.StartTime)
	if err != nil {
		return nil, err
	}

	endClock, err := parseClock(schedule.EndTime)
	if err != nil {
		return nil, err
	}

	fromUTC := from.UTC()
	baseDate := time.Date(fromUTC.Year(), fromUTC.Month(), fromUTC.Day(), 0, 0, 0, 0, time.UTC)

	slots := make([]domain.Slot, 0)
	for dayOffset := 0; dayOffset < days; dayOffset++ {
		date := baseDate.AddDate(0, 0, dayOffset)
		if !slices.Contains(schedule.DaysOfWeek, toScheduleWeekday(date.Weekday())) {
			continue
		}

		slotStart := time.Date(
			date.Year(),
			date.Month(),
			date.Day(),
			startClock.Hour(),
			startClock.Minute(),
			0,
			0,
			time.UTC,
		)
		dayEnd := time.Date(
			date.Year(),
			date.Month(),
			date.Day(),
			endClock.Hour(),
			endClock.Minute(),
			0,
			0,
			time.UTC,
		)

		for currentStart := slotStart; currentStart.Before(dayEnd); currentStart = currentStart.Add(slotDuration) {
			currentEnd := currentStart.Add(slotDuration)
			if currentEnd.After(dayEnd) {
				break
			}

			slots = append(slots, domain.Slot{
				ID:     uuid.NewString(),
				RoomID: schedule.RoomID,
				Start:  currentStart,
				End:    currentEnd,
			})
		}
	}

	return slots, nil
}

func toScheduleWeekday(weekday time.Weekday) int {
	switch weekday {
	case time.Sunday:
		return 7
	default:
		return int(weekday)
	}
}
