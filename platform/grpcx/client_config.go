package grpcx

import (
	"errors"
	"fmt"
	"net"
	"strconv"
	"time"
)

// ClientConfig is the configuration section of a client connection to
// another service. The service embeds it with a prefix named after the
// upstream, such as envPrefix:"CATALOG_".
type ClientConfig struct {
	// Addr is the host:port address of the upstream, such as catalog:50051.
	// The host is resolved with DNS.
	Addr string `env:"ADDR,required"`
	// Timeout is the longest time a unary call takes. An earlier deadline of
	// the caller's context applies instead.
	Timeout time.Duration `env:"TIMEOUT" envDefault:"3s"`
}

// Validate reports an address that is not host:port with a port in 1–65535
// and a timeout that is not positive. config.Load calls it after parsing and
// adds the section prefix to the messages.
func (c ClientConfig) Validate() error {
	var errs []error
	if !validAddr(c.Addr) {
		errs = append(errs, fmt.Errorf("ADDR: must be host:port with a port between 1 and 65535, got %q", c.Addr))
	}
	if c.Timeout <= 0 {
		errs = append(errs, fmt.Errorf("TIMEOUT: must be positive, got %s", c.Timeout))
	}
	return errors.Join(errs...)
}

func validAddr(addr string) bool {
	host, port, err := net.SplitHostPort(addr)
	if err != nil || host == "" {
		return false
	}
	p, err := strconv.Atoi(port)
	return err == nil && p >= 1 && p <= 65535
}
