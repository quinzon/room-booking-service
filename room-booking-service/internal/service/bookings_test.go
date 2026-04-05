package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"room-booking-service/internal/apperrors"
	"room-booking-service/internal/domain"
	servicemocks "room-booking-service/internal/service/mocks"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestBookingsService_Create(t *testing.T) {
	tests := []struct {
		name                 string
		authenticatedUser    domain.AuthenticatedUser
		slotID               string
		createConferenceLink bool
		setup                func(t *testing.T, deps bookingsServiceTestDeps)
		assert               func(t *testing.T, booking *domain.Booking, err error)
	}{
		{
			name: "forbidden for non user",
			authenticatedUser: domain.AuthenticatedUser{
				UserID: "admin-id",
				Role:   domain.UserRoleAdmin,
			},
			slotID: "slot-id",
			assert: func(t *testing.T, booking *domain.Booking, err error) {
				t.Helper()

				require.Nil(t, booking)
				require.ErrorIs(t, err, apperrors.ErrForbidden)
			},
		},
		{
			name: "returns slot not found",
			authenticatedUser: domain.AuthenticatedUser{
				UserID: "user-id",
				Role:   domain.UserRoleUser,
			},
			slotID: "slot-id",
			setup: func(t *testing.T, deps bookingsServiceTestDeps) {
				t.Helper()

				expectTransaction(deps)
				deps.slotsRepository.EXPECT().
					GetByIDForUpdate(mock.Anything, "slot-id").
					Return(nil, apperrors.ErrSlotNotFound)
			},
			assert: func(t *testing.T, booking *domain.Booking, err error) {
				t.Helper()

				require.Nil(t, booking)
				require.ErrorIs(t, err, apperrors.ErrSlotNotFound)
			},
		},
		{
			name: "returns invalid request for past slot",
			authenticatedUser: domain.AuthenticatedUser{
				UserID: "user-id",
				Role:   domain.UserRoleUser,
			},
			slotID: "slot-id",
			setup: func(t *testing.T, deps bookingsServiceTestDeps) {
				t.Helper()

				expectTransaction(deps)
				deps.slotsRepository.EXPECT().
					GetByIDForUpdate(mock.Anything, "slot-id").
					Return(pastSlot("slot-id"), nil)
			},
			assert: func(t *testing.T, booking *domain.Booking, err error) {
				t.Helper()

				require.Nil(t, booking)
				require.ErrorIs(t, err, apperrors.ErrInvalidRequest)
			},
		},
		{
			name: "returns slot already booked",
			authenticatedUser: domain.AuthenticatedUser{
				UserID: "user-id",
				Role:   domain.UserRoleUser,
			},
			slotID: "slot-id",
			setup: func(t *testing.T, deps bookingsServiceTestDeps) {
				t.Helper()

				expectTransaction(deps)
				deps.slotsRepository.EXPECT().
					GetByIDForUpdate(mock.Anything, "slot-id").
					Return(futureSlot("slot-id"), nil)
				deps.bookingsRepository.EXPECT().
					HasActiveBySlotID(mock.Anything, "slot-id").
					Return(true, nil)
			},
			assert: func(t *testing.T, booking *domain.Booking, err error) {
				t.Helper()

				require.Nil(t, booking)
				require.ErrorIs(t, err, apperrors.ErrSlotAlreadyBooked)
			},
		},
		{
			name: "returns conference unavailable when provider fails",
			authenticatedUser: domain.AuthenticatedUser{
				UserID: "user-id",
				Role:   domain.UserRoleUser,
			},
			slotID:               "slot-id",
			createConferenceLink: true,
			setup: func(t *testing.T, deps bookingsServiceTestDeps) {
				t.Helper()

				expectTransaction(deps)
				deps.slotsRepository.EXPECT().
					GetByIDForUpdate(mock.Anything, "slot-id").
					Return(futureSlot("slot-id"), nil)
				deps.bookingsRepository.EXPECT().
					HasActiveBySlotID(mock.Anything, "slot-id").
					Return(false, nil)
				deps.conferenceLinks.EXPECT().
					GetOrCreate(mock.Anything, "slot-id").
					Return("", errors.New("conference down"))
			},
			assert: func(t *testing.T, booking *domain.Booking, err error) {
				t.Helper()

				require.Nil(t, booking)
				require.ErrorIs(t, err, apperrors.ErrConferenceUnavailable)
			},
		},
		{
			name: "creates booking without conference link",
			authenticatedUser: domain.AuthenticatedUser{
				UserID: "user-id",
				Role:   domain.UserRoleUser,
			},
			slotID: "slot-id",
			setup: func(t *testing.T, deps bookingsServiceTestDeps) {
				t.Helper()

				expectTransaction(deps)
				deps.slotsRepository.EXPECT().
					GetByIDForUpdate(mock.Anything, "slot-id").
					Return(futureSlot("slot-id"), nil)
				deps.bookingsRepository.EXPECT().
					HasActiveBySlotID(mock.Anything, "slot-id").
					Return(false, nil)
				deps.bookingsRepository.EXPECT().
					Create(mock.Anything, mock.Anything).
					Run(func(ctx context.Context, booking domain.Booking) {
						assert.NotEmpty(t, booking.ID)
						assert.Equal(t, "slot-id", booking.SlotID)
						assert.Equal(t, "user-id", booking.UserID)
						assert.Equal(t, domain.BookingStatusActive, booking.Status)
						assert.Nil(t, booking.ConferenceLink)
						assert.NotNil(t, booking.CreatedAt)
					}).
					Return(&domain.Booking{
						ID:     "booking-id",
						SlotID: "slot-id",
						UserID: "user-id",
						Status: domain.BookingStatusActive,
					}, nil)
			},
			assert: func(t *testing.T, booking *domain.Booking, err error) {
				t.Helper()

				require.NoError(t, err)
				require.NotNil(t, booking)
				assert.Equal(t, "booking-id", booking.ID)
				assert.Nil(t, booking.ConferenceLink)
			},
		},
		{
			name: "creates booking with conference link",
			authenticatedUser: domain.AuthenticatedUser{
				UserID: "user-id",
				Role:   domain.UserRoleUser,
			},
			slotID:               "slot-id",
			createConferenceLink: true,
			setup: func(t *testing.T, deps bookingsServiceTestDeps) {
				t.Helper()

				const link = "https://conference.local/meetings/slot-id"

				expectTransaction(deps)
				deps.slotsRepository.EXPECT().
					GetByIDForUpdate(mock.Anything, "slot-id").
					Return(futureSlot("slot-id"), nil)
				deps.bookingsRepository.EXPECT().
					HasActiveBySlotID(mock.Anything, "slot-id").
					Return(false, nil)
				deps.conferenceLinks.EXPECT().
					GetOrCreate(mock.Anything, "slot-id").
					Return(link, nil)
				deps.bookingsRepository.EXPECT().
					Create(mock.Anything, mock.Anything).
					Run(func(ctx context.Context, booking domain.Booking) {
						require.NotNil(t, booking.ConferenceLink)
						assert.Equal(t, link, *booking.ConferenceLink)
					}).
					Return(&domain.Booking{
						ID:             "booking-id",
						SlotID:         "slot-id",
						UserID:         "user-id",
						Status:         domain.BookingStatusActive,
						ConferenceLink: stringPtr(link),
					}, nil)
			},
			assert: func(t *testing.T, booking *domain.Booking, err error) {
				t.Helper()

				require.NoError(t, err)
				require.NotNil(t, booking)
				require.NotNil(t, booking.ConferenceLink)
				assert.Equal(t, "https://conference.local/meetings/slot-id", *booking.ConferenceLink)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			deps := newBookingsServiceTestDeps(t)
			if tt.setup != nil {
				tt.setup(t, deps)
			}

			booking, err := deps.service.Create(
				context.Background(),
				tt.authenticatedUser,
				tt.slotID,
				tt.createConferenceLink,
			)

			tt.assert(t, booking, err)
		})
	}
}

