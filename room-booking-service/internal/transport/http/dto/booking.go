package dto

import (
	"time"

	"room-booking-service/internal/domain"
)

type CreateBookingRequest struct {
	SlotID               string `json:"slotId" validate:"required,uuid"`
	CreateConferenceLink bool   `json:"createConferenceLink"`
}

type CreateBookingResponse struct {
	Booking BookingResponse `json:"booking"`
}

type ListBookingsResponse struct {
	Bookings []BookingResponse `json:"bookings"`
}

type ListBookingsPageResponse struct {
	Bookings   []BookingResponse  `json:"bookings"`
	Pagination PaginationResponse `json:"pagination"`
}

type BookingResponse struct {
	ID             string     `json:"id"`
	SlotID         string     `json:"slotId"`
	UserID         string     `json:"userId"`
	Status         string     `json:"status"`
	ConferenceLink *string    `json:"conferenceLink"`
	CreatedAt      *time.Time `json:"createdAt"`
}

func NewCreateBookingResponse(booking domain.Booking) CreateBookingResponse {
	return CreateBookingResponse{
		Booking: NewBookingResponse(booking),
	}
}

func NewListBookingsResponse(bookings []domain.Booking) ListBookingsResponse {
	response := make([]BookingResponse, 0, len(bookings))
	for _, booking := range bookings {
		response = append(response, NewBookingResponse(booking))
	}

	return ListBookingsResponse{Bookings: response}
}

func NewListBookingsPageResponse(bookings []domain.Booking, page int, pageSize int, total int) ListBookingsPageResponse {
	response := make([]BookingResponse, 0, len(bookings))
	for _, booking := range bookings {
		response = append(response, NewBookingResponse(booking))
	}

	return ListBookingsPageResponse{
		Bookings: response,
		Pagination: PaginationResponse{
			Page:     page,
			PageSize: pageSize,
			Total:    total,
		},
	}
}

func NewBookingResponse(booking domain.Booking) BookingResponse {
	return BookingResponse{
		ID:             booking.ID,
		SlotID:         booking.SlotID,
		UserID:         booking.UserID,
		Status:         string(booking.Status),
		ConferenceLink: booking.ConferenceLink,
		CreatedAt:      booking.CreatedAt,
	}
}
