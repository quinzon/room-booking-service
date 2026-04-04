package routes

import (
	"net/http"

	"room-booking-service/internal/transport/http/handlers"
)

func SetupSlotsRoutes(
	mux *http.ServeMux,
	slotsHandler *handlers.SlotsHandler,
	authMiddleware func(http.Handler) http.Handler,
) {
	if slotsHandler == nil || authMiddleware == nil {
		return
	}

	mux.Handle("GET /rooms/{roomId}/slots/list", authMiddleware(http.HandlerFunc(slotsHandler.List)))
}
