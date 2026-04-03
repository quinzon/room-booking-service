package dto

import (
	"time"

	"room-booking-service/internal/domain"
)

type RegisterRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
	Role     string `json:"role" validate:"required,oneof=admin user"`
}

type RegisterResponse struct {
	User UserResponse `json:"user"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type DummyLoginRequest struct {
	Role string `json:"role" validate:"required,oneof=admin user"`
}

type TokenResponse struct {
	Token string `json:"token"`
}

type UserResponse struct {
	ID        string     `json:"id"`
	Email     string     `json:"email"`
	Role      string     `json:"role"`
	CreatedAt *time.Time `json:"createdAt"`
}

func NewRegisterResponse(user domain.User) RegisterResponse {
	return RegisterResponse{
		User: NewUserResponse(user),
	}
}

func NewTokenResponse(token domain.AccessToken) TokenResponse {
	return TokenResponse{
		Token: token.Value,
	}
}

func NewUserResponse(user domain.User) UserResponse {
	return UserResponse{
		ID:        user.ID,
		Email:     user.Email,
		Role:      user.Role.String(),
		CreatedAt: user.CreatedAt,
	}
}
