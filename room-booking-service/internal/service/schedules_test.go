package service

import (
	"context"
	"errors"
	"testing"

	"room-booking-service/internal/apperrors"
	"room-booking-service/internal/domain"
	servicemocks "room-booking-service/internal/service/mocks"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestSchedulesService_Create(t *testing.T) {
	tests := []struct {
		name              string
		authenticatedUser domain.AuthenticatedUser
		id                string
		roomID            string
		daysOfWeek        []int
		startTime         string
		endTime           string
		setup             func(t *testing.T, deps schedulesServiceTestDeps)
		assert            func(t *testing.T, schedule *domain.Schedule, err error)
	}{
		{
			name: "forbidden for non admin",
			authenticatedUser: domain.AuthenticatedUser{
				UserID: "user-id",
				Role:   domain.UserRoleUser,
			},
			roomID:     "room-id",
			daysOfWeek: []int{1, 3, 5},
			startTime:  "09:00",
			endTime:    "10:00",
			assert: func(t *testing.T, schedule *domain.Schedule, err error) {
				t.Helper()

				require.Nil(t, schedule)
				require.ErrorIs(t, err, apperrors.ErrForbidden)
			},
		},
		{
			name: "invalid request when room id is empty",
			authenticatedUser: domain.AuthenticatedUser{
				UserID: "admin-id",
				Role:   domain.UserRoleAdmin,
			},
			daysOfWeek: []int{1, 3, 5},
			startTime:  "09:00",
			endTime:    "10:00",
			assert: func(t *testing.T, schedule *domain.Schedule, err error) {
				t.Helper()

				require.Nil(t, schedule)
				require.ErrorIs(t, err, apperrors.ErrInvalidRequest)
			},
		},
		{
			name: "invalid request when days of week empty",
			authenticatedUser: domain.AuthenticatedUser{
				UserID: "admin-id",
				Role:   domain.UserRoleAdmin,
			},
			roomID:     "room-id",
			daysOfWeek: nil,
			startTime:  "09:00",
			endTime:    "10:00",
			assert: func(t *testing.T, schedule *domain.Schedule, err error) {
				t.Helper()

				require.Nil(t, schedule)
				require.ErrorIs(t, err, apperrors.ErrInvalidRequest)
			},
		},
		{
			name: "invalid request when start time invalid",
			authenticatedUser: domain.AuthenticatedUser{
				UserID: "admin-id",
				Role:   domain.UserRoleAdmin,
			},
			roomID:     "room-id",
			daysOfWeek: []int{1, 3, 5},
			startTime:  "bad-time",
			endTime:    "10:00",
			assert: func(t *testing.T, schedule *domain.Schedule, err error) {
				t.Helper()

				require.Nil(t, schedule)
				require.ErrorIs(t, err, apperrors.ErrInvalidRequest)
			},
		},
		{
			name: "invalid request when start time is not before end time",
			authenticatedUser: domain.AuthenticatedUser{
				UserID: "admin-id",
				Role:   domain.UserRoleAdmin,
			},
			roomID:     "room-id",
			daysOfWeek: []int{1, 3, 5},
			startTime:  "10:00",
			endTime:    "09:00",
			assert: func(t *testing.T, schedule *domain.Schedule, err error) {
				t.Helper()

				require.Nil(t, schedule)
				require.ErrorIs(t, err, apperrors.ErrInvalidRequest)
			},
		},
		{
			name: "invalid request when interval is shorter than slot duration",
			authenticatedUser: domain.AuthenticatedUser{
				UserID: "admin-id",
				Role:   domain.UserRoleAdmin,
			},
			roomID:     "room-id",
			daysOfWeek: []int{1, 3, 5},
			startTime:  "09:00",
			endTime:    "09:15",
			assert: func(t *testing.T, schedule *domain.Schedule, err error) {
				t.Helper()

				require.Nil(t, schedule)
				require.ErrorIs(t, err, apperrors.ErrInvalidRequest)
			},
		},
		{
			name: "creates schedule with normalized days and generated id",
			authenticatedUser: domain.AuthenticatedUser{
				UserID: "admin-id",
				Role:   domain.UserRoleAdmin,
			},
			roomID:     "room-id",
			daysOfWeek: []int{5, 1, 3, 1},
			startTime:  "9:00",
			endTime:    "10:00",
			setup: func(t *testing.T, deps schedulesServiceTestDeps) {
				t.Helper()

				deps.schedulesRepository.EXPECT().
					Create(mock.Anything, mock.Anything).
					Run(func(ctx context.Context, schedule domain.Schedule) {
						_, err := uuid.Parse(schedule.ID)
						require.NoError(t, err)
						assert.Equal(t, "room-id", schedule.RoomID)
						assert.Equal(t, []int{1, 3, 5}, schedule.DaysOfWeek)
						assert.Equal(t, "09:00", schedule.StartTime)
						assert.Equal(t, "10:00", schedule.EndTime)
					}).
					Return(&domain.Schedule{
						ID:         "generated-id",
						RoomID:     "room-id",
						DaysOfWeek: []int{1, 3, 5},
						StartTime:  "09:00",
						EndTime:    "10:00",
					}, nil)
			},
			assert: func(t *testing.T, schedule *domain.Schedule, err error) {
				t.Helper()

				require.NoError(t, err)
				require.NotNil(t, schedule)
				assert.Equal(t, "generated-id", schedule.ID)
				assert.Equal(t, []int{1, 3, 5}, schedule.DaysOfWeek)
			},
		},
		{
			name: "preserves provided id and propagates repository error",
			authenticatedUser: domain.AuthenticatedUser{
				UserID: "admin-id",
				Role:   domain.UserRoleAdmin,
			},
			id:         "schedule-id",
			roomID:     "room-id",
			daysOfWeek: []int{1, 2},
			startTime:  "09:00",
			endTime:    "10:00",
			setup: func(t *testing.T, deps schedulesServiceTestDeps) {
				t.Helper()

				deps.schedulesRepository.EXPECT().
					Create(mock.Anything, mock.Anything).
					Run(func(ctx context.Context, schedule domain.Schedule) {
						assert.Equal(t, "schedule-id", schedule.ID)
					}).
					Return(nil, errors.New("db error"))
			},
			assert: func(t *testing.T, schedule *domain.Schedule, err error) {
				t.Helper()

				require.Nil(t, schedule)
				require.EqualError(t, err, "db error")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			deps := newSchedulesServiceTestDeps(t)
			if tt.setup != nil {
				tt.setup(t, deps)
			}

			schedule, err := deps.service.Create(
				context.Background(),
				tt.authenticatedUser,
				tt.id,
				tt.roomID,
				tt.daysOfWeek,
				tt.startTime,
				tt.endTime,
			)

			tt.assert(t, schedule, err)
		})
	}
}

type schedulesServiceTestDeps struct {
	service             *SchedulesService
	schedulesRepository *servicemocks.MockSchedulesRepository
}

func newSchedulesServiceTestDeps(t *testing.T) schedulesServiceTestDeps {
	t.Helper()

	schedulesRepository := servicemocks.NewMockSchedulesRepository(t)

	return schedulesServiceTestDeps{
		service:             NewSchedulesService(schedulesRepository),
		schedulesRepository: schedulesRepository,
	}
}
