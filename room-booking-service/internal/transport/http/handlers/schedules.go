package handlers

import (
	"context"
	"log/slog"
	"net/http"

	"room-booking-service/internal/apperrors"
	"room-booking-service/internal/domain"
	"room-booking-service/internal/transport/http/dto"
	"room-booking-service/internal/transport/http/helpers"
	"room-booking-service/internal/transport/http/middleware"
	"room-booking-service/internal/transport/http/validation"
)

type SchedulesService interface {
	Create(
		ctx context.Context,
		authenticatedUser domain.AuthenticatedUser,
		id string,
		roomID string,
		daysOfWeek []int,
		startTime string,
		endTime string,
	) (*domain.Schedule, error)
}

type SchedulesHandler struct {
	schedulesService SchedulesService
	logger           *slog.Logger
}

func NewSchedulesHandler(schedulesService SchedulesService, logger *slog.Logger) *SchedulesHandler {
	return &SchedulesHandler{
		schedulesService: schedulesService,
		logger:           logger,
	}
}

func (h *SchedulesHandler) Create(w http.ResponseWriter, r *http.Request) {
	authenticatedUser, ok := middleware.AuthenticatedUserFromContext(r.Context())
	if !ok {
		helpers.WriteAppError(w, h.logger, "authenticated user missing in create schedule", apperrors.ErrUnauthorized)
		return
	}

	var req dto.CreateScheduleRequest
	if err := helpers.DecodeJSON(r, &req); err != nil {
		helpers.WriteAppError(w, h.logger, "decode create schedule request failed", err)
		return
	}

	if err := validation.Validate(req); err != nil {
		helpers.WriteAppError(w, h.logger, "validate create schedule request failed", err)
		return
	}

	roomID := r.PathValue("roomId")
	if roomID == "" || roomID != req.RoomID {
		helpers.WriteAppError(w, h.logger, "room id mismatch in create schedule", apperrors.ErrInvalidRequest)
		return
	}

	schedule, err := h.schedulesService.Create(
		r.Context(),
		authenticatedUser,
		req.ID,
		roomID,
		req.DaysOfWeek,
		req.StartTime,
		req.EndTime,
	)
	if err != nil {
		helpers.WriteAppError(w, h.logger, "create schedule failed", err)
		return
	}

	helpers.WriteJSON(w, http.StatusCreated, dto.NewCreateScheduleResponse(*schedule))
}
