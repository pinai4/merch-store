//go:build integration

package app_test

import (
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pinai4/merch-store/services/catalog/internal/app"
	"github.com/pinai4/merch-store/services/catalog/internal/seed"
)

// TestSeed loads the demo data twice, starting from an empty database, as
// running `task catalog:seed` again does.
func TestSeed(t *testing.T) {
	databaseURL := startPostgres(t)
	pool, err := pgxpool.New(t.Context(), databaseURL)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	require.NoError(t, app.Seed(t.Context(), databaseURL, seed.Demo))
	products, variants := tableRows(t, pool, "products"), tableRows(t, pool, "variants")
	assert.Len(t, products, 3)

	var withoutVariants int
	err = pool.QueryRow(t.Context(), `
		SELECT count(*) FROM products p
		WHERE NOT EXISTS (SELECT FROM variants v WHERE v.product_id = p.id)`).Scan(&withoutVariants)
	require.NoError(t, err)
	assert.Zero(t, withoutVariants, "every product has a variant")

	require.NoError(t, app.Seed(t.Context(), databaseURL, seed.Demo))
	assert.Equal(t, products, tableRows(t, pool, "products"))
	assert.Equal(t, variants, tableRows(t, pool, "variants"))

	t.Run("a failing statement rolls back the ones before it", func(t *testing.T) {
		err := app.Seed(t.Context(), databaseURL, "DELETE FROM variants; SELECT 1/0;")

		require.ErrorContains(t, err, "seed: ")
		assert.Equal(t, variants, tableRows(t, pool, "variants"))
	})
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
