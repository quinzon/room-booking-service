package handlers

import (
	"context"
	"log/slog"
	"net/http"

	"room-booking-service/internal/domain"
	"room-booking-service/internal/transport/http/dto"
	"room-booking-service/internal/transport/http/helpers"
	"room-booking-service/internal/transport/http/validation"
)

type AuthService interface {
	Register(ctx context.Context, email, password, role string) (*domain.User, error)
	Login(ctx context.Context, email, password string) (*domain.AccessToken, error)
	DummyLogin(ctx context.Context, role string) (*domain.AccessToken, error)
}

type AuthHandler struct {
	authService AuthService
	logger      *slog.Logger
}

func NewAuthHandler(authService AuthService, logger *slog.Logger) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		logger:      logger,
	}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req dto.RegisterRequest
	if err := helpers.DecodeJSON(r, &req); err != nil {
		helpers.WriteAppError(w, h.logger, "decode register request failed", err)
		return
	}

	if err := validation.Validate(req); err != nil {
		helpers.WriteAppError(w, h.logger, "validate register request failed", err)
		return
	}

	user, err := h.authService.Register(r.Context(), req.Email, req.Password, req.Role)
	if err != nil {
		helpers.WriteAppError(w, h.logger, "register user failed", err)
		return
	}

	helpers.WriteJSON(w, http.StatusCreated, dto.NewRegisterResponse(*user))
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req dto.LoginRequest
	if err := helpers.DecodeJSON(r, &req); err != nil {
		helpers.WriteAppError(w, h.logger, "decode login request failed", err)
		return
	}

	if err := validation.Validate(req); err != nil {
		helpers.WriteAppError(w, h.logger, "validate login request failed", err)
		return
	}

	token, err := h.authService.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		helpers.WriteAppError(w, h.logger, "login failed", err)
		return
	}

	helpers.WriteJSON(w, http.StatusOK, dto.NewTokenResponse(*token))
}

func (h *AuthHandler) DummyLogin(w http.ResponseWriter, r *http.Request) {
	var req dto.DummyLoginRequest
	if err := helpers.DecodeJSON(r, &req); err != nil {
		helpers.WriteAppError(w, h.logger, "decode dummy login request failed", err)
		return
	}

	if err := validation.Validate(req); err != nil {
		helpers.WriteAppError(w, h.logger, "validate dummy login request failed", err)
		return
	}

	token, err := h.authService.DummyLogin(r.Context(), req.Role)
	if err != nil {
		helpers.WriteAppError(w, h.logger, "dummy login failed", err)
		return
	}

	helpers.WriteJSON(w, http.StatusOK, dto.NewTokenResponse(*token))
}
