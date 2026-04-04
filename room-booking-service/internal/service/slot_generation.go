package service

import (
	"slices"
	"time"

	"room-booking-service/internal/domain"

	"github.com/google/uuid"
)

const (
	slotDuration              = 30 * time.Minute
	slotsGenerationWindowDays = 7
)

func scheduleHasDate(schedule domain.Schedule, date time.Time) bool {
	return slices.Contains(schedule.DaysOfWeek, toScheduleWeekday(normalizeUTCDate(date).Weekday()))
}

func generateSlotsWindow(
	schedule domain.Schedule,
	from time.Time,
	days int,
	skipDates []time.Time,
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

		if slices.ContainsFunc(skipDates, func(skipDate time.Time) bool {
			return dateKey(skipDate) == dateKey(date)
		}) {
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

func dateKey(value time.Time) string {
	return normalizeUTCDate(value).Format(time.DateOnly)
}

func toScheduleWeekday(weekday time.Weekday) int {
	switch weekday {
	case time.Sunday:
		return 7
	default:
		return int(weekday)
	}
}
