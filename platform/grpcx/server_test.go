package grpcx_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/pinai4/merch-store/platform/grpcx"
	"github.com/pinai4/merch-store/platform/logger"
)

const (
	testService = "grpcx.test.TestService"
	testMethod  = "/" + testService + "/Call"
)

// testHandler serves testMethod by calling fn. The service is described by
// hand, so the tests need no proto.
type testHandler struct {
	fn func(ctx context.Context) error
}

var testServiceDesc = grpc.ServiceDesc{
	ServiceName: testService,
	HandlerType: (*any)(nil),
	Methods: []grpc.MethodDesc{{
		MethodName: "Call",
		Handler: func(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
			in := new(emptypb.Empty)
			if err := dec(in); err != nil {
				return nil, err
			}
			h := srv.(*testHandler)
			handler := func(ctx context.Context, _ any) (any, error) {
				if err := h.fn(ctx); err != nil {
					return nil, err
				}
				return &emptypb.Empty{}, nil
			}
			if interceptor == nil {
				return handler(ctx, in)
			}
			return interceptor(ctx, in, &grpc.UnaryServerInfo{Server: srv, FullMethod: testMethod}, handler)
		},
	}},
}

// syncBuffer is a bytes.Buffer safe for the server's goroutines and the
// test reading it.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

// lines decodes every JSON line written so far.
func (b *syncBuffer) lines(t *testing.T) []map[string]any {
	t.Helper()
	b.mu.Lock()
	s := b.buf.String()
	b.mu.Unlock()

	var out []map[string]any
	for line := range strings.Lines(s) {
		var m map[string]any
		require.NoError(t, json.Unmarshal([]byte(line), &m), "line: %s", line)
		out = append(out, m)
	}
	return out
}

// callLines returns the "finished call" lines of the call log.
func (b *syncBuffer) callLines(t *testing.T) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, l := range b.lines(t) {
		if l["msg"] == "finished call" {
			out = append(out, l)
		}
	}
	return out
}

type testServer struct {
	srv  *grpcx.Server
	conn *grpc.ClientConn
	logs *syncBuffer
}

func testConfig() grpcx.ServerConfig {
	return grpcx.ServerConfig{Host: "127.0.0.1", Port: 50051, ShutdownTimeout: 5 * time.Second}
}

// start serves a server built from cfg and opts, with handler on
// testMethod, over bufconn, and returns it with a client connection.
func start(t *testing.T, cfg grpcx.ServerConfig, handler func(context.Context) error, opts ...grpcx.ServerOption) *testServer {
	t.Helper()
	logs := &syncBuffer{}
	log := logger.New(logger.Config{Level: "debug", Format: "json"}, logs)

	lis := bufconn.Listen(1 << 20)
	srv := grpcx.NewServer(cfg, log, append(opts, grpcx.WithListener(lis))...)
	srv.GRPC().RegisterService(&testServiceDesc, &testHandler{fn: handler})

	ctx, cancel := context.WithCancel(t.Context())
	served := make(chan error, 1)
	go func() { served <- srv.Serve(ctx) }()
	t.Cleanup(func() {
		cancel()
		assert.NoError(t, <-served)
		_ = srv.Stop(context.Background()) //nolint:usetesting // t.Context is cancelled in Cleanup.
	})

	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return lis.DialContext(ctx)
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })

	return &testServer{srv: srv, conn: conn, logs: logs}
}

func (s *testServer) call(ctx context.Context) error {
	return s.conn.Invoke(ctx, testMethod, &emptypb.Empty{}, &emptypb.Empty{})
}

func ok(context.Context) error { return nil }

var (
	traceID = trace.TraceID{0x4b, 0xf9, 0x2f, 0x35, 0x77, 0xb3, 0x4d, 0xa6, 0xa3, 0xce, 0x92, 0x9d, 0x0e, 0x0e, 0x47, 0x36}
	spanID  = trace.SpanID{0x00, 0xf0, 0x67, 0xaa, 0x0b, 0xa9, 0x02, 0xb7}
)

// useTracing registers an SDK tracer provider and the W3C propagator
// globally, as otel.Setup does in a service, and restores the previous ones
// after the test.
func useTracing(t *testing.T) {
	t.Helper()
	prevTP, prevProp := otel.GetTracerProvider(), otel.GetTextMapPropagator()
	tp := sdktrace.NewTracerProvider()
	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.TraceContext{})
	t.Cleanup(func() {
		otel.SetTracerProvider(prevTP)
		otel.SetTextMapPropagator(prevProp)
		assert.NoError(t, tp.Shutdown(context.Background())) //nolint:usetesting // t.Context is cancelled in Cleanup.
	})
}

