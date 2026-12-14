//go:build integration

package seed_test

import (
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pinai4/merch-store/services/catalog/migrations"

	"github.com/pinai4/merch-store/platform/testcontainers/pgtest"
)

// TestDemoSeed runs seed/demo.sql twice, as running `task catalog:seed` again
// does.
func TestDemoSeed(t *testing.T) {
	demo, err := os.ReadFile("../../seed/demo.sql")
	require.NoError(t, err)
	pool := pgtest.Pool(t, migrations.FS)

	_, err = pool.Exec(t.Context(), string(demo))
	require.NoError(t, err)
	products, variants := tableRows(t, pool, "products"), tableRows(t, pool, "variants")
	assert.Len(t, products, 3)
	assert.NotEmpty(t, variants)

	var withoutVariants int
	err = pool.QueryRow(t.Context(), `
		SELECT count(*) FROM products p
		WHERE NOT EXISTS (SELECT FROM variants v WHERE v.product_id = p.id)`).Scan(&withoutVariants)
	require.NoError(t, err)
	assert.Zero(t, withoutVariants, "every product has a variant")

	_, err = pool.Exec(t.Context(), string(demo))
	require.NoError(t, err)
	assert.Equal(t, products, tableRows(t, pool, "products"))
	assert.Equal(t, variants, tableRows(t, pool, "variants"))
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
