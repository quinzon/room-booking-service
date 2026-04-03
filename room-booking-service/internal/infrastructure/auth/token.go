package auth

import (
	"fmt"
	"time"

	"room-booking-service/internal/apperrors"
	"room-booking-service/internal/domain"

	"github.com/golang-jwt/jwt/v5"
)

type JWTTokenIssuer struct {
	secret []byte
	ttl    time.Duration
}

type claims struct {
	UserID string `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

func NewJWTTokenIssuer(secret string, ttl time.Duration) *JWTTokenIssuer {
	return &JWTTokenIssuer{
		secret: []byte(secret),
		ttl:    ttl,
	}
}

func (i *JWTTokenIssuer) Issue(user domain.User) (*domain.AccessToken, error) {
	now := time.Now().UTC()

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims{
		UserID: user.ID,
		Role:   user.Role.String(),
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   user.ID,
			ExpiresAt: jwt.NewNumericDate(now.Add(i.ttl)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	})

	value, err := token.SignedString(i.secret)
	if err != nil {
		return nil, fmt.Errorf("sign jwt: %w", err)
	}

	return &domain.AccessToken{Value: value}, nil
}

func (i *JWTTokenIssuer) Verify(tokenValue string) (*domain.AuthenticatedUser, error) {
	token, err := jwt.ParseWithClaims(tokenValue, &claims{}, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, apperrors.ErrUnauthorized
		}

		return i.secret, nil
	})
	if err != nil {
		return nil, fmt.Errorf("%w: %v", apperrors.ErrUnauthorized, err)
	}

	tokenClaims, ok := token.Claims.(*claims)
	if !ok || !token.Valid {
		return nil, apperrors.ErrUnauthorized
	}

	role := domain.UserRole(tokenClaims.Role)
	if tokenClaims.UserID == "" || !isValidRole(role) {
		return nil, apperrors.ErrUnauthorized
	}

	return &domain.AuthenticatedUser{
		UserID: tokenClaims.UserID,
		Role:   role,
	}, nil
}

func isValidRole(role domain.UserRole) bool {
	return role == domain.UserRoleAdmin || role == domain.UserRoleUser
}
