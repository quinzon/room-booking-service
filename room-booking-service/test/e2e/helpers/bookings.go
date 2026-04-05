//go:build e2e

package helpers

import (
	"fmt"
	"net/http"
	"testing"

	"room-booking-service/test/e2e/client"
	"room-booking-service/test/e2e/dto"

	"github.com/stretchr/testify/require"
)

func MustCreateBooking(
	t *testing.T,
	httpClient *client.Client,
	userToken string,
	request dto.CreateBookingRequest,
) dto.Booking {
	t.Helper()

	resp, err := httpClient.PostJSON("/bookings/create", userToken, request)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, resp.StatusCode, string(resp.Body))

	var body dto.CreateBookingResponse
	require.NoError(t, resp.DecodeJSON(&body))
	require.NotEmpty(t, body.Booking.ID)

	return body.Booking
}

func MustCancelBooking(t *testing.T, httpClient *client.Client, userToken string, bookingID string) dto.Booking {
	t.Helper()

	resp, err := httpClient.PostJSON(fmt.Sprintf("/bookings/%s/cancel", bookingID), userToken, nil)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(resp.Body))

	var body dto.CreateBookingResponse
	require.NoError(t, resp.DecodeJSON(&body))
	require.NotEmpty(t, body.Booking.ID)

	return body.Booking
}
