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

// Products 1 to productsWithVariants have variants and are inserted out of
// order; product noVariantsProduct has none, and the reader does not return it.
const (
	productsWithVariants = 7                        // a count
	noVariantsProduct    = productsWithVariants + 1 // a product number for productID
)

// newReader returns a ProductReader on a migrated database with the test
// products.
func newReader(t *testing.T) *postgres.ProductReader {
	t.Helper()
	pool := pgtest.Pool(t, migrations.FS)

	for _, n := range []int{5, 2, 7, 1, noVariantsProduct, 4, 6, 3} {
		_, err := pool.Exec(t.Context(),
			`INSERT INTO products (id, title, description) VALUES ($1, $2, $3)`,
			productID(n), fmt.Sprintf("Product %d", n), fmt.Sprintf("Description %d", n))
		require.NoError(t, err)
		if n == noVariantsProduct {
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
	return postgres.NewProductReader(pool)
}

// product5 is the test product 5 as the reader returns it.
var product5 = usecase.ProductView{
	ID:          productID(5),
	Title:       "Product 5",
	Description: "Description 5",
	Variants: []usecase.VariantView{
		{SKU: "P5-V0", Attributes: map[string]string{"size": "0", "n": "5"}, PriceCents: 500},
		{SKU: "P5-V1", Attributes: map[string]string{"size": "1", "n": "5"}, PriceCents: 501},
		{SKU: "P5-V2", Attributes: map[string]string{"size": "2", "n": "5"}, PriceCents: 502},
	},
}

// listedIDs returns the ids of the products that the reader lists, in order.
func listedIDs() []string {
	ids := make([]string, productsWithVariants)
	for i := range ids {
		ids[i] = productID(i + 1)
	}
	return ids
}

func TestProductReader_ListProducts(t *testing.T) {
	reader := newReader(t)

	t.Run("the pages have every product with a variant exactly once", func(t *testing.T) {
		const pageSize = 2
		total, err := reader.CountProducts(t.Context())
		require.NoError(t, err)
		require.Equal(t, productsWithVariants, total, "without the product that has no variant")

		var got []string
		for offset := 0; offset < total; offset += pageSize {
			page, err := reader.ListProducts(t.Context(), offset, pageSize)
			require.NoError(t, err)
			require.Len(t, page, min(pageSize, total-offset), "the limit counts products, not variants")
			for _, p := range page {
				got = append(got, p.ID)
			}
		}

		assert.Equal(t, listedIDs(), got, "in id order, without the product that has no variant")
	})

	t.Run("a product comes with its variants", func(t *testing.T) {
		page, err := reader.ListProducts(t.Context(), 4, 1)
		require.NoError(t, err)

		assert.Equal(t, []usecase.ProductView{product5}, page)
	})

	t.Run("after the last product the page is empty", func(t *testing.T) {
		page, err := reader.ListProducts(t.Context(), productsWithVariants, 10)
		require.NoError(t, err)
		assert.Empty(t, page)
	})
}

func TestProductReader_ListProductsAfter(t *testing.T) {
	reader := newReader(t)

	t.Run("paging returns every product with a variant exactly once", func(t *testing.T) {
		// The page size of the use case plus the extra product it asks for.
		const pageSize = 2
		var got []string
		after := "00000000-0000-0000-0000-000000000000" // lower than every id
		for range productsWithVariants {
			page, err := reader.ListProductsAfter(t.Context(), after, pageSize+1)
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

		assert.Equal(t, listedIDs(), got, "in id order, without the product that has no variant")
	})

	t.Run("a product comes with its variants", func(t *testing.T) {
		page, err := reader.ListProductsAfter(t.Context(), productID(4), 1)
		require.NoError(t, err)

		assert.Equal(t, []usecase.ProductView{product5}, page)
	})

	t.Run("after the last product the page is empty", func(t *testing.T) {
		page, err := reader.ListProductsAfter(t.Context(), productID(productsWithVariants), 10)
		require.NoError(t, err)
		assert.Empty(t, page)
	})
}

func TestProductReader_GetProduct(t *testing.T) {
	reader := newReader(t)

	t.Run("a product comes with its variants ordered by SKU", func(t *testing.T) {
		got, err := reader.GetProduct(t.Context(), productID(5))
		require.NoError(t, err)
		assert.Equal(t, product5, got)
	})

	t.Run("an unknown id is ErrNotFound", func(t *testing.T) {
		_, err := reader.GetProduct(t.Context(), productID(99))
		require.ErrorIs(t, err, usecase.ErrNotFound)
	})

	t.Run("a product without a variant is ErrNotFound", func(t *testing.T) {
		_, err := reader.GetProduct(t.Context(), productID(noVariantsProduct))
		require.ErrorIs(t, err, usecase.ErrNotFound)
	})
}
