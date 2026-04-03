package middleware

import (
	"context"
	"net/http"
	"strings"

	"room-booking-service/internal/apperrors"
	"room-booking-service/internal/domain"
	"room-booking-service/internal/transport/http/helpers"
)

type TokenVerifier interface {
	Verify(tokenValue string) (*domain.AuthenticatedUser, error)
}

type contextKey string

const authenticatedUserContextKey contextKey = "authenticated_user"

func AuthMiddleware(tokenVerifier TokenVerifier) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tokenValue, err := bearerToken(r.Header.Get("Authorization"))
			if err != nil {
				helpers.WriteAppError(w, nil, "", err)
				return
			}

			authenticatedUser, err := tokenVerifier.Verify(tokenValue)
			if err != nil {
				helpers.WriteAppError(w, nil, "", err)
				return
			}

			ctx := context.WithValue(r.Context(), authenticatedUserContextKey, *authenticatedUser)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func AuthenticatedUserFromContext(ctx context.Context) (domain.AuthenticatedUser, bool) {
	authenticatedUser, ok := ctx.Value(authenticatedUserContextKey).(domain.AuthenticatedUser)
	if !ok {
		return domain.AuthenticatedUser{}, false
	}

	return authenticatedUser, true
}

func bearerToken(authorizationHeader string) (string, error) {
	scheme, tokenValue, found := strings.Cut(authorizationHeader, " ")
	if !found || !strings.EqualFold(scheme, "Bearer") || strings.TrimSpace(tokenValue) == "" {
		return "", apperrors.ErrUnauthorized
	}

	return strings.TrimSpace(tokenValue), nil
}
