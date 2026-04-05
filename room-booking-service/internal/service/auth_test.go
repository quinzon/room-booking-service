package service

import (
	"context"
	"testing"

	"room-booking-service/internal/apperrors"
	"room-booking-service/internal/domain"
	servicemocks "room-booking-service/internal/service/mocks"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestAuthService_Register(t *testing.T) {
	tests := []struct {
		name     string
		email    string
		password string
		role     string
		setup    func(t *testing.T, deps authServiceTestDeps)
		assert   func(t *testing.T, user *domain.User, err error)
	}{
		{
			name:     "success sanitizes password hash",
			email:    "user@example.com",
			password: "secret",
			role:     domain.UserRoleUser.String(),
			setup: func(t *testing.T, deps authServiceTestDeps) {
				t.Helper()

				const passwordHash = "hashed-password"

				deps.passwordHasher.EXPECT().Hash("secret").Return(passwordHash, nil)
				deps.usersRepo.EXPECT().
					Create(mock.Anything, mock.Anything).
					Run(func(ctx context.Context, user domain.User) {
						assert.Equal(t, "user@example.com", user.Email)
						assert.Equal(t, passwordHash, user.PasswordHash)
						assert.Equal(t, domain.UserRoleUser, user.Role)
						assert.NotEmpty(t, user.ID)
						assert.NotNil(t, user.CreatedAt)
					}).
					Return(&domain.User{
						ID:           "generated-id",
						Email:        "user@example.com",
						PasswordHash: passwordHash,
						Role:         domain.UserRoleUser,
					}, nil)
			},
			assert: func(t *testing.T, user *domain.User, err error) {
				t.Helper()

				require.NoError(t, err)
				require.NotNil(t, user)
				assert.Equal(t, "generated-id", user.ID)
				assert.Equal(t, "user@example.com", user.Email)
				assert.Equal(t, domain.UserRoleUser, user.Role)
				assert.Empty(t, user.PasswordHash)
			},
		},
		{
			name:     "returns email already exists",
			email:    "user@example.com",
			password: "secret",
			role:     domain.UserRoleUser.String(),
			setup: func(t *testing.T, deps authServiceTestDeps) {
				t.Helper()

				deps.passwordHasher.EXPECT().Hash("secret").Return("hashed-password", nil)
				deps.usersRepo.EXPECT().
					Create(mock.Anything, mock.Anything).
					Return(nil, apperrors.ErrEmailAlreadyExists)
			},
			assert: func(t *testing.T, user *domain.User, err error) {
				t.Helper()

				require.Nil(t, user)
				require.ErrorIs(t, err, apperrors.ErrEmailAlreadyExists)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			deps := newAuthServiceTestDeps(t)
			if tt.setup != nil {
				tt.setup(t, deps)
			}

			user, err := deps.service.Register(context.Background(), tt.email, tt.password, tt.role)
			tt.assert(t, user, err)
		})
	}
}

func TestAuthService_Login(t *testing.T) {
	tests := []struct {
		name   string
		email  string
		pass   string
		setup  func(t *testing.T, deps authServiceTestDeps)
		assert func(t *testing.T, token *domain.AccessToken, err error)
	}{
		{
			name:  "maps user not found to invalid credentials",
			email: "user@example.com",
			pass:  "secret",
			setup: func(t *testing.T, deps authServiceTestDeps) {
				t.Helper()

				deps.usersRepo.EXPECT().
					GetByEmail(mock.Anything, "user@example.com").
					Return(nil, apperrors.ErrUserNotFound)
			},
			assert: func(t *testing.T, token *domain.AccessToken, err error) {
				t.Helper()

				require.Nil(t, token)
				require.ErrorIs(t, err, apperrors.ErrInvalidCredentials)
			},
		},
		{
			name:  "returns invalid credentials when password does not match",
			email: "user@example.com",
			pass:  "secret",
			setup: func(t *testing.T, deps authServiceTestDeps) {
				t.Helper()

				user := &domain.User{
					ID:           "user-id",
					Email:        "user@example.com",
					PasswordHash: "hashed-password",
					Role:         domain.UserRoleUser,
				}

				deps.usersRepo.EXPECT().
					GetByEmail(mock.Anything, "user@example.com").
					Return(user, nil)
				deps.passwordHasher.EXPECT().
					Verify("secret", "hashed-password").
					Return(false, nil)
			},
			assert: func(t *testing.T, token *domain.AccessToken, err error) {
				t.Helper()

				require.Nil(t, token)
				require.ErrorIs(t, err, apperrors.ErrInvalidCredentials)
			},
		},
		{
			name:  "issues token on successful login",
			email: "user@example.com",
			pass:  "secret",
			setup: func(t *testing.T, deps authServiceTestDeps) {
				t.Helper()

				user := &domain.User{
					ID:           "user-id",
					Email:        "user@example.com",
					PasswordHash: "hashed-password",
					Role:         domain.UserRoleUser,
				}

				deps.usersRepo.EXPECT().
					GetByEmail(mock.Anything, "user@example.com").
					Return(user, nil)
				deps.passwordHasher.EXPECT().
					Verify("secret", "hashed-password").
					Return(true, nil)
				deps.tokenIssuer.EXPECT().
					Issue(*user).
					Return(&domain.AccessToken{Value: "jwt-token"}, nil)
			},
			assert: func(t *testing.T, token *domain.AccessToken, err error) {
				t.Helper()

				require.NoError(t, err)
				require.NotNil(t, token)
				assert.Equal(t, "jwt-token", token.Value)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			deps := newAuthServiceTestDeps(t)
			if tt.setup != nil {
				tt.setup(t, deps)
			}

			token, err := deps.service.Login(context.Background(), tt.email, tt.pass)
			tt.assert(t, token, err)
		})
	}
}

func TestAuthService_DummyLogin(t *testing.T) {
	tests := []struct {
		name   string
		role   string
		setup  func(t *testing.T, deps authServiceTestDeps)
		assert func(t *testing.T, token *domain.AccessToken, err error)
	}{
		{
			name: "returns invalid request for unsupported role",
			role: "manager",
			assert: func(t *testing.T, token *domain.AccessToken, err error) {
				t.Helper()

				require.Nil(t, token)
				require.ErrorIs(t, err, apperrors.ErrInvalidRequest)
			},
		},
		{
			name: "issues admin token",
			role: domain.UserRoleAdmin.String(),
			setup: func(t *testing.T, deps authServiceTestDeps) {
				t.Helper()

				user, err := dummyUser(domain.UserRoleAdmin.String())
				require.NoError(t, err)

				deps.usersRepo.EXPECT().Upsert(mock.Anything, *user).Return(nil)
				deps.tokenIssuer.EXPECT().
					Issue(*user).
					Return(&domain.AccessToken{Value: "dummy-token"}, nil)
			},
			assert: func(t *testing.T, token *domain.AccessToken, err error) {
				t.Helper()

				require.NoError(t, err)
				require.NotNil(t, token)
				assert.Equal(t, "dummy-token", token.Value)
			},
		},
		{
			name: "issues user token",
			role: domain.UserRoleUser.String(),
			setup: func(t *testing.T, deps authServiceTestDeps) {
				t.Helper()

				user, err := dummyUser(domain.UserRoleUser.String())
				require.NoError(t, err)

				deps.usersRepo.EXPECT().Upsert(mock.Anything, *user).Return(nil)
				deps.tokenIssuer.EXPECT().
					Issue(*user).
					Return(&domain.AccessToken{Value: "dummy-token"}, nil)
			},
			assert: func(t *testing.T, token *domain.AccessToken, err error) {
				t.Helper()

				require.NoError(t, err)
				require.NotNil(t, token)
				assert.Equal(t, "dummy-token", token.Value)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			deps := newAuthServiceTestDeps(t)
			if tt.setup != nil {
				tt.setup(t, deps)
			}

			token, err := deps.service.DummyLogin(context.Background(), tt.role)
			tt.assert(t, token, err)
		})
	}
}

type authServiceTestDeps struct {
	service        *AuthService
	usersRepo      *servicemocks.MockAuthUsersRepository
	passwordHasher *servicemocks.MockPasswordHasher
	tokenIssuer    *servicemocks.MockTokenIssuer
}

func newAuthServiceTestDeps(t *testing.T) authServiceTestDeps {
	t.Helper()

	usersRepo := servicemocks.NewMockAuthUsersRepository(t)
	passwordHasher := servicemocks.NewMockPasswordHasher(t)
	tokenIssuer := servicemocks.NewMockTokenIssuer(t)

	return authServiceTestDeps{
		service:        NewAuthService(usersRepo, passwordHasher, tokenIssuer),
		usersRepo:      usersRepo,
		passwordHasher: passwordHasher,
		tokenIssuer:    tokenIssuer,
	}
}
