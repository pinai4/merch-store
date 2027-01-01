package grpcx_test

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pinai4/merch-store/platform/config"
	"github.com/pinai4/merch-store/platform/grpcx"
)

type serviceConfig struct {
	GRPC grpcx.ServerConfig `envPrefix:"GRPC_"`
}

func unsetGRPCEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{"GRPC_HOST", "GRPC_PORT", "GRPC_REFLECTION", "GRPC_SHUTDOWN_TIMEOUT"} {
		t.Setenv(key, "")
		require.NoError(t, os.Unsetenv(key))
	}
}

func TestServerConfigFromEnvironment(t *testing.T) {
	t.Run("defaults", func(t *testing.T) {
		unsetGRPCEnv(t)
		t.Setenv("GRPC_PORT", "50051")

		cfg, err := config.Load[serviceConfig]()
		require.NoError(t, err)
		assert.Equal(t, grpcx.ServerConfig{
			Host:            "0.0.0.0",
			Port:            50051,
			Reflection:      false,
			ShutdownTimeout: 10 * time.Second,
		}, cfg.GRPC)
	})

	t.Run("port is required", func(t *testing.T) {
		unsetGRPCEnv(t)

		_, err := config.Load[serviceConfig]()
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GRPC_PORT")
	})

	t.Run("invalid values fail with the prefixed variable names", func(t *testing.T) {
		unsetGRPCEnv(t)
		t.Setenv("GRPC_PORT", "70000")
		t.Setenv("GRPC_SHUTDOWN_TIMEOUT", "0s")

		_, err := config.Load[serviceConfig]()
		require.Error(t, err)
		assert.Equal(t,
			"GRPC_PORT: must be between 1 and 65535, got 70000\n"+
				"GRPC_SHUTDOWN_TIMEOUT: must be positive, got 0s",
			err.Error())
	})
}

func TestServerConfigAddr(t *testing.T) {
	assert.Equal(t, "0.0.0.0:50051", grpcx.ServerConfig{Host: "0.0.0.0", Port: 50051}.Addr())
	assert.Equal(t, "[::1]:8080", grpcx.ServerConfig{Host: "::1", Port: 8080}.Addr())
}
