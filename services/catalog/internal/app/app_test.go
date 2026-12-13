package app

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"

	"github.com/pinai4/merch-store/platform/auth"
	"github.com/pinai4/merch-store/platform/closer"
	"github.com/pinai4/merch-store/platform/grpcx"
	"github.com/pinai4/merch-store/platform/logger"
	catalogv1 "github.com/pinai4/merch-store/shared/gen/go/proto/merch/catalog/v1"
)

// TestApp starts the service on a free port, calls it as a client would and
// stops it by cancelling the context, as SIGINT does.
func TestApp(t *testing.T) {
	t.Setenv("OTEL_TRACES_EXPORTER", "none")
	jwks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"keys":[]}`))
	}))
	t.Cleanup(jwks.Close)

	cfg := Config{
		Log: logger.Config{Level: "error", Format: "text"},
		GRPC: grpcx.Config{
			Host:            "127.0.0.1",
			Port:            freePort(t),
			ShutdownTimeout: 5 * time.Second,
		},
		Auth: auth.Config{
			IssuerURL:           "http://auth.test/realms/merch",
			Audience:            "merch-api",
			JWKSURL:             jwks.URL,
			JWKSRefreshInterval: time.Hour,
		},
		ShutdownTimeout: 10 * time.Second,
	}

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	a, err := New(ctx, cfg)
	require.NoError(t, err)

	runErr := make(chan error, 1)
	go func() { runErr <- a.Run(ctx) }()

	conn, err := grpc.NewClient(cfg.GRPC.Addr(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })

	t.Run("health is SERVING", func(t *testing.T) {
		health := healthpb.NewHealthClient(conn)
		require.EventuallyWithT(t, func(c *assert.CollectT) {
			resp, err := health.Check(t.Context(), &healthpb.HealthCheckRequest{})
			require.NoError(c, err)
			assert.Equal(c, healthpb.HealthCheckResponse_SERVING, resp.GetStatus())
		}, 5*time.Second, 20*time.Millisecond)
	})

	t.Run("public methods pass auth and are not implemented yet", func(t *testing.T) {
		catalog := catalogv1.NewCatalogServiceClient(conn)

		_, err := catalog.ListProducts(t.Context(), &catalogv1.ListProductsRequest{})
		assert.Equal(t, codes.Unimplemented, status.Code(err))

		_, err = catalog.GetProduct(t.Context(), &catalogv1.GetProductRequest{Id: "1"})
		assert.Equal(t, codes.Unimplemented, status.Code(err))
	})

	cancel()
	select {
	case err := <-runErr:
		require.NoError(t, err)
	case <-time.After(15 * time.Second):
		t.Fatal("Run did not return after the context was cancelled")
	}
}

func TestRun(t *testing.T) {
	// blocking is a component that runs until its context is done.
	blocking := func(stopped *bool) component {
		return component{name: "blocking", serve: func(ctx context.Context) error {
			<-ctx.Done()
			*stopped = true
			return nil
		}}
	}
	// newApp returns an App with comps and a shutdown step that records it ran.
	newApp := func(closed *bool, comps ...component) *App {
		c := closer.New(5 * time.Second)
		c.Add("step", func(context.Context) error { *closed = true; return nil })
		return &App{log: slog.New(slog.DiscardHandler), closer: c, components: comps}
	}

	t.Run("a failing component stops the others and its error is returned", func(t *testing.T) {
		var stopped, closed bool
		failing := component{name: "failing", serve: func(context.Context) error {
			return errors.New("cannot listen")
		}}
		a := newApp(&closed, blocking(&stopped), failing)

		err := a.Run(t.Context())

		require.EqualError(t, err, "failing: cannot listen")
		assert.True(t, stopped, "the other component is stopped")
		assert.True(t, closed, "the shutdown steps run")
	})

	t.Run("cancelling the context stops every component cleanly", func(t *testing.T) {
		var stoppedA, stoppedB, closed bool
		a := newApp(&closed, blocking(&stoppedA), blocking(&stoppedB))
		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		require.NoError(t, a.Run(ctx))
		assert.True(t, stoppedA)
		assert.True(t, stoppedB)
		assert.True(t, closed)
	})
}

// freePort returns a TCP port that was free a moment ago.
func freePort(t *testing.T) int {
	t.Helper()
	lis, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	port := lis.Addr().(*net.TCPAddr).Port
	require.NoError(t, lis.Close())
	return port
}
