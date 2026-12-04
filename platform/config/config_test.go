package config_test

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pinai4/merch-store/platform/config"
)

// The sections below stand in for the Config sections of platform packages.

type logSection struct {
	Level string `env:"LEVEL" envDefault:"info"`
}

func (c logSection) Validate() error {
	switch c.Level {
	case "debug", "info", "warn", "error":
		return nil
	}
	return errors.New(`LEVEL: must be one of debug, info, warn, error, got "` + c.Level + `"`)
}

type grpcSection struct {
	Addr            string        `env:"ADDR" envDefault:":50051"`
	ShutdownTimeout time.Duration `env:"SHUTDOWN_TIMEOUT" envDefault:"10s"`
}

func (c grpcSection) Validate() error {
	var errs []error
	if !strings.Contains(c.Addr, ":") {
		errs = append(errs, errors.New("ADDR: must be host:port"))
	}
	if c.ShutdownTimeout <= 0 {
		errs = append(errs, errors.New("SHUTDOWN_TIMEOUT: must be positive"))
	}
	return errors.Join(errs...)
}

type authSection struct {
	Issuer   string `env:"ISSUER,required"`
	Audience string `env:"AUDIENCE,required"`
}

type serviceConfig struct {
	DatabaseURL string      `env:"DATABASE_URL,required"`
	Log         logSection  `envPrefix:"LOG_"`
	GRPC        grpcSection `envPrefix:"GRPC_"`
	Auth        authSection `envPrefix:"AUTH_"`
}

// clearEnv unsets every variable the tests read, so a variable set on the
// developer's machine does not change the result. t.Setenv restores them.
func clearEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{
		"DATABASE_URL", "LOG_LEVEL", "GRPC_ADDR", "GRPC_SHUTDOWN_TIMEOUT",
		"ADMIN_GRPC_ADDR", "ADMIN_GRPC_SHUTDOWN_TIMEOUT", "AUTH_ISSUER", "AUTH_AUDIENCE",
		"MIN", "MAX", "SERVERS_0_SHUTDOWN_TIMEOUT", "LIMIT_TIMEOUT",
	} {
		t.Setenv(key, "")
		require.NoError(t, os.Unsetenv(key))
	}
}

func setValid(t *testing.T) {
	t.Helper()
	t.Setenv("DATABASE_URL", "postgres://localhost/catalog")
	t.Setenv("AUTH_ISSUER", "http://keycloak/realms/merch")
	t.Setenv("AUTH_AUDIENCE", "catalog")
}

func lines(err error) []string {
	return strings.Split(err.Error(), "\n")
}

func TestLoad_Valid(t *testing.T) {
	clearEnv(t)
	setValid(t)
	t.Setenv("GRPC_ADDR", ":6000")

	cfg, err := config.Load[serviceConfig]()

	require.NoError(t, err)
	assert.Equal(t, "postgres://localhost/catalog", cfg.DatabaseURL)
	assert.Equal(t, ":6000", cfg.GRPC.Addr)
	assert.Equal(t, "info", cfg.Log.Level, "envDefault")
	assert.Equal(t, 10*time.Second, cfg.GRPC.ShutdownTimeout, "envDefault")
}

func TestLoad_ReportsAllParseErrors(t *testing.T) {
	clearEnv(t)
	t.Setenv("GRPC_SHUTDOWN_TIMEOUT", "abc")
	t.Setenv("AUTH_AUDIENCE", "catalog")

	_, err := config.Load[serviceConfig]()

	require.Error(t, err)
	assert.Equal(t, []string{
		"DATABASE_URL: required variable is not set",
		`GRPC_SHUTDOWN_TIMEOUT: invalid value: time: invalid duration "abc"`,
		"AUTH_ISSUER: required variable is not set",
	}, lines(err))

	var notSet env.VarIsNotSetError
	require.ErrorAs(t, err, &notSet, "underlying env errors stay reachable")
}

func TestLoad_IncludesValidateErrors(t *testing.T) {
	clearEnv(t)
	t.Setenv("AUTH_ISSUER", "http://keycloak/realms/merch")
	t.Setenv("AUTH_AUDIENCE", "catalog")
	t.Setenv("LOG_LEVEL", "verbose")

	_, err := config.Load[serviceConfig]()

	require.Error(t, err)
	assert.Equal(t, []string{
		"DATABASE_URL: required variable is not set",
		`LOG_LEVEL: must be one of debug, info, warn, error, got "verbose"`,
	}, lines(err))
}

func TestLoad_PrefixesEveryLineOfValidate(t *testing.T) {
	clearEnv(t)
	setValid(t)
	t.Setenv("GRPC_ADDR", "localhost")
	t.Setenv("GRPC_SHUTDOWN_TIMEOUT", "0s")

	_, err := config.Load[serviceConfig]()

	require.Error(t, err)
	assert.Equal(t, []string{
		"GRPC_ADDR: must be host:port",
		"GRPC_SHUTDOWN_TIMEOUT: must be positive",
	}, lines(err))
}

func TestLoad_SkipsValidateOfSectionWithParseError(t *testing.T) {
	clearEnv(t)
	setValid(t)
	t.Setenv("GRPC_ADDR", "localhost")
	t.Setenv("GRPC_SHUTDOWN_TIMEOUT", "abc")
	t.Setenv("LOG_LEVEL", "verbose")

	_, err := config.Load[serviceConfig]()

	require.Error(t, err)
	assert.Equal(t, []string{
		`GRPC_SHUTDOWN_TIMEOUT: invalid value: time: invalid duration "abc"`,
		`LOG_LEVEL: must be one of debug, info, warn, error, got "verbose"`,
	}, lines(err))
}

