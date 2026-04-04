package routes

import (
	"net/http"

	"room-booking-service/internal/transport/http/handlers"
)

func SetupSchedulesRoutes(
	mux *http.ServeMux,
	schedulesHandler *handlers.SchedulesHandler,
	authMiddleware func(http.Handler) http.Handler,
) {
	if schedulesHandler == nil || authMiddleware == nil {
		return
	}

	mux.Handle("POST /rooms/{roomId}/schedule/create", authMiddleware(http.HandlerFunc(schedulesHandler.Create)))
}
