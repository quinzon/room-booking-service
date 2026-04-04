package routes

import (
	"net/http"

	"room-booking-service/internal/transport/http/handlers"
)

func SetupRoomsRoutes(
	mux *http.ServeMux,
	roomsHandler *handlers.RoomsHandler,
	authMiddleware func(http.Handler) http.Handler,
) {
	if roomsHandler == nil || authMiddleware == nil {
		return
	}

	mux.Handle("GET /rooms/list", authMiddleware(http.HandlerFunc(roomsHandler.List)))
	mux.Handle("POST /rooms/create", authMiddleware(http.HandlerFunc(roomsHandler.Create)))
}