// tracedContext returns a context whose outgoing calls carry a traceparent
// header with traceID.
func tracedContext(t *testing.T) context.Context {
	t.Helper()
	return metadata.AppendToOutgoingContext(t.Context(),
		"traceparent", "00-"+traceID.String()+"-"+spanID.String()+"-01")
}

func TestHealthServing(t *testing.T) {
	s := start(t, testConfig(), ok)

	resp, err := healthpb.NewHealthClient(s.conn).Check(t.Context(), &healthpb.HealthCheckRequest{})
	require.NoError(t, err)
	assert.Equal(t, healthpb.HealthCheckResponse_SERVING, resp.GetStatus())
}

func TestPanicBecomesInternal(t *testing.T) {
	panics := true
	s := start(t, testConfig(), func(context.Context) error {
		if panics {
			panic("boom")
		}
		return nil
	})

	err := s.call(t.Context())
	require.Error(t, err)
	assert.Equal(t, codes.Internal, status.Code(err))
	assert.Equal(t, "internal error", status.Convert(err).Message(), "no panic details for the client")

	panics = false
	require.NoError(t, s.call(t.Context()), "the server keeps serving after a panic")

	var panicLine map[string]any
	for _, l := range s.logs.lines(t) {
		if l["msg"] == "panic in grpc handler" {
			panicLine = l
		}
	}
	require.NotNil(t, panicLine, "the panic is logged")
	assert.Equal(t, "boom", panicLine["panic"])
	assert.Equal(t, testService, panicLine["grpc.service"], "the same keys as the call log")
	assert.Equal(t, "Call", panicLine["grpc.method"])
	assert.Contains(t, panicLine["stack"], "server_test.go")

	calls := s.logs.callLines(t)
	require.Len(t, calls, 2)
	assert.Equal(t, "Internal", calls[0]["grpc.code"], "a panicking call is logged with its code")
	assert.Equal(t, "ERROR", calls[0]["level"])
}

func TestAppendedInterceptorRunsAfterBaseChain(t *testing.T) {
	useTracing(t)

	var seen trace.SpanContext
	appended := func(ctx context.Context, _ any, _ *grpc.UnaryServerInfo, _ grpc.UnaryHandler) (any, error) {
		seen = trace.SpanContextFromContext(ctx)
		panic("appended interceptor")
	}
	handlerCalled := false
	s := start(t, testConfig(), func(context.Context) error {
		handlerCalled = true
		return nil
	}, grpcx.WithUnaryInterceptors(appended))

	err := s.call(tracedContext(t))

	// After the stats handler: the server span is in the context.
	assert.Equal(t, traceID, seen.TraceID())
	// After recovery: its panic becomes Internal.
	assert.Equal(t, codes.Internal, status.Code(err))
	// After logging: the call is logged.
	calls := s.logs.callLines(t)
	require.Len(t, calls, 1)
	assert.Equal(t, "Internal", calls[0]["grpc.code"])
	assert.False(t, handlerCalled)
}

func TestCallLog(t *testing.T) {
	useTracing(t)
	s := start(t, testConfig(), ok)

	require.NoError(t, s.call(tracedContext(t)))
	_, err := healthpb.NewHealthClient(s.conn).Check(t.Context(), &healthpb.HealthCheckRequest{})
	require.NoError(t, err)

	calls := s.logs.callLines(t)
	require.Len(t, calls, 1, "health checks are not logged")
	line := calls[0]
	assert.Equal(t, "INFO", line["level"])
	assert.Equal(t, testService, line["grpc.service"])
	assert.Equal(t, "Call", line["grpc.method"])
	assert.Equal(t, "OK", line["grpc.code"])
	assert.Contains(t, line, "grpc.time_ms")
	assert.Equal(t, traceID.String(), line["trace_id"], "the log line carries the trace id of traceparent")
	assert.Contains(t, line, "span_id")
}

