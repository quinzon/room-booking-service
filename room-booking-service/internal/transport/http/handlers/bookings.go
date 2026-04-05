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

	"github.com/google/uuid"
)

type BookingsService interface {
	Create(ctx context.Context, authenticatedUser domain.AuthenticatedUser, slotID string, createConferenceLink bool) (*domain.Booking, error)
	My(ctx context.Context, authenticatedUser domain.AuthenticatedUser) ([]domain.Booking, error)
	Cancel(ctx context.Context, authenticatedUser domain.AuthenticatedUser, bookingID string) (*domain.Booking, error)
	List(ctx context.Context, authenticatedUser domain.AuthenticatedUser, page int, pageSize int) ([]domain.Booking, int, error)
}

type BookingsHandler struct {
	bookingsService BookingsService
	logger          *slog.Logger
}

func NewBookingsHandler(bookingsService BookingsService, logger *slog.Logger) *BookingsHandler {
	return &BookingsHandler{
		bookingsService: bookingsService,
		logger:          logger,
	}
}

func (h *BookingsHandler) Create(w http.ResponseWriter, r *http.Request) {
	authenticatedUser, ok := middleware.AuthenticatedUserFromContext(r.Context())
	if !ok {
		helpers.WriteAppError(w, h.logger, "authenticated user missing in bookings create", apperrors.ErrUnauthorized)
		return
	}

	var req dto.CreateBookingRequest
	if err := helpers.DecodeJSON(r, &req); err != nil {
		helpers.WriteAppError(w, h.logger, "decode create booking request failed", err)
		return
	}

	if err := validation.Validate(req); err != nil {
		helpers.WriteAppError(w, h.logger, "validate create booking request failed", err)
		return
	}

	booking, err := h.bookingsService.Create(r.Context(), authenticatedUser, req.SlotID, req.CreateConferenceLink)
	if err != nil {
		helpers.WriteAppError(w, h.logger, "create booking failed", err)
		return
	}

	helpers.WriteJSON(w, http.StatusCreated, dto.NewCreateBookingResponse(*booking))
}

func (h *BookingsHandler) List(w http.ResponseWriter, r *http.Request) {
	authenticatedUser, ok := middleware.AuthenticatedUserFromContext(r.Context())
	if !ok {
		helpers.WriteAppError(w, h.logger, "authenticated user missing in bookings list", apperrors.ErrUnauthorized)
		return
	}

	query, err := helpers.ParsePagination(r)
	if err != nil {
		helpers.WriteAppError(w, h.logger, "invalid pagination in bookings list", err)
		return
	}

	bookings, total, err := h.bookingsService.List(r.Context(), authenticatedUser, query.Page, query.PageSize)
	if err != nil {
		helpers.WriteAppError(w, h.logger, "list bookings failed", err)
		return
	}

	helpers.WriteJSON(w, http.StatusOK, dto.NewListBookingsPageResponse(bookings, query.Page, query.PageSize, total))
}

func (h *BookingsHandler) My(w http.ResponseWriter, r *http.Request) {
	authenticatedUser, ok := middleware.AuthenticatedUserFromContext(r.Context())
	if !ok {
		helpers.WriteAppError(w, h.logger, "authenticated user missing in bookings my", apperrors.ErrUnauthorized)
		return
	}

	bookings, err := h.bookingsService.My(r.Context(), authenticatedUser)
	if err != nil {
		helpers.WriteAppError(w, h.logger, "list user bookings failed", err)
		return
	}

	helpers.WriteJSON(w, http.StatusOK, dto.NewListBookingsResponse(bookings))
}

func (h *BookingsHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	authenticatedUser, ok := middleware.AuthenticatedUserFromContext(r.Context())
	if !ok {
		helpers.WriteAppError(w, h.logger, "authenticated user missing in bookings cancel", apperrors.ErrUnauthorized)
		return
	}

	bookingID := r.PathValue("bookingId")
	if bookingID == "" {
		helpers.WriteAppError(w, h.logger, "booking id missing in bookings cancel", apperrors.ErrInvalidRequest)
		return
	}

	if _, err := uuid.Parse(bookingID); err != nil {
		helpers.WriteAppError(w, h.logger, "invalid booking id in bookings cancel", apperrors.ErrInvalidRequest)
		return
	}

	booking, err := h.bookingsService.Cancel(r.Context(), authenticatedUser, bookingID)
	if err != nil {
		helpers.WriteAppError(w, h.logger, "cancel booking failed", err)
		return
	}

	helpers.WriteJSON(w, http.StatusOK, dto.NewCreateBookingResponse(*booking))
}
