package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"room-booking-service/internal/apperrors"
	"room-booking-service/internal/domain"

	"github.com/google/uuid"
)

type AuthUsersRepository interface {
	Create(ctx context.Context, user domain.User) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	Upsert(ctx context.Context, user domain.User) error
}

type PasswordHasher interface {
	Hash(password string) (string, error)
	Verify(password, hash string) (bool, error)
}

type TokenIssuer interface {
	Issue(user domain.User) (*domain.AccessToken, error)
}

type AuthService struct {
	usersRepo      AuthUsersRepository
	passwordHasher PasswordHasher
	tokenIssuer    TokenIssuer
}

const (
	dummyAdminUserID = "11111111-1111-1111-1111-111111111111"
	dummyUserUserID  = "22222222-2222-2222-2222-222222222222"
	dummyAdminEmail  = "dummy-admin@room-booking.local"
	dummyUserEmail   = "dummy-user@room-booking.local"
)

func NewAuthService(
	usersRepo AuthUsersRepository,
	passwordHasher PasswordHasher,
	tokenIssuer TokenIssuer,
) *AuthService {
	return &AuthService{
		usersRepo:      usersRepo,
		passwordHasher: passwordHasher,
		tokenIssuer:    tokenIssuer,
	}
}

func (s *AuthService) Register(ctx context.Context, email, password, role string) (*domain.User, error) {
	passwordHash, err := s.passwordHasher.Hash(password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	createdAt := time.Now().UTC()

	user := domain.User{
		ID:           uuid.NewString(),
		Email:        email,
		PasswordHash: passwordHash,
		Role:         domain.UserRole(role),
		CreatedAt:    &createdAt,
	}

	createdUser, err := s.usersRepo.Create(ctx, user)
	if err != nil {
		if errors.Is(err, apperrors.ErrEmailAlreadyExists) {
			return nil, err
		}

		return nil, fmt.Errorf("register user: %w", err)
	}

	return sanitizeUser(createdUser), nil
}

func (s *AuthService) Login(ctx context.Context, email, password string) (*domain.AccessToken, error) {
	user, err := s.usersRepo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, apperrors.ErrUserNotFound) {
			return nil, apperrors.ErrInvalidCredentials
		}

		return nil, fmt.Errorf("find user for login: %w", err)
	}

	ok, err := s.passwordHasher.Verify(password, user.PasswordHash)
	if err != nil {
		return nil, fmt.Errorf("verify password: %w", err)
	}

	if !ok {
		return nil, apperrors.ErrInvalidCredentials
	}

	token, err := s.tokenIssuer.Issue(*user)
	if err != nil {
		return nil, fmt.Errorf("issue token: %w", err)
	}

	return token, nil
}

func (s *AuthService) DummyLogin(ctx context.Context, role string) (*domain.AccessToken, error) {
	user, err := dummyUser(role)
	if err != nil {
		return nil, err
	}

	if err := s.usersRepo.Upsert(ctx, *user); err != nil {
		return nil, fmt.Errorf("upsert dummy user: %w", err)
	}

	token, err := s.tokenIssuer.Issue(*user)
	if err != nil {
		return nil, fmt.Errorf("issue dummy token: %w", err)
	}

	return token, nil
}

func sanitizeUser(user *domain.User) *domain.User {
	if user == nil {
		return nil
	}

	sanitizedUser := *user
	sanitizedUser.PasswordHash = ""

	return &sanitizedUser
}

func dummyUser(role string) (*domain.User, error) {
	switch domain.UserRole(role) {
	case domain.UserRoleAdmin:
		return &domain.User{
			ID:    dummyAdminUserID,
			Email: dummyAdminEmail,
			Role:  domain.UserRoleAdmin,
		}, nil
	case domain.UserRoleUser:
		return &domain.User{
			ID:    dummyUserUserID,
			Email: dummyUserEmail,
			Role:  domain.UserRoleUser,
		}, nil
	default:
		return nil, apperrors.ErrInvalidRequest
	}
}
