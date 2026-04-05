package domain

import "time"

type BookingStatus string

const (
	BookingStatusActive    BookingStatus = "active"
	BookingStatusCancelled BookingStatus = "cancelled"
)

type Booking struct {
	ID             string
	SlotID         string
	UserID         string
	Status         BookingStatus
	ConferenceLink *string
	CreatedAt      *time.Time
}
