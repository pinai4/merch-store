package app

import (
	"fmt"
	"time"

	"github.com/pinai4/merch-store/platform/auth"
	"github.com/pinai4/merch-store/platform/grpcx"
	"github.com/pinai4/merch-store/platform/logger"
)

// Config is the configuration of the catalog service, read from the
// environment by config.Load (docs/architecture/README.md §9). Tracing has
// no section: platform/otel reads the standard OTEL_* variables.
type Config struct {
	Log  logger.Config      `envPrefix:"LOG_"`
	GRPC grpcx.ServerConfig `envPrefix:"GRPC_"`
	Auth auth.Config        `envPrefix:"AUTH_"`

	// DatabaseURL is the connection string of the catalog database. It holds
	// the password, so it must not be logged.
	DatabaseURL string `env:"DATABASE_URL,required,notEmpty"`

	// ShutdownTimeout limits the whole shutdown: every step registered in
	// the closer runs within it.
	ShutdownTimeout time.Duration `env:"SHUTDOWN_TIMEOUT" envDefault:"15s"`
}

// Validate reports a shutdown timeout that does not leave time for the steps
// after the gRPC server, which may use all of GRPC_SHUTDOWN_TIMEOUT.
func (c Config) Validate() error {
	if c.ShutdownTimeout <= c.GRPC.ShutdownTimeout {
		return fmt.Errorf("SHUTDOWN_TIMEOUT: must be greater than GRPC_SHUTDOWN_TIMEOUT (%s), got %s",
			c.GRPC.ShutdownTimeout, c.ShutdownTimeout)
	}
	return nil
}
