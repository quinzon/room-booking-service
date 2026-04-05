package service

import (
	"context"
	"errors"
	"testing"

	"room-booking-service/internal/apperrors"
	"room-booking-service/internal/domain"
	servicemocks "room-booking-service/internal/service/mocks"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestRoomsService_Create(t *testing.T) {
	description := "Small meeting room"
	capacity := 6

	tests := []struct {
		name              string
		authenticatedUser domain.AuthenticatedUser
		nameArg           string
		descriptionArg    *string
		capacityArg       *int
		setup             func(t *testing.T, deps roomsServiceTestDeps)
		assert            func(t *testing.T, room *domain.Room, err error)
	}{
		{
			name: "forbidden for non admin",
			authenticatedUser: domain.AuthenticatedUser{
				UserID: "user-id",
				Role:   domain.UserRoleUser,
			},
			nameArg:        "Room A",
			descriptionArg: &description,
			capacityArg:    &capacity,
			assert: func(t *testing.T, room *domain.Room, err error) {
				t.Helper()

				require.Nil(t, room)
				require.ErrorIs(t, err, apperrors.ErrForbidden)
			},
		},
		{
			name: "creates room for admin",
			authenticatedUser: domain.AuthenticatedUser{
				UserID: "admin-id",
				Role:   domain.UserRoleAdmin,
			},
			nameArg:        "Room A",
			descriptionArg: &description,
			capacityArg:    &capacity,
			setup: func(t *testing.T, deps roomsServiceTestDeps) {
				t.Helper()

				deps.roomsRepository.EXPECT().
					Create(mock.Anything, mock.Anything).
					Run(func(ctx context.Context, room domain.Room) {
						assert.NotEmpty(t, room.ID)
						assert.Equal(t, "Room A", room.Name)
						require.NotNil(t, room.Description)
						require.NotNil(t, room.Capacity)
						assert.Equal(t, description, *room.Description)
						assert.Equal(t, capacity, *room.Capacity)
						assert.NotNil(t, room.CreatedAt)
					}).
					Return(&domain.Room{
						ID:          "room-id",
						Name:        "Room A",
						Description: &description,
						Capacity:    &capacity,
					}, nil)
			},
			assert: func(t *testing.T, room *domain.Room, err error) {
				t.Helper()

				require.NoError(t, err)
				require.NotNil(t, room)
				assert.Equal(t, "room-id", room.ID)
				assert.Equal(t, "Room A", room.Name)
				assert.Equal(t, description, *room.Description)
				assert.Equal(t, capacity, *room.Capacity)
			},
		},
		{
			name: "propagates repository error",
			authenticatedUser: domain.AuthenticatedUser{
				UserID: "admin-id",
				Role:   domain.UserRoleAdmin,
			},
			nameArg: "Room A",
			setup: func(t *testing.T, deps roomsServiceTestDeps) {
				t.Helper()

				deps.roomsRepository.EXPECT().
					Create(mock.Anything, mock.Anything).
					Return(nil, errors.New("db error"))
			},
			assert: func(t *testing.T, room *domain.Room, err error) {
				t.Helper()

				require.Nil(t, room)
				require.EqualError(t, err, "db error")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			deps := newRoomsServiceTestDeps(t)
			if tt.setup != nil {
				tt.setup(t, deps)
			}

			room, err := deps.service.Create(
				context.Background(),
				tt.authenticatedUser,
				tt.nameArg,
				tt.descriptionArg,
				tt.capacityArg,
			)

			tt.assert(t, room, err)
		})
	}
}

func TestRoomsService_List(t *testing.T) {
	tests := []struct {
		name   string
		setup  func(t *testing.T, deps roomsServiceTestDeps)
		assert func(t *testing.T, rooms []domain.Room, err error)
	}{
		{
			name: "returns rooms",
			setup: func(t *testing.T, deps roomsServiceTestDeps) {
				t.Helper()

				deps.roomsRepository.EXPECT().
					List(mock.Anything).
					Return([]domain.Room{{ID: "room-id", Name: "Room A"}}, nil)
			},
			assert: func(t *testing.T, rooms []domain.Room, err error) {
				t.Helper()

				require.NoError(t, err)
				require.Len(t, rooms, 1)
				assert.Equal(t, "room-id", rooms[0].ID)
				assert.Equal(t, "Room A", rooms[0].Name)
			},
		},
		{
			name: "propagates repository error",
			setup: func(t *testing.T, deps roomsServiceTestDeps) {
				t.Helper()

				deps.roomsRepository.EXPECT().
					List(mock.Anything).
					Return(nil, errors.New("db error"))
			},
			assert: func(t *testing.T, rooms []domain.Room, err error) {
				t.Helper()

				require.Nil(t, rooms)
				require.EqualError(t, err, "db error")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			deps := newRoomsServiceTestDeps(t)
			if tt.setup != nil {
				tt.setup(t, deps)
			}

			rooms, err := deps.service.List(context.Background())
			tt.assert(t, rooms, err)
		})
	}
}

type roomsServiceTestDeps struct {
	service         *RoomsService
	roomsRepository *servicemocks.MockRoomsRepository
}

func newRoomsServiceTestDeps(t *testing.T) roomsServiceTestDeps {
	t.Helper()

	roomsRepository := servicemocks.NewMockRoomsRepository(t)

	return roomsServiceTestDeps{
		service:         NewRoomsService(roomsRepository),
		roomsRepository: roomsRepository,
	}
}