func TestBookingsService_My(t *testing.T) {
	tests := []struct {
		name              string
		authenticatedUser domain.AuthenticatedUser
		setup             func(t *testing.T, deps bookingsServiceTestDeps)
		assert            func(t *testing.T, bookings []domain.Booking, err error)
	}{
		{
			name: "forbidden for non user",
			authenticatedUser: domain.AuthenticatedUser{
				UserID: "admin-id",
				Role:   domain.UserRoleAdmin,
			},
			assert: func(t *testing.T, bookings []domain.Booking, err error) {
				t.Helper()

				require.Nil(t, bookings)
				require.ErrorIs(t, err, apperrors.ErrForbidden)
			},
		},
		{
			name: "returns current user future bookings",
			authenticatedUser: domain.AuthenticatedUser{
				UserID: "user-id",
				Role:   domain.UserRoleUser,
			},
			setup: func(t *testing.T, deps bookingsServiceTestDeps) {
				t.Helper()

				expected := []domain.Booking{{ID: "booking-id", UserID: "user-id"}}
				deps.bookingsRepository.EXPECT().
					ListFutureByUserID(mock.Anything, "user-id", mock.Anything).
					Return(expected, nil)
			},
			assert: func(t *testing.T, bookings []domain.Booking, err error) {
				t.Helper()

				require.NoError(t, err)
				require.Len(t, bookings, 1)
				assert.Equal(t, "booking-id", bookings[0].ID)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			deps := newBookingsServiceTestDeps(t)
			if tt.setup != nil {
				tt.setup(t, deps)
			}

			bookings, err := deps.service.My(context.Background(), tt.authenticatedUser)
			tt.assert(t, bookings, err)
		})
	}
}

