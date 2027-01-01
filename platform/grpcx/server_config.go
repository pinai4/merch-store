package grpcx

import (
	"errors"
	"fmt"
	"net"
	"strconv"
	"time"
)

// ServerConfig is the gRPC server section of a service's configuration. The
// service embeds it with envPrefix:"GRPC_".
type ServerConfig struct {
	// Host is the address the server listens on. 0.0.0.0 listens on all
	// interfaces.
	Host string `env:"HOST" envDefault:"0.0.0.0"`
	// Port is the TCP port the server listens on. It has no default: every
	// service listens on its own port.
	Port int `env:"PORT,required"`
	// Reflection registers the gRPC server reflection service, for tools
	// such as grpcurl.
	Reflection bool `env:"REFLECTION" envDefault:"false"`
	// ShutdownTimeout is the longest time [Server.Stop] waits for running
	// calls before it closes the connections.
	ShutdownTimeout time.Duration `env:"SHUTDOWN_TIMEOUT" envDefault:"10s"`
}

// Validate reports a port outside 1–65535 and a shutdown timeout that is not
// positive. config.Load calls it after parsing and adds the section prefix
// to the messages.
func (c ServerConfig) Validate() error {
	var errs []error
	if c.Port < 1 || c.Port > 65535 {
		errs = append(errs, fmt.Errorf("PORT: must be between 1 and 65535, got %d", c.Port))
	}
	if c.ShutdownTimeout <= 0 {
		errs = append(errs, fmt.Errorf("SHUTDOWN_TIMEOUT: must be positive, got %s", c.ShutdownTimeout))
	}
	return errors.Join(errs...)
}

// Addr returns the host:port address the server listens on.
func (c ServerConfig) Addr() string {
	return net.JoinHostPort(c.Host, strconv.Itoa(c.Port))
}
