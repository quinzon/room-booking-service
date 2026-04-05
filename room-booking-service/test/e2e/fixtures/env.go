//go:build e2e

package fixtures

import (
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const defaultBaseURL = "http://localhost:8080"

type Environment struct {
	BaseURL string
}

func SetUpEnv(t *testing.T) Environment {
	t.Helper()

	baseURL := os.Getenv("BASE_URL")
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	baseURL = strings.TrimRight(baseURL, "/")

	waitForReady(t, baseURL)

	return Environment{BaseURL: baseURL}
}

func waitForReady(t *testing.T, baseURL string) {
	t.Helper()

	httpClient := &http.Client{Timeout: 2 * time.Second}
	deadline := time.Now().Add(30 * time.Second)
	var lastErr error

	for time.Now().Before(deadline) {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, baseURL+"/_info", nil)
		require.NoError(t, err)

		resp, err := httpClient.Do(req)
		if err == nil {
			body, readErr := io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			if readErr == nil && resp.StatusCode == http.StatusOK && strings.TrimSpace(string(body)) == "ok" {
				return
			}
			lastErr = readErr
		} else {
			lastErr = err
		}

		time.Sleep(500 * time.Millisecond)
	}

	require.FailNowf(t, "service is not ready", "baseURL=%s lastErr=%v", baseURL, lastErr)
}