func TestBookingsService_Cancel(t *testing.T) {
	tests := []struct {
		name              string
		authenticatedUser domain.AuthenticatedUser
		bookingID         string
		setup             func(t *testing.T, deps bookingsServiceTestDeps)
		assert            func(t *testing.T, booking *domain.Booking, err error)
	}{
		{
			name: "forbidden for non user",
			authenticatedUser: domain.AuthenticatedUser{
				UserID: "admin-id",
				Role:   domain.UserRoleAdmin,
			},
			bookingID: "booking-id",
			assert: func(t *testing.T, booking *domain.Booking, err error) {
				t.Helper()

				require.Nil(t, booking)
				require.ErrorIs(t, err, apperrors.ErrForbidden)
			},
		},
		{
			name: "returns booking not found when booking missing",
			authenticatedUser: domain.AuthenticatedUser{
				UserID: "user-id",
				Role:   domain.UserRoleUser,
			},
			bookingID: "booking-id",
			setup: func(t *testing.T, deps bookingsServiceTestDeps) {
				t.Helper()

				deps.bookingsRepository.EXPECT().
					GetByID(mock.Anything, "booking-id").
					Return(nil, nil)
			},
			assert: func(t *testing.T, booking *domain.Booking, err error) {
				t.Helper()

				require.Nil(t, booking)
				require.ErrorIs(t, err, apperrors.ErrBookingNotFound)
			},
		},
		{
			name: "returns error when cancelling another users booking",
			authenticatedUser: domain.AuthenticatedUser{
				UserID: "user-id",
				Role:   domain.UserRoleUser,
			},
			bookingID: "booking-id",
			setup: func(t *testing.T, deps bookingsServiceTestDeps) {
				t.Helper()

				deps.bookingsRepository.EXPECT().
					GetByID(mock.Anything, "booking-id").
					Return(&domain.Booking{ID: "booking-id", UserID: "other-user"}, nil)
			},
			assert: func(t *testing.T, booking *domain.Booking, err error) {
				t.Helper()

				require.Nil(t, booking)
				require.ErrorIs(t, err, apperrors.ErrCancelAnotherUsers)
			},
		},
		{
			name: "cancels own booking",
			authenticatedUser: domain.AuthenticatedUser{
				UserID: "user-id",
				Role:   domain.UserRoleUser,
			},
			bookingID: "booking-id",
			setup: func(t *testing.T, deps bookingsServiceTestDeps) {
				t.Helper()

				deps.bookingsRepository.EXPECT().
					GetByID(mock.Anything, "booking-id").
					Return(&domain.Booking{ID: "booking-id", UserID: "user-id"}, nil)
				deps.bookingsRepository.EXPECT().
					Cancel(mock.Anything, "booking-id").
					Return(&domain.Booking{
						ID:     "booking-id",
						UserID: "user-id",
						Status: domain.BookingStatusCancelled,
					}, nil)
			},
			assert: func(t *testing.T, booking *domain.Booking, err error) {
				t.Helper()

				require.NoError(t, err)
				require.NotNil(t, booking)
				assert.Equal(t, domain.BookingStatusCancelled, booking.Status)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			deps := newBookingsServiceTestDeps(t)
			if tt.setup != nil {
				tt.setup(t, deps)
			}

			booking, err := deps.service.Cancel(context.Background(), tt.authenticatedUser, tt.bookingID)
			tt.assert(t, booking, err)
		})
	}
}

