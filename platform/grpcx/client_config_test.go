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

type callerConfig struct {
	Catalog grpcx.ClientConfig `envPrefix:"CATALOG_"`
}

func unsetCatalogEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{"CATALOG_ADDR", "CATALOG_TIMEOUT"} {
		t.Setenv(key, "")
		require.NoError(t, os.Unsetenv(key))
	}
}

func TestClientConfigFromEnvironment(t *testing.T) {
	t.Run("defaults", func(t *testing.T) {
		unsetCatalogEnv(t)
		t.Setenv("CATALOG_ADDR", "catalog:50051")

		cfg, err := config.Load[callerConfig]()
		require.NoError(t, err)
		assert.Equal(t, grpcx.ClientConfig{Addr: "catalog:50051", Timeout: 3 * time.Second}, cfg.Catalog)
	})

	t.Run("address is required", func(t *testing.T) {
		unsetCatalogEnv(t)

		_, err := config.Load[callerConfig]()
		require.Error(t, err)
		assert.Contains(t, err.Error(), "CATALOG_ADDR")
	})

	t.Run("invalid values fail with the prefixed variable names", func(t *testing.T) {
		unsetCatalogEnv(t)
		t.Setenv("CATALOG_ADDR", "catalog")
		t.Setenv("CATALOG_TIMEOUT", "0s")

		_, err := config.Load[callerConfig]()
		require.Error(t, err)
		assert.Equal(t,
			"CATALOG_ADDR: must be host:port with a port between 1 and 65535, got \"catalog\"\n"+
				"CATALOG_TIMEOUT: must be positive, got 0s",
			err.Error())
	})
}

func TestClientConfigValidateAddr(t *testing.T) {
	tests := []struct {
		addr  string
		valid bool
	}{
		{"catalog:50051", true},
		{"127.0.0.1:1", true},
		{"[::1]:65535", true},
		{"", false},
		{"catalog", false},
		{":50051", false},
		{"catalog:", false},
		{"catalog:grpc", false},
		{"catalog:0", false},
		{"catalog:65536", false},
		{"::1:50051", false},
		{"dns:///catalog:50051", false},
		{"http://catalog:50051", false},
	}
	for _, tt := range tests {
		t.Run(tt.addr, func(t *testing.T) {
			err := grpcx.ClientConfig{Addr: tt.addr, Timeout: time.Second}.Validate()
			if tt.valid {
				assert.NoError(t, err)
			} else {
				assert.ErrorContains(t, err, "ADDR: must be host:port")
			}
		})
	}
}
