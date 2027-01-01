//go:build integration

package app_test

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"

	"github.com/pinai4/merch-store/services/catalog/internal/app"

	catalogv1 "github.com/pinai4/merch-store/contracts/gen/go/proto/merch/catalog/v1"
	"github.com/pinai4/merch-store/platform/auth"
	"github.com/pinai4/merch-store/platform/grpcx"
	"github.com/pinai4/merch-store/platform/logger"
	"github.com/pinai4/merch-store/platform/testcontainers/pgtest"
)

// TestApp starts the service on an empty database and a free port, calls it as
// a client would and stops it by cancelling the context, as SIGINT does. Then
// it starts the service again on the same database.
func TestApp(t *testing.T) {
	t.Setenv("OTEL_TRACES_EXPORTER", "none")
	cfg := newConfig(t, startPostgres(t))

	stop := startApp(t, cfg)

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

	t.Run("public methods pass auth", func(t *testing.T) {
		catalog := catalogv1.NewCatalogServiceClient(conn)

		// The database has no products.
		resp, err := catalog.ListProducts(t.Context(), &catalogv1.ListProductsRequest{})
		require.NoError(t, err)
		assert.Empty(t, resp.GetProducts())
		assert.Zero(t, resp.GetTotalSize())

		_, err = catalog.GetProduct(t.Context(), &catalogv1.GetProductRequest{Id: "01980a5c-1c00-7000-8000-000000000001"})
		assert.Equal(t, codes.NotFound, status.Code(err))

		variants, err := catalog.GetVariants(t.Context(), &catalogv1.GetVariantsRequest{Skus: []string{"NOPE"}})
		require.NoError(t, err)
		assert.Empty(t, variants.GetVariants())
	})

	t.Run("a malformed product id is InvalidArgument", func(t *testing.T) {
		catalog := catalogv1.NewCatalogServiceClient(conn)

		_, err := catalog.GetProduct(t.Context(), &catalogv1.GetProductRequest{Id: "1"})
		assert.Equal(t, codes.InvalidArgument, status.Code(err))
	})

	t.Run("a negative page is InvalidArgument", func(t *testing.T) {
		catalog := catalogv1.NewCatalogServiceClient(conn)

		_, err := catalog.ListProducts(t.Context(), &catalogv1.ListProductsRequest{Page: -1})
		assert.Equal(t, codes.InvalidArgument, status.Code(err))
	})

	t.Run("no SKU is InvalidArgument", func(t *testing.T) {
		catalog := catalogv1.NewCatalogServiceClient(conn)

		_, err := catalog.GetVariants(t.Context(), &catalogv1.GetVariantsRequest{})
		assert.Equal(t, codes.InvalidArgument, status.Code(err))
	})

	stop()
	first := appliedMigrations(t, cfg.DatabaseURL)
	assert.NotEmpty(t, first, "the first start applies the migrations")

	startApp(t, cfg)()
	assert.Equal(t, first, appliedMigrations(t, cfg.DatabaseURL), "the second start applies nothing")
}

// startApp builds and runs the service. stop cancels its context and waits for
// a clean stop.
func startApp(t *testing.T, cfg app.Config) (stop func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	a, err := app.New(ctx, cfg)
	require.NoError(t, err)

	runErr := make(chan error, 1)
	go func() { runErr <- a.Run(ctx) }()

	return func() {
		t.Helper()
		cancel()
		select {
		case err := <-runErr:
			require.NoError(t, err)
		case <-time.After(15 * time.Second):
			t.Fatal("Run did not return after the context was cancelled")
		}
	}
}

// newConfig returns the configuration of a service that uses the database at
// databaseURL and an empty set of token signing keys.
func newConfig(t *testing.T, databaseURL string) app.Config {
	t.Helper()
	jwks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"keys":[]}`))
	}))
	t.Cleanup(jwks.Close)

	return app.Config{
		Log: logger.Config{Level: "error", Format: "text"},
		GRPC: grpcx.ServerConfig{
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
		DatabaseURL:     databaseURL,
		ShutdownTimeout: 10 * time.Second,
	}
}

// startPostgres starts an empty Postgres and returns its connection string. It
// does not use [pgtest.Pool], which applies migrations: here the service does.
func startPostgres(t *testing.T) string {
	t.Helper()
	ctr, err := postgres.Run(t.Context(), pgtest.Image, postgres.BasicWaitStrategies())
	testcontainers.CleanupContainer(t, ctr)
	require.NoError(t, err, "start postgres container")

	dsn, err := ctr.ConnectionString(t.Context(), "sslmode=disable")
	require.NoError(t, err)
	return dsn
}

// appliedMigrations returns the rows goose recorded, with the time each
// migration was applied.
func appliedMigrations(t *testing.T, databaseURL string) []string {
	t.Helper()
	conn, err := pgx.Connect(t.Context(), databaseURL)
	require.NoError(t, err)
	defer func() { _ = conn.Close(context.WithoutCancel(t.Context())) }()

	rows, err := conn.Query(t.Context(), "SELECT m::text FROM goose_db_version m WHERE version_id > 0 ORDER BY id")
	require.NoError(t, err)
	applied, err := pgx.CollectRows(rows, pgx.RowTo[string])
	require.NoError(t, err)
	return applied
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
