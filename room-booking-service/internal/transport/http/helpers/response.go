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
	ErrorCodeInternalError  ErrorCode = "INTERNAL_ERROR"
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
	case errors.Is(err, apperrors.ErrEmailAlreadyExists):
		WriteError(w, http.StatusBadRequest, ErrorCodeInvalidRequest, "invalid request")
	case errors.Is(err, apperrors.ErrInvalidCredentials):
		WriteError(w, http.StatusUnauthorized, ErrorCodeInvalidRequest, "invalid request")
	case errors.Is(err, apperrors.ErrUnauthorized):
		WriteError(w, http.StatusUnauthorized, ErrorCodeUnauthorized, "unauthorized")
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
