package routes

import (
	"net/http"
	"room-booking-service/internal/transport/http/handlers"
)

type Handlers struct {
	Auth *handlers.AuthHandler
}

func SetupMainRouter(handlers Handlers, middlewares ...func(http.Handler) http.Handler) http.Handler {
	mux := http.NewServeMux()

	SetupInfoRoutes(mux)
	SetupAuthRoutes(mux, handlers.Auth)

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