func TestBookingsService_List(t *testing.T) {
	tests := []struct {
		name              string
		authenticatedUser domain.AuthenticatedUser
		page              int
		pageSize          int
		setup             func(t *testing.T, deps bookingsServiceTestDeps)
		assert            func(t *testing.T, bookings []domain.Booking, total int, err error)
	}{
		{
			name: "forbidden for non admin",
			authenticatedUser: domain.AuthenticatedUser{
				UserID: "user-id",
				Role:   domain.UserRoleUser,
			},
			page:     1,
			pageSize: 20,
			assert: func(t *testing.T, bookings []domain.Booking, total int, err error) {
				t.Helper()

				require.Nil(t, bookings)
				require.Zero(t, total)
				require.ErrorIs(t, err, apperrors.ErrForbidden)
			},
		},
		{
			name: "returns page for admin",
			authenticatedUser: domain.AuthenticatedUser{
				UserID: "admin-id",
				Role:   domain.UserRoleAdmin,
			},
			page:     2,
			pageSize: 20,
			setup: func(t *testing.T, deps bookingsServiceTestDeps) {
				t.Helper()

				deps.bookingsRepository.EXPECT().
					CountAll(mock.Anything).
					Return(25, nil)
				deps.bookingsRepository.EXPECT().
					ListPage(mock.Anything, 20, 20).
					Return([]domain.Booking{{ID: "booking-id"}}, nil)
			},
			assert: func(t *testing.T, bookings []domain.Booking, total int, err error) {
				t.Helper()

				require.NoError(t, err)
				assert.Equal(t, 25, total)
				require.Len(t, bookings, 1)
				assert.Equal(t, "booking-id", bookings[0].ID)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			deps := newBookingsServiceTestDeps(t)
			if tt.setup != nil {
				tt.setup(t, deps)
			}

			bookings, total, err := deps.service.List(
				context.Background(),
				tt.authenticatedUser,
				tt.page,
				tt.pageSize,
			)

			tt.assert(t, bookings, total, err)
		})
	}
}

type bookingsServiceTestDeps struct {
	service            *BookingsService
	slotsRepository    *servicemocks.MockBookingSlotsRepository
	bookingsRepository *servicemocks.MockBookingsRepository
	conferenceLinks    *servicemocks.MockConferenceLinkProvider
	txManager          *servicemocks.MockTransactionManager
}

func newBookingsServiceTestDeps(t *testing.T) bookingsServiceTestDeps {
	t.Helper()

	slotsRepository := servicemocks.NewMockBookingSlotsRepository(t)
	bookingsRepository := servicemocks.NewMockBookingsRepository(t)
	conferenceLinks := servicemocks.NewMockConferenceLinkProvider(t)
	txManager := servicemocks.NewMockTransactionManager(t)

	return bookingsServiceTestDeps{
		service:            NewBookingsService(slotsRepository, bookingsRepository, conferenceLinks, txManager),
		slotsRepository:    slotsRepository,
		bookingsRepository: bookingsRepository,
		conferenceLinks:    conferenceLinks,
		txManager:          txManager,
	}
}

func expectTransaction(deps bookingsServiceTestDeps) {
	deps.txManager.EXPECT().
		WithTransaction(mock.Anything, mock.Anything).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		})
}

func futureSlot(slotID string) *domain.Slot {
	start := time.Now().UTC().Add(2 * time.Hour)
	return &domain.Slot{
		ID:     slotID,
		RoomID: "room-id",
		Start:  start,
		End:    start.Add(slotDuration),
	}
}

func pastSlot(slotID string) *domain.Slot {
	start := time.Now().UTC().Add(-2 * time.Hour)
	return &domain.Slot{
		ID:     slotID,
		RoomID: "room-id",
		Start:  start,
		End:    start.Add(slotDuration),
	}
}

func stringPtr(value string) *string {
	return &value
}
