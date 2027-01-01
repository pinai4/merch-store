package app_test

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pinai4/merch-store/services/catalog/internal/app"

	"github.com/pinai4/merch-store/platform/config"
	"github.com/pinai4/merch-store/platform/grpcx"
)

func TestConfigValidate(t *testing.T) {
	tests := []struct {
		name     string
		shutdown time.Duration
		wantErr  string
	}{
		{name: "longer than the gRPC shutdown", shutdown: 15 * time.Second},
		{
			name:     "equal to the gRPC shutdown",
			shutdown: 10 * time.Second,
			wantErr:  "SHUTDOWN_TIMEOUT: must be greater than GRPC_SHUTDOWN_TIMEOUT (10s), got 10s",
		},
		{
			name:     "shorter than the gRPC shutdown",
			shutdown: 5 * time.Second,
			wantErr:  "SHUTDOWN_TIMEOUT: must be greater than GRPC_SHUTDOWN_TIMEOUT (10s), got 5s",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := app.Config{
				GRPC:            grpcx.ServerConfig{ShutdownTimeout: 10 * time.Second},
				ShutdownTimeout: tt.shutdown,
			}
			err := cfg.Validate()
			if tt.wantErr == "" {
				assert.NoError(t, err)
				return
			}
			assert.EqualError(t, err, tt.wantErr)
		})
	}
}

func TestConfigLoad_MissingVariables(t *testing.T) {
	for _, key := range []string{"DATABASE_URL", "GRPC_PORT", "AUTH_ISSUER_URL", "AUTH_AUDIENCE"} {
		unsetenv(t, key)
	}

	_, err := config.Load[app.Config]()
	require.Error(t, err)
	msg := err.Error()
	assert.Contains(t, msg, "DATABASE_URL: required variable is not set")
	assert.Contains(t, msg, "GRPC_PORT: required variable is not set")
	assert.Contains(t, msg, "AUTH_ISSUER_URL: required variable is not set")
	assert.Contains(t, msg, "AUTH_AUDIENCE: required variable is not set")
}

// An empty connection string is valid for pgx, which then connects to the
// defaults of the machine; the service must not start with it.
func TestConfigLoad_EmptyDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")

	_, err := config.Load[app.Config]()

	require.ErrorContains(t, err, "DATABASE_URL: must not be empty")
}

// unsetenv removes key from the environment for the duration of the test.
func unsetenv(t *testing.T, key string) {
	t.Helper()
	t.Setenv(key, "") // restores the old value after the test
	require.NoError(t, os.Unsetenv(key))
}
