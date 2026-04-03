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

type RoomsService interface {
	Create(
		ctx context.Context,
		authenticatedUser domain.AuthenticatedUser,
		name string,
		description *string,
		capacity *int,
	) (*domain.Room, error)
	List(ctx context.Context) ([]domain.Room, error)
}

type RoomsHandler struct {
	roomsService RoomsService
	logger       *slog.Logger
}

func NewRoomsHandler(roomsService RoomsService, logger *slog.Logger) *RoomsHandler {
	return &RoomsHandler{
		roomsService: roomsService,
		logger:       logger,
	}
}

func (h *RoomsHandler) Create(w http.ResponseWriter, r *http.Request) {
	authenticatedUser, ok := middleware.AuthenticatedUserFromContext(r.Context())
	if !ok {
		helpers.WriteAppError(w, h.logger, "authenticated user missing in rooms create", apperrors.ErrUnauthorized)
		return
	}

	var req dto.CreateRoomRequest
	if err := helpers.DecodeJSON(r, &req); err != nil {
		helpers.WriteAppError(w, h.logger, "decode create room request failed", err)
		return
	}

	if err := validation.Validate(req); err != nil {
		helpers.WriteAppError(w, h.logger, "validate create room request failed", err)
		return
	}

	room, err := h.roomsService.Create(r.Context(), authenticatedUser, req.Name, req.Description, req.Capacity)
	if err != nil {
		helpers.WriteAppError(w, h.logger, "create room failed", err)
		return
	}

	helpers.WriteJSON(w, http.StatusCreated, dto.NewCreateRoomResponse(*room))
}

func (h *RoomsHandler) List(w http.ResponseWriter, r *http.Request) {
	if _, ok := middleware.AuthenticatedUserFromContext(r.Context()); !ok {
		helpers.WriteAppError(w, h.logger, "authenticated user missing in rooms list", apperrors.ErrUnauthorized)
		return
	}

	rooms, err := h.roomsService.List(r.Context())
	if err != nil {
		helpers.WriteAppError(w, h.logger, "list rooms failed", err)
		return
	}

	helpers.WriteJSON(w, http.StatusOK, dto.NewListRoomsResponse(rooms))
}
