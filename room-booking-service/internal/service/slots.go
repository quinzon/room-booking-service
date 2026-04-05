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
	slotDuration              = 30 * time.Minute
	slotsGenerationWindowDays = 7
)

type SlotsRoomsRepository interface {
	ExistsByID(ctx context.Context, roomID string) (bool, error)
}

type SlotsSchedulesRepository interface {
	GetByRoomID(ctx context.Context, roomID string) (*domain.Schedule, error)
}

type SlotsStorage interface {
	CreateMany(ctx context.Context, slots []domain.Slot) error
	HasByDate(ctx context.Context, roomID string, from time.Time, to time.Time) (bool, error)
	ListAvailableByDate(ctx context.Context, roomID string, from time.Time, to time.Time) ([]domain.Slot, error)
}

type SlotsService struct {
	roomsRepository     SlotsRoomsRepository
	schedulesRepository SlotsSchedulesRepository
	slotsRepository     SlotsStorage
}

func NewSlotsService(
	roomsRepository SlotsRoomsRepository,
	schedulesRepository SlotsSchedulesRepository,
	slotsRepository SlotsStorage,
) *SlotsService {
	return &SlotsService{
		roomsRepository:     roomsRepository,
		schedulesRepository: schedulesRepository,
		slotsRepository:     slotsRepository,
	}
}

func (s *SlotsService) ListAvailable(ctx context.Context, roomID string, date time.Time) ([]domain.Slot, error) {
	requestedDate := normalizeUTCDate(date)
	requestedDateEnd := requestedDate.AddDate(0, 0, 1)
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

	slots, err := generateSlotsWindow(*schedule, requestedDate, slotsGenerationWindowDays)
	if err != nil {
		return nil, err
	}

	if err := s.slotsRepository.CreateMany(ctx, slots); err != nil {
		return nil, err
	}

	return s.slotsRepository.ListAvailableByDate(ctx, roomID, queryFrom, requestedDateEnd)
}

func scheduleHasDate(schedule domain.Schedule, date time.Time) bool {
	return slices.Contains(schedule.DaysOfWeek, toScheduleWeekday(normalizeUTCDate(date).Weekday()))
}

func generateSlotsWindow(
	schedule domain.Schedule,
	from time.Time,
	days int,
) ([]domain.Slot, error) {
	startClock, err := parseClock(schedule.StartTime)
	if err != nil {
		return nil, err
	}

	endClock, err := parseClock(schedule.EndTime)
	if err != nil {
		return nil, err
	}

	baseDate := normalizeUTCDate(from)
	slots := make([]domain.Slot, 0)
	for dayOffset := 0; dayOffset < days; dayOffset++ {
		date := baseDate.AddDate(0, 0, dayOffset)
		if !slices.Contains(schedule.DaysOfWeek, toScheduleWeekday(date.Weekday())) {
			continue
		}

		slots = append(slots, generateSlotsForDate(schedule.RoomID, date, startClock, endClock)...)
	}

	return slots, nil
}

func generateSlotsForDate(roomID string, date time.Time, startClock time.Time, endClock time.Time) []domain.Slot {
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

	slots := make([]domain.Slot, 0)
	for currentStart := slotStart; currentStart.Before(dayEnd); currentStart = currentStart.Add(slotDuration) {
		currentEnd := currentStart.Add(slotDuration)
		if currentEnd.After(dayEnd) {
			break
		}

		slots = append(slots, domain.Slot{
			ID:     uuid.NewString(),
			RoomID: roomID,
			Start:  currentStart,
			End:    currentEnd,
		})
	}

	return slots
}

func parseClock(value string) (time.Time, error) {
	if parsed, err := time.Parse("15:04", value); err == nil {
		return parsed, nil
	}

	return time.Parse("3:04", value)
}

func normalizeUTCDate(value time.Time) time.Time {
	utcValue := value.UTC()
	return time.Date(utcValue.Year(), utcValue.Month(), utcValue.Day(), 0, 0, 0, 0, time.UTC)
}

func toScheduleWeekday(weekday time.Weekday) int {
	switch weekday {
	case time.Sunday:
		return 7
	default:
		return int(weekday)
	}
}
