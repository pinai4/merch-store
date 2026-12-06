package auth_test

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pinai4/merch-store/platform/auth"
	"github.com/pinai4/merch-store/platform/config"
)

type serviceConfig struct {
	Auth auth.Config `envPrefix:"AUTH_"`
}

func unsetAuthEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{"AUTH_ISSUER_URL", "AUTH_AUDIENCE", "AUTH_JWKS_URL", "AUTH_JWKS_REFRESH_INTERVAL"} {
		t.Setenv(key, "")
		require.NoError(t, os.Unsetenv(key))
	}
}

func TestConfigFromEnvironment(t *testing.T) {
	t.Run("defaults", func(t *testing.T) {
		unsetAuthEnv(t)
		t.Setenv("AUTH_ISSUER_URL", "http://localhost:8080/realms/merch")
		t.Setenv("AUTH_AUDIENCE", "catalog")

		cfg, err := config.Load[serviceConfig]()
		require.NoError(t, err)
		assert.Equal(t, auth.Config{
			IssuerURL:           "http://localhost:8080/realms/merch",
			Audience:            "catalog",
			JWKSRefreshInterval: time.Hour,
		}, cfg.Auth)
	})

	t.Run("issuer and audience are required", func(t *testing.T) {
		unsetAuthEnv(t)

		_, err := config.Load[serviceConfig]()
		require.Error(t, err)
		assert.Contains(t, err.Error(), "AUTH_ISSUER_URL")
		assert.Contains(t, err.Error(), "AUTH_AUDIENCE")
	})

	t.Run("invalid values fail with the prefixed variable names", func(t *testing.T) {
		unsetAuthEnv(t)
		t.Setenv("AUTH_ISSUER_URL", "localhost:8080/realms/merch")
		t.Setenv("AUTH_AUDIENCE", "catalog")
		t.Setenv("AUTH_JWKS_URL", "/certs")
		t.Setenv("AUTH_JWKS_REFRESH_INTERVAL", "0s")

		_, err := config.Load[serviceConfig]()
		require.Error(t, err)
		assert.Equal(t,
			`AUTH_ISSUER_URL: must be an absolute http or https URL, got "localhost:8080/realms/merch"`+"\n"+
				`AUTH_JWKS_URL: must be an absolute http or https URL, got "/certs"`+"\n"+
				"AUTH_JWKS_REFRESH_INTERVAL: must be positive, got 0s",
			err.Error())
	})
}

func TestConfigIssuerWithTrailingSlash(t *testing.T) {
	cfg := auth.Config{
		IssuerURL:           "http://localhost:8080/realms/merch/",
		Audience:            "catalog",
		JWKSRefreshInterval: time.Hour,
	}
	err := cfg.Validate()
	require.Error(t, err)
	assert.Equal(t, `ISSUER_URL: must not end with /, got "http://localhost:8080/realms/merch/"`, err.Error())
}

func TestJWKSEndpoint(t *testing.T) {
	tests := []struct {
		name string
		cfg  auth.Config
		want string
	}{
		{
			"derived from the issuer",
			auth.Config{IssuerURL: "http://localhost:8080/realms/merch"},
			"http://localhost:8080/realms/merch/protocol/openid-connect/certs",
		},
		{
			"derived from an https issuer",
			auth.Config{IssuerURL: "https://auth.example.com/realms/merch"},
			"https://auth.example.com/realms/merch/protocol/openid-connect/certs",
		},
		{
			"set explicitly",
			auth.Config{
				IssuerURL: "http://localhost:8080/realms/merch",
				JWKSURL:   "http://keycloak:8080/realms/merch/protocol/openid-connect/certs",
			},
			"http://keycloak:8080/realms/merch/protocol/openid-connect/certs",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.cfg.JWKSEndpoint())
		})
	}
}
