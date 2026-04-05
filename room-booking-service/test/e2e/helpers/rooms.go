//go:build e2e

package helpers

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"room-booking-service/test/e2e/client"
	"room-booking-service/test/e2e/dto"

	"github.com/stretchr/testify/require"
)

func MustCreateRoom(t *testing.T, httpClient *client.Client, adminToken string, request dto.CreateRoomRequest) dto.Room {
	t.Helper()

	resp, err := httpClient.PostJSON("/rooms/create", adminToken, request)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, resp.StatusCode, string(resp.Body))

	var body dto.CreateRoomResponse
	require.NoError(t, resp.DecodeJSON(&body))
	require.NotEmpty(t, body.Room.ID)

	return body.Room
}

func MustCreateSchedule(
	t *testing.T,
	httpClient *client.Client,
	adminToken string,
	roomID string,
	request dto.CreateScheduleRequest,
) dto.Schedule {
	t.Helper()

	resp, err := httpClient.PostJSON(fmt.Sprintf("/rooms/%s/schedule/create", roomID), adminToken, request)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, resp.StatusCode, string(resp.Body))

	var body dto.CreateScheduleResponse
	require.NoError(t, resp.DecodeJSON(&body))
	require.NotEmpty(t, body.Schedule.ID)

	return body.Schedule
}

func MustListSlots(t *testing.T, httpClient *client.Client, token string, roomID string, date time.Time) []dto.Slot {
	t.Helper()

	path := fmt.Sprintf("/rooms/%s/slots/list?date=%s", roomID, date.UTC().Format(time.DateOnly))
	resp, err := httpClient.Get(path, token)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(resp.Body))

	var body dto.ListSlotsResponse
	require.NoError(t, resp.DecodeJSON(&body))

	return body.Slots
}
