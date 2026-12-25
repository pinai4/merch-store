package pgtest

import (
	"io/fs"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/pinai4/merch-store/platform/migrator"
)

// Image is the Postgres image of the integration tests: the one [Pool] starts,
// and the one tests that need a database without migrations start themselves.
// It is the only copy of the tag in Go code. Keep it equal to the image of the
// postgres service in deploy/compose/compose.yaml and to image.tag in
// deploy/helm/postgres/values.yaml, and change the three together
// (docs/process/dependencies.md).
const Image = "postgres:19.0-alpine"

// Pool starts an empty Postgres database, applies migrations to it with
// [migrator.Up] and returns a pool connected to it. The migration files are
// at the root of migrations.
//
// The pool is closed and the database removed when the test and its subtests
// finish. Pool fails the test when Docker is not available, the database does
// not start or a migration fails.
func Pool(t testing.TB, migrations fs.FS) *pgxpool.Pool {
	t.Helper()

	requireDocker(t)

	ctr, err := postgres.Run(t.Context(), Image,
		postgres.BasicWaitStrategies(),
		// The module already sets fsync=off. Durability is not needed for a
		// test database that is thrown away.
		testcontainers.WithCmdArgs("-c", "synchronous_commit=off", "-c", "full_page_writes=off"),
	)
	// Registered before the error check: a container that started but did not
	// become ready is removed too.
	testcontainers.CleanupContainer(t, ctr)
	if err != nil {
		t.Fatalf("pgtest: start postgres container: %v", err)
	}

	dsn, err := ctr.ConnectionString(t.Context(), "sslmode=disable")
	if err != nil {
		t.Fatalf("pgtest: postgres connection string: %v", err)
	}

	pool, err := pgxpool.New(t.Context(), dsn)
	if err != nil {
		t.Fatalf("pgtest: connect to postgres: %v", err)
	}
	// Registered after the container cleanup, so it runs before it: the pool
	// is closed while the database is still up.
	t.Cleanup(pool.Close)

	if err := migrator.Up(t.Context(), pool, migrations); err != nil {
		t.Fatalf("pgtest: %v", err)
	}

	return pool
}

// requireDocker fails the test when the Docker daemon cannot be reached.
// Without this check the failure surfaces as a low-level client error, or as
// a panic when no Docker host can be found at all.
func requireDocker(t testing.TB) {
	t.Helper()

	provider, err := testcontainers.NewDockerProvider()
	if err == nil {
		// Health closes the provider.
		err = provider.Health(t.Context())
	}
	if err != nil {
		t.Fatalf("pgtest: Docker is not available; integration tests need a running Docker daemon: %v", err)
	}
}
