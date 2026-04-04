package handlers

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"room-booking-service/internal/apperrors"
	"room-booking-service/internal/domain"
	"room-booking-service/internal/transport/http/dto"
	"room-booking-service/internal/transport/http/helpers"
	"room-booking-service/internal/transport/http/middleware"
)

type SlotsService interface {
	ListAvailable(ctx context.Context, roomID string, date time.Time) ([]domain.Slot, error)
}

type SlotsHandler struct {
	slotsService SlotsService
	logger       *slog.Logger
}

func NewSlotsHandler(slotsService SlotsService, logger *slog.Logger) *SlotsHandler {
	return &SlotsHandler{
		slotsService: slotsService,
		logger:       logger,
	}
}

func (h *SlotsHandler) List(w http.ResponseWriter, r *http.Request) {
	if _, ok := middleware.AuthenticatedUserFromContext(r.Context()); !ok {
		helpers.WriteAppError(w, h.logger, "authenticated user missing in slots list", apperrors.ErrUnauthorized)
		return
	}

	dateValue := r.URL.Query().Get("date")
	if dateValue == "" {
		helpers.WriteAppError(w, h.logger, "date query parameter missing in slots list", apperrors.ErrInvalidRequest)
		return
	}

	requestedDate, err := time.Parse(time.DateOnly, dateValue)
	if err != nil {
		helpers.WriteAppError(w, h.logger, "parse date query parameter failed in slots list", apperrors.ErrInvalidRequest)
		return
	}

	roomID := r.PathValue("roomId")
	if roomID == "" {
		helpers.WriteAppError(w, h.logger, "room id missing in slots list", apperrors.ErrInvalidRequest)
		return
	}

	slots, err := h.slotsService.ListAvailable(r.Context(), roomID, requestedDate)
	if err != nil {
		helpers.WriteAppError(w, h.logger, "list available slots failed", err)
		return
	}

	helpers.WriteJSON(w, http.StatusOK, dto.NewListSlotsResponse(slots))
}
