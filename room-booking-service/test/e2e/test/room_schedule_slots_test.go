//go:build e2e

package e2e_test

import (
	"testing"

	"room-booking-service/test/e2e/client"
	"room-booking-service/test/e2e/dto"
	"room-booking-service/test/e2e/fixtures"
	"room-booking-service/test/e2e/helpers"
	"room-booking-service/test/e2e/utils"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRoomScheduleBookingCancel200(t *testing.T) {
	env := fixtures.SetUpEnv(t)
	httpClient := client.New(env.BaseURL)

	adminToken := helpers.MustDummyLogin(t, httpClient, "admin")
	userToken := helpers.MustDummyLogin(t, httpClient, "user")

	room := helpers.MustCreateRoom(t, httpClient, adminToken, dto.CreateRoomRequest{
		Name: utils.UniqueRoomName("e2e-room"),
	})

	require.NotEmpty(t, room.ID)

	targetDate := utils.TomorrowUTC()
	schedule := helpers.MustCreateSchedule(t, httpClient, adminToken, room.ID, dto.CreateScheduleRequest{
		RoomID:     room.ID,
		DaysOfWeek: []int{utils.ScheduleWeekday(targetDate)},
		StartTime:  "09:00",
		EndTime:    "10:00",
	})

	require.NotEmpty(t, schedule.ID)
	assert.Equal(t, room.ID, schedule.RoomID)
	assert.Equal(t, []int{utils.ScheduleWeekday(targetDate)}, schedule.DaysOfWeek)
	assert.Equal(t, "09:00", schedule.StartTime)
	assert.Equal(t, "10:00", schedule.EndTime)

	slots := helpers.MustListSlots(t, httpClient, userToken, room.ID, targetDate)
	require.Len(t, slots, 2)

	booking := helpers.MustCreateBooking(t, httpClient, userToken, dto.CreateBookingRequest{
		SlotID:               slots[0].ID,
		CreateConferenceLink: false,
	})

	require.NotEmpty(t, booking.ID)
	assert.Equal(t, slots[0].ID, booking.SlotID)
	assert.Equal(t, "active", booking.Status)
	assert.Nil(t, booking.ConferenceLink)

	cancelledBooking := helpers.MustCancelBooking(t, httpClient, userToken, booking.ID)
	assert.Equal(t, booking.ID, cancelledBooking.ID)
	assert.Equal(t, "cancelled", cancelledBooking.Status)
}
