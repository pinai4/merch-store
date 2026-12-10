//go:build integration

package migrator_test

import (
	"embed"
	"io/fs"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/pinai4/merch-store/platform/migrator"
	"github.com/pinai4/merch-store/platform/testcontainers/pgtest"
)

//go:embed testdata
var testdata embed.FS

func TestUpAppliesMigrationsOnce(t *testing.T) {
	pool := startPostgres(t)
	migrations := migrationsDir(t, "valid")

	require.NoError(t, migrator.Up(t.Context(), pool, migrations))

	assert.True(t, tableExists(t, pool, "products"))
	assert.True(t, tableExists(t, pool, "variants"))
	assert.Equal(t, []int64{1, 2}, appliedVersions(t, pool))

	// The migrations create tables without IF NOT EXISTS: applying them again
	// would fail.
	require.NoError(t, migrator.Up(t.Context(), pool, migrations))

	assert.Equal(t, []int64{1, 2}, appliedVersions(t, pool))
}

func TestUpNamesFailedMigration(t *testing.T) {
	pool := startPostgres(t)

	err := migrator.Up(t.Context(), pool, migrationsDir(t, "broken"))

	require.Error(t, err)
	assert.Contains(t, err.Error(), "00002_broken.sql")
	assert.Equal(t, []int64{1}, appliedVersions(t, pool), "migrations before the failed one stay applied")
}

func TestUpConcurrentCalls(t *testing.T) {
	pool := startPostgres(t)
	migrations := migrationsDir(t, "valid")

	const calls = 3
	errs := make([]error, calls)
	var wg sync.WaitGroup
	for i := range calls {
		wg.Go(func() { errs[i] = migrator.Up(t.Context(), pool, migrations) })
	}
	wg.Wait()

	for i, err := range errs {
		require.NoError(t, err, "call %d", i)
	}
	assert.Equal(t, []int64{1, 2}, appliedVersions(t, pool))
}

// startPostgres starts an empty Postgres and returns a pool connected to it.
// It does not use [pgtest.Pool], which applies migrations: these tests apply
// them themselves.
func startPostgres(t *testing.T) *pgxpool.Pool {
	t.Helper()

	ctr, err := postgres.Run(t.Context(), pgtest.Image, postgres.BasicWaitStrategies())
	testcontainers.CleanupContainer(t, ctr)
	require.NoError(t, err, "start postgres container")

	dsn, err := ctr.ConnectionString(t.Context(), "sslmode=disable")
	require.NoError(t, err)

	pool, err := pgxpool.New(t.Context(), dsn)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	return pool
}

// migrationsDir returns testdata/<name> with the migration files at its root.
func migrationsDir(t *testing.T, name string) fs.FS {
	t.Helper()

	dir, err := fs.Sub(testdata, "testdata/"+name)
	require.NoError(t, err)

	return dir
}

func tableExists(t *testing.T, pool *pgxpool.Pool, name string) bool {
	t.Helper()

	var exists bool
	err := pool.QueryRow(t.Context(), "SELECT to_regclass($1) IS NOT NULL", name).Scan(&exists)
	require.NoError(t, err)

	return exists
}

// appliedVersions returns the versions recorded by goose, without its initial
// version 0, in the order they were applied.
func appliedVersions(t *testing.T, pool *pgxpool.Pool) []int64 {
	t.Helper()

	rows, err := pool.Query(t.Context(),
		"SELECT version_id FROM goose_db_version WHERE version_id > 0 AND is_applied ORDER BY id")
	require.NoError(t, err)

	var versions []int64
	for rows.Next() {
		var v int64
		require.NoError(t, rows.Scan(&v))
		versions = append(versions, v)
	}
	require.NoError(t, rows.Err())

	return versions
}
