//go:build integration

package seed_test

import (
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/pinai4/merch-store/services/catalog/internal/app/seed"

	"github.com/pinai4/merch-store/platform/testcontainers/pgtest"
)

// TestRun loads the demo data twice, starting from an empty database, as
// running `task catalog:seed` again does.
func TestRun(t *testing.T) {
	cfg := seed.Config{DatabaseURL: startPostgres(t)}
	pool, err := pgxpool.New(t.Context(), cfg.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	require.NoError(t, seed.Run(t.Context(), cfg))
	products, variants := tableRows(t, pool, "products"), tableRows(t, pool, "variants")
	assert.Len(t, products, 15)

	var withoutVariants int
	err = pool.QueryRow(t.Context(), `
		SELECT count(*) FROM products p
		WHERE NOT EXISTS (SELECT FROM variants v WHERE v.product_id = p.id)`).Scan(&withoutVariants)
	require.NoError(t, err)
	assert.Zero(t, withoutVariants, "every product has a variant")

	require.NoError(t, seed.Run(t.Context(), cfg))
	assert.Equal(t, products, tableRows(t, pool, "products"))
	assert.Equal(t, variants, tableRows(t, pool, "variants"))

	t.Run("a failure leaves no partial data", func(t *testing.T) {
		// The constraint rejects every variant, after the products are inserted.
		_, err := pool.Exec(t.Context(), `
			TRUNCATE products, variants;
			ALTER TABLE variants ADD CONSTRAINT reject_all CHECK (false);`)
		require.NoError(t, err)

		require.ErrorContains(t, seed.Run(t.Context(), cfg), "reject_all")
		assert.Empty(t, tableRows(t, pool, "products"))
	})
}

// startPostgres starts an empty Postgres and returns its connection string. It
// does not use [pgtest.Pool], which applies migrations: here the seed does.
func startPostgres(t *testing.T) string {
	t.Helper()
	ctr, err := postgres.Run(t.Context(), pgtest.Image, postgres.BasicWaitStrategies())
	testcontainers.CleanupContainer(t, ctr)
	require.NoError(t, err, "start postgres container")

	dsn, err := ctr.ConnectionString(t.Context(), "sslmode=disable")
	require.NoError(t, err)
	return dsn
}

// tableRows returns every row of table as text, in a stable order.
func tableRows(t *testing.T, pool *pgxpool.Pool, table string) []string {
	t.Helper()
	rows, err := pool.Query(t.Context(), "SELECT t::text FROM "+pgx.Identifier{table}.Sanitize()+" t ORDER BY 1")
	require.NoError(t, err)
	got, err := pgx.CollectRows(rows, pgx.RowTo[string])
	require.NoError(t, err)
	return got
}
