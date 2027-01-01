package grpcx

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"runtime/debug"

	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/logging"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/recovery"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/selector"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
)

// Server is a gRPC server with the base interceptor chain, the health
// service and, when configured, server reflection. Create it with [NewServer].
type Server struct {
	cfg    ServerConfig
	log    *slog.Logger
	lis    net.Listener
	srv    *grpc.Server
	health *health.Server
}

// ServerOption changes how [NewServer] builds the server.
type ServerOption func(*serverOptions)

type serverOptions struct {
	unary []grpc.UnaryServerInterceptor
	lis   net.Listener
}

// WithUnaryInterceptors appends interceptors after the base chain, in the
// order given. Several calls append in call order.
func WithUnaryInterceptors(i ...grpc.UnaryServerInterceptor) ServerOption {
	return func(o *serverOptions) {
		o.unary = append(o.unary, i...)
	}
}

// WithListener makes [Server.Serve] accept connections on lis instead of
// listening on [ServerConfig.Addr]. Tests pass a bufconn listener.
func WithListener(lis net.Listener) ServerOption {
	return func(o *serverOptions) {
		o.lis = lis
	}
}

// NewServer returns a server that is not serving yet. Register the service's
// handlers on [Server.GRPC], then call [Server.Serve].
//
// cfg must be valid; config.Load checks it at startup. NewServer panics when
// cfg.Validate fails, because that is a mistake in the service's wiring.
func NewServer(cfg ServerConfig, log *slog.Logger, opts ...ServerOption) *Server {
	if err := cfg.Validate(); err != nil {
		panic("grpcx: invalid ServerConfig: " + err.Error())
	}
	var o serverOptions
	for _, opt := range opts {
		opt(&o)
	}

	chain := append([]grpc.UnaryServerInterceptor{
		selector.UnaryServerInterceptor(
			logging.UnaryServerInterceptor(slogAdapter(log), logging.WithLogOnEvents(logging.FinishCall)),
			selector.MatchFunc(notHealth),
		),
		recovery.UnaryServerInterceptor(recovery.WithRecoveryHandlerContext(recoveryHandler(log))),
	}, o.unary...)

	srv := grpc.NewServer(
		grpc.StatsHandler(otelgrpc.NewServerHandler()),
		grpc.ChainUnaryInterceptor(chain...),
	)
	hs := health.NewServer()
	healthpb.RegisterHealthServer(srv, hs)
	if cfg.Reflection {
		reflection.Register(srv)
	}

	return &Server{cfg: cfg, log: log, lis: o.lis, srv: srv, health: hs}
}

// GRPC returns the underlying server for registering handlers. Register
// them before [Server.Serve].
func (s *Server) GRPC() *grpc.Server {
	return s.srv
}

// Serve listens on [ServerConfig.Addr], or on the listener of [WithListener],
// switches health to SERVING and serves in the background. It returns nil
// when ctx is done, leaving the server running until [Server.Stop], and an
// error when the server cannot listen or stops serving on its own.
func (s *Server) Serve(ctx context.Context) error {
	lis := s.lis
	if lis == nil {
		var err error
		lis, err = (&net.ListenConfig{}).Listen(ctx, "tcp", s.cfg.Addr())
		if err != nil {
			return fmt.Errorf("grpcx: listen: %w", err)
		}
	}

	// Ignored by the health server once Stop has called Shutdown.
	s.health.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	s.log.InfoContext(ctx, "grpc server started", "addr", lis.Addr().String())

	errc := make(chan error, 1)
	go func() {
		errc <- s.srv.Serve(lis)
	}()

	select {
	case err := <-errc:
		if err != nil {
			return fmt.Errorf("grpcx: serve: %w", err)
		}
		return nil
	case <-ctx.Done():
		return nil
	}
}

// Stop switches health to NOT_SERVING and stops the server gracefully: it
// stops accepting connections and calls and waits for the running calls.
// When the deadline passes, the earlier of ctx's deadline and
// [ServerConfig.ShutdownTimeout], it closes all connections and returns the
// context's error. Its signature fits closer.Closer.Add.
func (s *Server) Stop(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, s.cfg.ShutdownTimeout)
	defer cancel()

	s.health.Shutdown()

	done := make(chan struct{})
	go func() {
		s.srv.GracefulStop()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		// Stop closes the connections and returns without waiting for the
		// handlers still running. GracefulStop keeps waiting for them, so
		// its goroutine is left to end when they return.
		s.srv.Stop()
		return fmt.Errorf("grpcx: graceful stop: %w", ctx.Err())
	}
}

// slogAdapter writes the log lines of the logging interceptor to log with
// the call's context, so the logger adds the trace context.
func slogAdapter(log *slog.Logger) logging.Logger {
	return logging.LoggerFunc(func(ctx context.Context, lvl logging.Level, msg string, fields ...any) {
		log.Log(ctx, slog.Level(lvl), msg, fields...)
	})
}

// notHealth excludes the health checks, which orchestrators call every few
// seconds, from the call log.
func notHealth(_ context.Context, c interceptors.CallMeta) bool {
	return c.Service != healthpb.Health_ServiceDesc.ServiceName
}

// recoveryHandler logs a panic with its stack and returns Internal without
// details to the client.
func recoveryHandler(log *slog.Logger) recovery.RecoveryHandlerFuncContext {
	return func(ctx context.Context, p any) error {
		// The same keys as the call log: service and method name apart.
		fullMethod, _ := grpc.Method(ctx)
		c := interceptors.NewServerCallMeta(fullMethod, nil, nil)
		log.ErrorContext(ctx, "panic in grpc handler",
			"grpc.service", c.Service,
			"grpc.method", c.Method,
			"panic", fmt.Sprint(p),
			"stack", string(debug.Stack()),
		)
		return status.Error(codes.Internal, "internal error")
	}
}
