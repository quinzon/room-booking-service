package apperrors

import "errors"

var (
	ErrInvalidRequest        = errors.New("invalid request")
	ErrUnauthorized          = errors.New("unauthorized")
	ErrForbidden             = errors.New("forbidden")
	ErrInvalidCredentials    = errors.New("invalid credentials")
	ErrEmailAlreadyExists    = errors.New("email already exists")
	ErrUserNotFound          = errors.New("user not found")
	ErrRoomNotFound          = errors.New("room not found")
	ErrSlotNotFound          = errors.New("slot not found")
	ErrSlotAlreadyBooked     = errors.New("slot already booked")
	ErrScheduleExists        = errors.New("schedule exists")
	ErrBookingNotFound       = errors.New("booking not found")
	ErrCancelAnotherUsers    = errors.New("cannot cancel another user's booking")
	ErrConferenceUnavailable = errors.New("conference service unavailable")
)