type twoServers struct {
	GRPC      grpcSection `envPrefix:"GRPC_"`
	AdminGRPC grpcSection `envPrefix:"ADMIN_GRPC_"`
}

// The same field in two sections: the error names the variable that holds
// the bad value.
func TestLoad_NamesVariableOfDuplicateField(t *testing.T) {
	tests := []struct {
		name  string
		env   map[string]string
		lines []string
	}{
		{
			name: "second section",
			env:  map[string]string{"GRPC_SHUTDOWN_TIMEOUT": "10s", "ADMIN_GRPC_SHUTDOWN_TIMEOUT": "abc"},
			lines: []string{
				`ADMIN_GRPC_SHUTDOWN_TIMEOUT: invalid value: time: invalid duration "abc"`,
			},
		},
		{
			name: "first section",
			env:  map[string]string{"GRPC_SHUTDOWN_TIMEOUT": "def", "ADMIN_GRPC_SHUTDOWN_TIMEOUT": "10s"},
			lines: []string{
				`GRPC_SHUTDOWN_TIMEOUT: invalid value: time: invalid duration "def"`,
			},
		},
		{
			name: "both sections",
			env:  map[string]string{"GRPC_SHUTDOWN_TIMEOUT": "def", "ADMIN_GRPC_SHUTDOWN_TIMEOUT": "abc"},
			lines: []string{
				`GRPC_SHUTDOWN_TIMEOUT: invalid value: time: invalid duration "def"`,
				`ADMIN_GRPC_SHUTDOWN_TIMEOUT: invalid value: time: invalid duration "abc"`,
			},
		},
		{
			name: "first section unset",
			env:  map[string]string{"ADMIN_GRPC_SHUTDOWN_TIMEOUT": "abc"},
			lines: []string{
				`ADMIN_GRPC_SHUTDOWN_TIMEOUT: invalid value: time: invalid duration "abc"`,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clearEnv(t)
			for k, v := range tt.env {
				t.Setenv(k, v)
			}

			_, err := config.Load[twoServers]()

			require.Error(t, err)
			assert.Equal(t, tt.lines, lines(err))
		})
	}
}

type rootValidated struct {
	Min int `env:"MIN" envDefault:"1"`
	Max int `env:"MAX" envDefault:"10"`
}

func (c *rootValidated) Validate() error {
	if c.Min > c.Max {
		return errors.New("MIN: must not be greater than MAX")
	}
	return nil
}

func TestLoad_ValidatesRootWithPointerReceiver(t *testing.T) {
	clearEnv(t)
	t.Setenv("MIN", "20")

	_, err := config.Load[rootValidated]()

	require.Error(t, err)
	assert.Equal(t, []string{"MIN: must not be greater than MAX"}, lines(err))
}

type withSlice struct {
	Servers []grpcSection `envPrefix:"SERVERS_"`
	GRPC    grpcSection   `envPrefix:"GRPC_"`
}

// env parses fields in slices of structs, which Load cannot name. Their
// errors are reported as env gives them, not under the name of another
// variable with the same field, even when that variable is invalid too.
func TestLoad_KeepsEnvErrorOfUnnamedField(t *testing.T) {
	tests := []struct {
		name  string
		env   map[string]string
		lines []string
	}{
		{
			name: "other variable valid",
			env:  map[string]string{"SERVERS_0_SHUTDOWN_TIMEOUT": "abc"},
			lines: []string{
				`parse error on field "ShutdownTimeout" of type "time.Duration": unable to parse duration: time: invalid duration "abc"`,
			},
		},
		{
			name: "other variable invalid",
			env:  map[string]string{"SERVERS_0_SHUTDOWN_TIMEOUT": "abc", "GRPC_SHUTDOWN_TIMEOUT": "def"},
			lines: []string{
				`parse error on field "ShutdownTimeout" of type "time.Duration": unable to parse duration: time: invalid duration "abc"`,
				`GRPC_SHUTDOWN_TIMEOUT: invalid value: time: invalid duration "def"`,
			},
		},
		{
			name: "other variable unset",
			env:  map[string]string{"SERVERS_0_SHUTDOWN_TIMEOUT": "abc", "GRPC_ADDR": ":6000"},
			lines: []string{
				`parse error on field "ShutdownTimeout" of type "time.Duration": unable to parse duration: time: invalid duration "abc"`,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clearEnv(t)
			for k, v := range tt.env {
				t.Setenv(k, v)
			}

			_, err := config.Load[withSlice]()

			require.Error(t, err)
			assert.Equal(t, tt.lines, lines(err))
		})
	}
}

var errTooLong = errors.New("too long")

type limitSection struct {
	Timeout time.Duration `env:"TIMEOUT" envDefault:"1s"`
}

func (c limitSection) Validate() error {
	if c.Timeout > time.Minute {
		return fmt.Errorf("TIMEOUT: %w: %w", errTooLong, errors.New("must be at most 1m"))
	}
	return nil
}

type withLimit struct {
	Limit limitSection `envPrefix:"LIMIT_"`
}

// An error that wraps several errors but is not made with errors.Join keeps
// its own text.
func TestLoad_PrefixesWrappedErrorAsWhole(t *testing.T) {
	clearEnv(t)
	t.Setenv("LIMIT_TIMEOUT", "2m")

	_, err := config.Load[withLimit]()

	require.Error(t, err)
	assert.Equal(t, []string{"LIMIT_TIMEOUT: too long: must be at most 1m"}, lines(err))
	assert.ErrorIs(t, err, errTooLong)
}
