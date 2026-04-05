//go:build e2e

package helpers

import (
	"net/http"
	"testing"

	"room-booking-service/test/e2e/client"
	"room-booking-service/test/e2e/dto"

	"github.com/stretchr/testify/require"
)

func MustDummyLogin(t *testing.T, httpClient *client.Client, role string) string {
	t.Helper()

	resp, err := httpClient.PostJSON("/dummyLogin", "", dto.DummyLoginRequest{Role: role})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(resp.Body))

	var body dto.TokenResponse
	require.NoError(t, resp.DecodeJSON(&body))
	require.NotEmpty(t, body.Token)

	return body.Token
}
