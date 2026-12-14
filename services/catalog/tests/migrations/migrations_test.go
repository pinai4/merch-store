//go:build integration

package migrations_test

import (
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pinai4/merch-store/services/catalog/migrations"

	"github.com/pinai4/merch-store/platform/testcontainers/pgtest"
)

const productID = "01980a5c-1c00-7000-8000-00000000000a"

func TestMigrations(t *testing.T) {
	// Pool applies the migrations to an empty database.
	pool := pgtest.Pool(t, migrations.FS)

	t.Run("create the columns of the catalog model", func(t *testing.T) {
		rows, err := pool.Query(t.Context(), `
			SELECT table_name || '.' || column_name || ' ' || data_type
			FROM information_schema.columns
			WHERE table_schema = 'public' AND table_name <> 'goose_db_version'`)
		require.NoError(t, err)
		columns, err := pgx.CollectRows(rows, pgx.RowTo[string])
		require.NoError(t, err)

		// The whole list: money is in integer cents and no column has a
		// floating-point type.
		assert.ElementsMatch(t, []string{
			"products.id uuid",
			"products.title text",
			"products.description text",
			"products.created_at timestamp with time zone",
			"variants.sku text",
			"variants.product_id uuid",
			"variants.attributes jsonb",
			"variants.price_cents bigint",
		}, columns)
	})

	_, err := pool.Exec(t.Context(),
		`INSERT INTO products (id, title, description) VALUES ($1, 'Mug', 'A mug')`, productID)
	require.NoError(t, err)
	const insertVariant = `INSERT INTO variants (sku, product_id, attributes, price_cents) VALUES ($1, $2, $3::text::jsonb, $4)`
	_, err = pool.Exec(t.Context(), insertVariant, "MUG", productID, `{"colour": "white"}`, 1450)
	require.NoError(t, err)

	rejected := []struct {
		name       string
		sku        string
		productID  string
		attributes string
		priceCents int64
		wantCode   string
	}{
		{"a duplicate SKU", "MUG", productID, `{}`, 1450, "23505"},
		{"an unknown product", "MUG-2", "01980a5c-1c00-7000-8000-00000000000b", `{}`, 1450, "23503"},
		{"attributes that are not an object", "MUG-2", productID, `["white"]`, 1450, "23514"},
		{"a negative price", "MUG-2", productID, `{}`, -1, "23514"},
	}
	for _, tt := range rejected {
		t.Run("reject "+tt.name, func(t *testing.T) {
			_, err := pool.Exec(t.Context(), insertVariant, tt.sku, tt.productID, tt.attributes, tt.priceCents)

			var pgErr *pgconn.PgError
			require.ErrorAs(t, err, &pgErr)
			assert.Equal(t, tt.wantCode, pgErr.Code)
		})
	}
}