func TestStop(t *testing.T) {
	t.Run("switches health to NOT_SERVING and returns at the deadline while a call runs", func(t *testing.T) {
		cfg := testConfig()
		cfg.ShutdownTimeout = 200 * time.Millisecond
		started, release := make(chan struct{}), make(chan struct{})
		s := start(t, cfg, func(context.Context) error {
			close(started)
			<-release // ignores cancellation, like a stuck handler
			return nil
		})
		t.Cleanup(func() { close(release) }) // runs before the cleanup of start

		watch, err := healthpb.NewHealthClient(s.conn).Watch(t.Context(), &healthpb.HealthCheckRequest{})
		require.NoError(t, err)
		first, err := watch.Recv()
		require.NoError(t, err)
		require.Equal(t, healthpb.HealthCheckResponse_SERVING, first.GetStatus())

		callErr := make(chan error, 1)
		go func() { callErr <- s.call(t.Context()) }()
		<-started

		statuses := make(chan healthpb.HealthCheckResponse_ServingStatus, 1)
		go func() {
			if resp, err := watch.Recv(); err == nil {
				statuses <- resp.GetStatus()
			}
			close(statuses)
		}()

		begin := time.Now()
		err = s.srv.Stop(t.Context()) // no deadline: SHUTDOWN_TIMEOUT applies
		elapsed := time.Since(begin)

		require.ErrorIs(t, err, context.DeadlineExceeded)
		assert.GreaterOrEqual(t, elapsed, cfg.ShutdownTimeout)
		assert.Less(t, elapsed, cfg.ShutdownTimeout+time.Second)
		assert.Equal(t, healthpb.HealthCheckResponse_NOT_SERVING, <-statuses)
		assert.Equal(t, codes.Unavailable, status.Code(<-callErr), "the running call is cut off")
	})

	t.Run("the context deadline applies when it is earlier", func(t *testing.T) {
		started, release := make(chan struct{}), make(chan struct{})
		s := start(t, testConfig(), func(context.Context) error {
			close(started)
			<-release
			return nil
		})
		t.Cleanup(func() { close(release) })
		go func() { _ = s.call(t.Context()) }()
		<-started

		ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
		defer cancel()
		begin := time.Now()
		err := s.srv.Stop(ctx)

		require.ErrorIs(t, err, context.DeadlineExceeded)
		assert.Less(t, time.Since(begin), testConfig().ShutdownTimeout)
	})

	t.Run("returns nil when the running calls finish in time", func(t *testing.T) {
		started := make(chan struct{})
		s := start(t, testConfig(), func(context.Context) error {
			close(started)
			time.Sleep(50 * time.Millisecond)
			return nil
		})
		callErr := make(chan error, 1)
		go func() { callErr <- s.call(t.Context()) }()
		<-started

		require.NoError(t, s.srv.Stop(t.Context()))
		assert.NoError(t, <-callErr, "the running call completes")
	})
}

func TestReflection(t *testing.T) {
	const reflectionService = "grpc.reflection.v1.ServerReflection"
	log := logger.New(logger.Config{Level: "info", Format: "json"}, &bytes.Buffer{})

	tests := []struct {
		name    string
		enabled bool
	}{
		{"enabled", true},
		{"disabled", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := testConfig()
			cfg.Reflection = tt.enabled
			services := grpcx.NewServer(cfg, log).GRPC().GetServiceInfo()

			assert.Contains(t, services, healthpb.Health_ServiceDesc.ServiceName, "health is always registered")
			if tt.enabled {
				assert.Contains(t, services, reflectionService)
			} else {
				assert.NotContains(t, services, reflectionService)
			}
		})
	}
}

func TestNewServerPanicsOnInvalidConfig(t *testing.T) {
	log := logger.New(logger.Config{Level: "info", Format: "json"}, &bytes.Buffer{})
	assert.PanicsWithValue(t,
		"grpcx: invalid ServerConfig: PORT: must be between 1 and 65535, got 0",
		func() { grpcx.NewServer(grpcx.ServerConfig{ShutdownTimeout: time.Second}, log) })
}

func TestServeFailsWhenItCannotListen(t *testing.T) {
	busy, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = busy.Close() })

	cfg := testConfig()
	cfg.Port = busy.Addr().(*net.TCPAddr).Port
	srv := grpcx.NewServer(cfg, logger.New(logger.Config{Level: "info", Format: "json"}, &bytes.Buffer{}))

	err = srv.Serve(t.Context())
	require.Error(t, err)
	var opErr *net.OpError
	assert.ErrorAs(t, err, &opErr)
}
