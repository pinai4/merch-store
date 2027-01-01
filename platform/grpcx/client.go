package grpcx

import (
	"context"
	"fmt"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/backoff"
	"google.golang.org/grpc/credentials/insecure"
)

const (
	// maxReconnectDelay limits the pause between attempts to connect. Calls
	// fail during the pause, also when the upstream is already back, and the
	// default of grpc-go is two minutes.
	maxReconnectDelay = 5 * time.Second
	// minConnectTimeout is the default of grpc-go, which
	// grpc.WithConnectParams would otherwise replace with zero.
	minConnectTimeout = 20 * time.Second
)

// Client is a client connection to another service. Create it with
// [NewClient].
type Client struct {
	conn *grpc.ClientConn
}

// NewClient returns a connection to the service at [ClientConfig.Addr]. It
// does no I/O: the first call connects, so the upstream may be down.
//
// cfg must be valid; config.Load checks it at startup. NewClient panics when
// cfg.Validate fails, because that is a mistake in the service's wiring.
func NewClient(cfg ClientConfig) (*Client, error) {
	if err := cfg.Validate(); err != nil {
		panic("grpcx: invalid ClientConfig: " + err.Error())
	}
	conn, err := grpc.NewClient("dns:///"+cfg.Addr, dialOptions(cfg)...)
	if err != nil {
		return nil, fmt.Errorf("grpcx: new client: %w", err)
	}
	return &Client{conn: conn}, nil
}

// Conn returns the connection for the constructor of a generated client.
func (c *Client) Conn() grpc.ClientConnInterface {
	return c.conn
}

// Close closes the connection; running calls fail with Canceled. It does not
// wait, so it ignores its context. Its signature fits closer.Closer.Add.
func (c *Client) Close(context.Context) error {
	if err := c.conn.Close(); err != nil {
		return fmt.Errorf("grpcx: close client: %w", err)
	}
	return nil
}

func dialOptions(cfg ClientConfig) []grpc.DialOption {
	reconnect := backoff.DefaultConfig
	reconnect.MaxDelay = maxReconnectDelay

	return []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithStatsHandler(otelgrpc.NewClientHandler()),
		grpc.WithChainUnaryInterceptor(timeoutInterceptor(cfg.Timeout)),
		grpc.WithConnectParams(grpc.ConnectParams{Backoff: reconnect, MinConnectTimeout: minConnectTimeout}),
		// The default policy, pick_first, sends every call to one address.
		grpc.WithDefaultServiceConfig(`{"loadBalancingConfig":[{"round_robin":{}}]}`),
		// Ignores only a service config from DNS TXT records, which would
		// replace the default one above.
		grpc.WithDisableServiceConfig(),
	}
}

// timeoutInterceptor limits a call to timeout. context.WithTimeout keeps an
// earlier deadline of the caller.
func timeoutInterceptor(timeout time.Duration) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		ctx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		return invoker(ctx, method, req, reply, cc, opts...)
	}
}
