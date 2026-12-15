//go:build integration

package postgres_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pinai4/merch-store/services/catalog/internal/adapters/out/postgres"
	"github.com/pinai4/merch-store/services/catalog/internal/usecase"
	"github.com/pinai4/merch-store/services/catalog/migrations"

	"github.com/pinai4/merch-store/platform/testcontainers/pgtest"
)

// productID returns the id of the n-th test product; ids sort by n.
func productID(n int) string {
	return fmt.Sprintf("01980a5c-1c00-7000-8000-%012d", n)
}

func TestProductReader_ListProducts(t *testing.T) {
	pool := pgtest.Pool(t, migrations.FS)

	// Seven products with variants, inserted out of order, and one without a
	// variant, which is not listed.
	const withVariants = 7
	const withoutVariants = withVariants + 1
	for _, n := range []int{5, 2, 7, 1, withoutVariants, 4, 6, 3} {
		_, err := pool.Exec(t.Context(),
			`INSERT INTO products (id, title, description) VALUES ($1, $2, $3)`,
			productID(n), fmt.Sprintf("Product %d", n), fmt.Sprintf("Description %d", n))
		require.NoError(t, err)
		if n == withoutVariants {
			continue
		}
		// Every product gets n%3+1 variants, inserted in reverse SKU order.
		for v := n % 3; v >= 0; v-- {
			_, err := pool.Exec(t.Context(),
				`INSERT INTO variants (sku, product_id, attributes, price_cents) VALUES ($1, $2, $3::text::jsonb, $4)`,
				fmt.Sprintf("P%d-V%d", n, v), productID(n), fmt.Sprintf(`{"size": "%d", "n": "%d"}`, v, n), n*100+v)
			require.NoError(t, err)
		}
	}

	reader := postgres.NewProductReader(pool)

	t.Run("paging returns every product with a variant exactly once", func(t *testing.T) {
		// The page size of the use case plus the extra product it asks for.
		const pageSize = 2
		var got []string
		after := ""
		for range withVariants {
			page, err := reader.ListProducts(t.Context(), after, pageSize+1)
			require.NoError(t, err)
			if len(page) > pageSize {
				page = page[:pageSize]
			}
			for _, p := range page {
				got = append(got, p.ID)
			}
			if len(page) < pageSize {
				break
			}
			after = page[len(page)-1].ID
		}

		want := make([]string, withVariants)
		for i := range want {
			want[i] = productID(i + 1)
		}
		assert.Equal(t, want, got, "in id order, without the product that has no variant")
	})

	t.Run("a product comes with its variants", func(t *testing.T) {
		page, err := reader.ListProducts(t.Context(), productID(4), 1)
		require.NoError(t, err)

		want := []usecase.ProductView{{
			ID:          productID(5),
			Title:       "Product 5",
			Description: "Description 5",
			Variants: []usecase.VariantView{
				{SKU: "P5-V0", Attributes: map[string]string{"size": "0", "n": "5"}, PriceCents: 500},
				{SKU: "P5-V1", Attributes: map[string]string{"size": "1", "n": "5"}, PriceCents: 501},
				{SKU: "P5-V2", Attributes: map[string]string{"size": "2", "n": "5"}, PriceCents: 502},
			},
		}}
		assert.Equal(t, want, page)
	})

	t.Run("after the last product the page is empty", func(t *testing.T) {
		page, err := reader.ListProducts(t.Context(), productID(withVariants), 10)
		require.NoError(t, err)
		assert.Empty(t, page)
	})
}
