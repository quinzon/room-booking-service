//go:build e2e

package utils

import (
	"fmt"
	"time"
)

func UniqueRoomName(prefix string) string {
	return fmt.Sprintf("%s-%d", prefix, time.Now().UTC().UnixNano())
}

func TomorrowUTC() time.Time {
	return NormalizeUTCDate(time.Now().UTC()).AddDate(0, 0, 1)
}

func NormalizeUTCDate(value time.Time) time.Time {
	utcValue := value.UTC()
	return time.Date(utcValue.Year(), utcValue.Month(), utcValue.Day(), 0, 0, 0, 0, time.UTC)
}

func ScheduleWeekday(date time.Time) int {
	weekday := date.UTC().Weekday()
	if weekday == time.Sunday {
		return 7
	}

	return int(weekday)
}
