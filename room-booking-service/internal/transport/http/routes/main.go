package routes

import (
	"net/http"
	"room-booking-service/internal/transport/http/handlers"
)

type Handlers struct {
	Auth      *handlers.AuthHandler
	Bookings  *handlers.BookingsHandler
	Rooms     *handlers.RoomsHandler
	Schedules *handlers.SchedulesHandler
	Slots     *handlers.SlotsHandler
}

type RouteMiddlewares struct {
	Auth func(http.Handler) http.Handler
}

func SetupMainRouter(
	handlers Handlers,
	routeMiddlewares RouteMiddlewares,
	middlewares ...func(http.Handler) http.Handler,
) http.Handler {
	mux := http.NewServeMux()

	SetupInfoRoutes(mux)
	SetupAuthRoutes(mux, handlers.Auth)
	SetupBookingsRoutes(mux, handlers.Bookings, routeMiddlewares.Auth)
	SetupRoomsRoutes(mux, handlers.Rooms, routeMiddlewares.Auth)
	SetupSchedulesRoutes(mux, handlers.Schedules, routeMiddlewares.Auth)
	SetupSlotsRoutes(mux, handlers.Slots, routeMiddlewares.Auth)

	var handler http.Handler = mux
	for i := len(middlewares) - 1; i >= 0; i-- {
		handler = middlewares[i](handler)
	}

	return handler
}

func SetupInfoRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /_info", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
}
