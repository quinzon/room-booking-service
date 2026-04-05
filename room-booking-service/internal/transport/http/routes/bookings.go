package routes

import (
	"net/http"

	"room-booking-service/internal/transport/http/handlers"
)

func SetupBookingsRoutes(
	mux *http.ServeMux,
	bookingsHandler *handlers.BookingsHandler,
	authMiddleware func(http.Handler) http.Handler,
) {
	if bookingsHandler == nil || authMiddleware == nil {
		return
	}

	mux.Handle("GET /bookings/list", authMiddleware(http.HandlerFunc(bookingsHandler.List)))
	mux.Handle("GET /bookings/my", authMiddleware(http.HandlerFunc(bookingsHandler.My)))
	mux.Handle("POST /bookings/create", authMiddleware(http.HandlerFunc(bookingsHandler.Create)))
	mux.Handle("POST /bookings/{bookingId}/cancel", authMiddleware(http.HandlerFunc(bookingsHandler.Cancel)))
}
