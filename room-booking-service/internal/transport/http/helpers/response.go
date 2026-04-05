package helpers

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"room-booking-service/internal/apperrors"
)

type ErrorCode string

const (
	ErrorCodeInvalidRequest ErrorCode = "INVALID_REQUEST"
	ErrorCodeUnauthorized   ErrorCode = "UNAUTHORIZED"
	ErrorCodeForbidden      ErrorCode = "FORBIDDEN"
	ErrorCodeInternalError  ErrorCode = "INTERNAL_ERROR"

	ErrorCodeRoomNotFound    ErrorCode = "ROOM_NOT_FOUND"
	ErrorCodeSlotNotFound    ErrorCode = "SLOT_NOT_FOUND"
	ErrorCodeSlotBooked      ErrorCode = "SLOT_ALREADY_BOOKED"
	ErrorCodeScheduleExists  ErrorCode = "SCHEDULE_EXISTS"
	ErrorCodeBookingNotFound ErrorCode = "BOOKING_NOT_FOUND"
)

type ErrorResponse struct {
	Error ErrorObject `json:"error"`
}

type ErrorObject struct {
	Code    ErrorCode `json:"code"`
	Message string    `json:"message"`
}

func WriteAppError(w http.ResponseWriter, logger *slog.Logger, messageLog string, err error, attrs ...any) {
	switch {
	case errors.Is(err, apperrors.ErrInvalidRequest):
		WriteError(w, http.StatusBadRequest, ErrorCodeInvalidRequest, "invalid request")
	case errors.Is(err, apperrors.ErrInvalidCredentials):
		WriteError(w, http.StatusUnauthorized, ErrorCodeUnauthorized, "invalid credentials")
	case errors.Is(err, apperrors.ErrUnauthorized):
		WriteError(w, http.StatusUnauthorized, ErrorCodeUnauthorized, "unauthorized")
	case errors.Is(err, apperrors.ErrForbidden):
		WriteError(w, http.StatusForbidden, ErrorCodeForbidden, "forbidden")

	case errors.Is(err, apperrors.ErrEmailAlreadyExists):
		WriteError(w, http.StatusBadRequest, ErrorCodeInvalidRequest, "email already exists")
	case errors.Is(err, apperrors.ErrRoomNotFound):
		WriteError(w, http.StatusNotFound, ErrorCodeRoomNotFound, "room not found")
	case errors.Is(err, apperrors.ErrSlotNotFound):
		WriteError(w, http.StatusNotFound, ErrorCodeSlotNotFound, "slot not found")
	case errors.Is(err, apperrors.ErrSlotAlreadyBooked):
		WriteError(w, http.StatusConflict, ErrorCodeSlotBooked, "slot is already booked")
	case errors.Is(err, apperrors.ErrScheduleExists):
		WriteError(w, http.StatusConflict, ErrorCodeScheduleExists, "schedule for this room already exists and cannot be changed")
	case errors.Is(err, apperrors.ErrBookingNotFound):
		WriteError(w, http.StatusNotFound, ErrorCodeBookingNotFound, "booking not found")
	case errors.Is(err, apperrors.ErrCancelAnotherUsers):
		WriteError(w, http.StatusForbidden, ErrorCodeForbidden, "cannot cancel another user's booking")
	case errors.Is(err, apperrors.ErrConferenceUnavailable):
		WriteError(w, http.StatusServiceUnavailable, ErrorCodeInternalError, "conference service unavailable")

	default:
		if logger != nil {
			logAttrs := append(attrs, "err", err)
			logger.Error(messageLog, logAttrs...)
		}

		WriteError(w, http.StatusInternalServerError, ErrorCodeInternalError, "internal server error")
	}
}

func WriteError(w http.ResponseWriter, status int, code ErrorCode, message string) {
	WriteJSON(w, status, ErrorResponse{
		Error: ErrorObject{
			Code:    code,
			Message: message,
		},
	})
}

func WriteJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if payload == nil {
		return
	}

	_ = json.NewEncoder(w).Encode(payload)
}
