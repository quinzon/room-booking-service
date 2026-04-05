package service

import (
	"context"
	"testing"
	"time"

	"room-booking-service/internal/apperrors"
	"room-booking-service/internal/domain"
	servicemocks "room-booking-service/internal/service/mocks"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestSlotsService_ListAvailable(t *testing.T) {
	tests := []struct {
		name   string
		roomID string
		date   time.Time
		setup  func(t *testing.T, deps slotsServiceTestDeps, requestedDate time.Time, requestedDateEnd time.Time)
		assert func(t *testing.T, slots []domain.Slot, err error)
	}{
		{
			name:   "returns empty list for past date",
			roomID: "room-id",
			date:   normalizeUTCDate(time.Now().UTC()).AddDate(0, 0, -1),
			assert: func(t *testing.T, slots []domain.Slot, err error) {
				t.Helper()

				require.NoError(t, err)
				require.Empty(t, slots)
			},
		},
		{
			name:   "returns available slots when date already materialized",
			roomID: "room-id",
			date:   normalizeUTCDate(time.Now().UTC()).AddDate(0, 0, 1),
			setup: func(t *testing.T, deps slotsServiceTestDeps, requestedDate time.Time, requestedDateEnd time.Time) {
				t.Helper()

				expectedSlots := []domain.Slot{
					{
						ID:     "slot-id",
						RoomID: "room-id",
						Start:  requestedDate.Add(9 * time.Hour),
						End:    requestedDate.Add(9*time.Hour + slotDuration),
					},
				}

				deps.slotsRepository.EXPECT().
					HasByDate(mock.Anything, "room-id", requestedDate, requestedDateEnd).
					Return(true, nil)
				deps.slotsRepository.EXPECT().
					ListAvailableByDate(mock.Anything, "room-id", requestedDate, requestedDateEnd).
					Return(expectedSlots, nil)
			},
			assert: func(t *testing.T, slots []domain.Slot, err error) {
				t.Helper()

				require.NoError(t, err)
				require.Len(t, slots, 1)
				assert.Equal(t, "slot-id", slots[0].ID)
			},
		},
		{
			name:   "returns room not found when room is missing and schedule absent",
			roomID: "room-id",
			date:   normalizeUTCDate(time.Now().UTC()).AddDate(0, 0, 1),
			setup: func(t *testing.T, deps slotsServiceTestDeps, requestedDate time.Time, requestedDateEnd time.Time) {
				t.Helper()

				deps.slotsRepository.EXPECT().
					HasByDate(mock.Anything, "room-id", requestedDate, requestedDateEnd).
					Return(false, nil)
				deps.schedulesRepository.EXPECT().
					GetByRoomID(mock.Anything, "room-id").
					Return(nil, nil)
				deps.roomsRepository.EXPECT().
					ExistsByID(mock.Anything, "room-id").
					Return(false, nil)
			},
			assert: func(t *testing.T, slots []domain.Slot, err error) {
				t.Helper()

				require.Nil(t, slots)
				require.ErrorIs(t, err, apperrors.ErrRoomNotFound)
			},
		},
		{
			name:   "returns empty list when room exists but schedule absent",
			roomID: "room-id",
			date:   normalizeUTCDate(time.Now().UTC()).AddDate(0, 0, 1),
			setup: func(t *testing.T, deps slotsServiceTestDeps, requestedDate time.Time, requestedDateEnd time.Time) {
				t.Helper()

				deps.slotsRepository.EXPECT().
					HasByDate(mock.Anything, "room-id", requestedDate, requestedDateEnd).
					Return(false, nil)
				deps.schedulesRepository.EXPECT().
					GetByRoomID(mock.Anything, "room-id").
					Return(nil, nil)
				deps.roomsRepository.EXPECT().
					ExistsByID(mock.Anything, "room-id").
					Return(true, nil)
			},
			assert: func(t *testing.T, slots []domain.Slot, err error) {
				t.Helper()

				require.NoError(t, err)
				require.Empty(t, slots)
			},
		},
		{
			name:   "returns empty list when requested date is not in schedule",
			roomID: "room-id",
			date:   nextScheduleDate(1),
			setup: func(t *testing.T, deps slotsServiceTestDeps, requestedDate time.Time, requestedDateEnd time.Time) {
				t.Helper()

				deps.slotsRepository.EXPECT().
					HasByDate(mock.Anything, "room-id", requestedDate, requestedDateEnd).
					Return(false, nil)
				deps.schedulesRepository.EXPECT().
					GetByRoomID(mock.Anything, "room-id").
					Return(&domain.Schedule{
						ID:         "schedule-id",
						RoomID:     "room-id",
						DaysOfWeek: []int{2},
						StartTime:  "09:00",
						EndTime:    "10:00",
					}, nil)
			},
			assert: func(t *testing.T, slots []domain.Slot, err error) {
				t.Helper()

				require.NoError(t, err)
				require.Empty(t, slots)
			},
		},
		{
			name:   "generates missing slots and returns available list",
			roomID: "room-id",
			date:   nextScheduleDate(1),
			setup: func(t *testing.T, deps slotsServiceTestDeps, requestedDate time.Time, requestedDateEnd time.Time) {
				t.Helper()

				availableSlots := []domain.Slot{
					{
						ID:     "available-slot",
						RoomID: "room-id",
						Start:  requestedDate.Add(9 * time.Hour),
						End:    requestedDate.Add(9*time.Hour + slotDuration),
					},
				}

				deps.slotsRepository.EXPECT().
					HasByDate(mock.Anything, "room-id", requestedDate, requestedDateEnd).
					Return(false, nil)
				deps.schedulesRepository.EXPECT().
					GetByRoomID(mock.Anything, "room-id").
					Return(&domain.Schedule{
						ID:         "schedule-id",
						RoomID:     "room-id",
						DaysOfWeek: []int{1},
						StartTime:  "09:00",
						EndTime:    "10:00",
					}, nil)
				deps.slotsRepository.EXPECT().
					CreateMany(mock.Anything, mock.Anything).
					Run(func(ctx context.Context, slots []domain.Slot) {
						require.Len(t, slots, 2)
						assert.NotEmpty(t, slots[0].ID)
						assert.Equal(t, "room-id", slots[0].RoomID)
						assert.Equal(t, requestedDate.Add(9*time.Hour), slots[0].Start)
						assert.Equal(t, requestedDate.Add(9*time.Hour+slotDuration), slots[0].End)
						assert.Equal(t, requestedDate.Add(9*time.Hour+slotDuration), slots[1].Start)
						assert.Equal(t, requestedDate.Add(10*time.Hour), slots[1].End)
					}).
					Return(nil)
				deps.slotsRepository.EXPECT().
					ListAvailableByDate(mock.Anything, "room-id", requestedDate, requestedDateEnd).
					Return(availableSlots, nil)
			},
			assert: func(t *testing.T, slots []domain.Slot, err error) {
				t.Helper()

				require.NoError(t, err)
				require.Len(t, slots, 1)
				assert.Equal(t, "available-slot", slots[0].ID)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			deps := newSlotsServiceTestDeps(t)
			requestedDate := normalizeUTCDate(tt.date)
			requestedDateEnd := requestedDate.AddDate(0, 0, 1)
			if tt.setup != nil {
				tt.setup(t, deps, requestedDate, requestedDateEnd)
			}

			slots, err := deps.service.ListAvailable(context.Background(), tt.roomID, tt.date)
			tt.assert(t, slots, err)
		})
	}
}

type slotsServiceTestDeps struct {
	service             *SlotsService
	roomsRepository     *servicemocks.MockSlotsRoomsRepository
	schedulesRepository *servicemocks.MockSlotsSchedulesRepository
	slotsRepository     *servicemocks.MockSlotsStorage
}

func newSlotsServiceTestDeps(t *testing.T) slotsServiceTestDeps {
	t.Helper()

	roomsRepository := servicemocks.NewMockSlotsRoomsRepository(t)
	schedulesRepository := servicemocks.NewMockSlotsSchedulesRepository(t)
	slotsRepository := servicemocks.NewMockSlotsStorage(t)

	return slotsServiceTestDeps{
		service:             NewSlotsService(roomsRepository, schedulesRepository, slotsRepository),
		roomsRepository:     roomsRepository,
		schedulesRepository: schedulesRepository,
		slotsRepository:     slotsRepository,
	}
}

func nextScheduleDate(weekday int) time.Time {
	today := normalizeUTCDate(time.Now().UTC())
	targetWeekday := timeWeekdayFromSchedule(weekday)
	daysAhead := (int(targetWeekday) - int(today.Weekday()) + 7) % 7
	if daysAhead == 0 {
		daysAhead = 7
	}

	return today.AddDate(0, 0, daysAhead)
}

func timeWeekdayFromSchedule(weekday int) time.Weekday {
	if weekday == 7 {
		return time.Sunday
	}

	return time.Weekday(weekday)
}
