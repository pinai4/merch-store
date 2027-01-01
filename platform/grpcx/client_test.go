package grpcx_test

import (
	"context"
	"log/slog"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/pinai4/merch-store/platform/grpcx"
)

// listen returns a TCP listener on addr. The client tests use TCP and not
// bufconn, so that they go through the dns:/// target of the client.
func listen(t *testing.T, addr string) net.Listener {
	t.Helper()
	lis, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", addr)
	require.NoError(t, err)
	return lis
}

// serveUpstream serves handler on testMethod over lis until the test ends.
func serveUpstream(t *testing.T, lis net.Listener, handler func(context.Context) error) {
	t.Helper()
	srv := grpcx.NewServer(testConfig(), slog.New(slog.DiscardHandler), grpcx.WithListener(lis))
	srv.GRPC().RegisterService(&testServiceDesc, &testHandler{fn: handler})

	ctx, cancel := context.WithCancel(t.Context())
	served := make(chan error, 1)
	go func() { served <- srv.Serve(ctx) }()
	t.Cleanup(func() {
		cancel()
		assert.NoError(t, <-served)
		_ = srv.Stop(context.Background()) //nolint:usetesting // t.Context is cancelled in Cleanup.
	})
}

func newClient(t *testing.T, addr string, timeout time.Duration) *grpcx.Client {
	t.Helper()
	c, err := grpcx.NewClient(grpcx.ClientConfig{Addr: addr, Timeout: timeout})
	require.NoError(t, err)
	t.Cleanup(func() { _ = c.Close(context.Background()) }) //nolint:usetesting // t.Context is cancelled in Cleanup.
	return c
}

func callUpstream(ctx context.Context, c *grpcx.Client, opts ...grpc.CallOption) error {
	return c.Conn().Invoke(ctx, testMethod, &emptypb.Empty{}, &emptypb.Empty{}, opts...)
}

// closedAddr returns an address that nothing listens on.
func closedAddr(t *testing.T) string {
	t.Helper()
	lis := listen(t, "127.0.0.1:0")
	require.NoError(t, lis.Close())
	return lis.Addr().String()
}

func TestClientCall(t *testing.T) {
	lis := listen(t, "127.0.0.1:0")
	called := false
	serveUpstream(t, lis, func(context.Context) error {
		called = true
		return nil
	})

	require.NoError(t, callUpstream(t.Context(), newClient(t, lis.Addr().String(), 5*time.Second)))
	assert.True(t, called)
}

func TestClientTimeout(t *testing.T) {
	const (
		short = 200 * time.Millisecond
		long  = time.Minute
		// Generous bound for slow CI runners; far below long.
		bound = 10 * time.Second
	)
	lis := listen(t, "127.0.0.1:0")
	serveUpstream(t, lis, func(ctx context.Context) error {
		<-ctx.Done()
		return ctx.Err()
	})

	tests := []struct {
		name           string
		timeout        time.Duration
		callerDeadline time.Duration // 0: none
	}{
		{"the default timeout applies without a deadline", short, 0},
		{"the default timeout applies with a later deadline", short, long},
		{"an earlier deadline of the caller applies", long, short},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newClient(t, lis.Addr().String(), tt.timeout)

			begin := time.Now() // before the caller's deadline starts to run
			ctx := t.Context()
			if tt.callerDeadline > 0 {
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, tt.callerDeadline)
				defer cancel()
			}
			err := callUpstream(ctx, c)
			elapsed := time.Since(begin)

			assert.Equal(t, codes.DeadlineExceeded, status.Code(err))
			assert.GreaterOrEqual(t, elapsed, short)
			assert.Less(t, elapsed, bound)
		})
	}
}

func TestClientUpstreamDown(t *testing.T) {
	const timeout = 10 * time.Second
	addr := closedAddr(t)
	c := newClient(t, addr, timeout) // does not fail: the connection is lazy

	begin := time.Now()
	err := callUpstream(t.Context(), c)
	assert.Equal(t, codes.Unavailable, status.Code(err))
	assert.Less(t, time.Since(begin), timeout)

	// The same client works once the upstream is up.
	serveUpstream(t, listen(t, addr), ok)
	assert.NoError(t, callUpstream(t.Context(), c, grpc.WaitForReady(true)))
}

func TestClientPropagatesTrace(t *testing.T) {
	useTracing(t)
	lis := listen(t, "127.0.0.1:0")
	var seen trace.SpanContext
	serveUpstream(t, lis, func(ctx context.Context) error {
		seen = trace.SpanContextFromContext(ctx)
		return nil
	})
	c := newClient(t, lis.Addr().String(), 5*time.Second)

	ctx, span := otel.Tracer("test").Start(t.Context(), "caller")
	defer span.End()
	require.NoError(t, callUpstream(ctx, c))

	require.True(t, span.SpanContext().IsValid())
	assert.Equal(t, span.SpanContext().TraceID(), seen.TraceID())
}

func TestClientClose(t *testing.T) {
	c, err := grpcx.NewClient(grpcx.ClientConfig{Addr: closedAddr(t), Timeout: time.Second})
	require.NoError(t, err)

	require.NoError(t, c.Close(t.Context()))
	assert.Equal(t, codes.Canceled, status.Code(callUpstream(t.Context(), c)))
}

func TestNewClientPanicsOnInvalidConfig(t *testing.T) {
	assert.PanicsWithValue(t,
		`grpcx: invalid ClientConfig: ADDR: must be host:port with a port between 1 and 65535, got ""`,
		func() { _, _ = grpcx.NewClient(grpcx.ClientConfig{Timeout: time.Second}) })
}
