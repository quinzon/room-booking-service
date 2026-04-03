package routes

import (
	"net/http"
	"room-booking-service/internal/transport/http/handlers"
)

func SetupAuthRoutes(mux *http.ServeMux, h *handlers.AuthHandler) {
	mux.HandleFunc("POST /register", h.Register)
	mux.HandleFunc("POST /login", h.Login)
	mux.HandleFunc("POST /dummyLogin", h.DummyLogin)
}
