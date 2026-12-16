package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/pinai4/merch-store/services/catalog/internal/usecase"
)

// ProductReader implements usecase.ProductReader on the catalog database.
type ProductReader struct {
	pool *pgxpool.Pool
}

// NewProductReader returns a ProductReader that reads through pool.
func NewProductReader(pool *pgxpool.Pool) *ProductReader {
	return &ProductReader{pool: pool}
}

// firstPageCursor is the cursor of the first page: no product id is lower
// than the nil UUID. listProducts compares with the cursor without an
// "$1 IS NULL OR" branch, because a generic plan of the prepared statement
// would turn such a condition into a filter and scan the primary key from the
// start on every page.
const firstPageCursor = "00000000-0000-0000-0000-000000000000"

// listProducts selects a page of the products that have a variant, after the
// product with id $1, with their variants: one row per variant. The LIMIT is
// in the subquery, so it counts products, not variants. The rows of a product
// come one after another, its variants ordered by SKU.
const listProducts = `
	SELECT p.id::text, p.title, p.description, v.sku, v.attributes, v.price_cents
	FROM (
		SELECT id, title, description
		FROM products
		WHERE id > $1::uuid
		  AND EXISTS (SELECT FROM variants v WHERE v.product_id = products.id)
		ORDER BY id
		LIMIT $2
	) p
	JOIN variants v ON v.product_id = p.id
	ORDER BY p.id, v.sku`

// ListProducts implements usecase.ProductReader.
func (r *ProductReader) ListProducts(ctx context.Context, afterID string, limit int) ([]usecase.ProductView, error) {
	if afterID == "" {
		afterID = firstPageCursor
	}

	rows, err := r.pool.Query(ctx, listProducts, afterID, limit)
	if err != nil {
		return nil, fmt.Errorf("select products: %w", err)
	}
	defer rows.Close()

	var products []usecase.ProductView
	for rows.Next() {
		var p usecase.ProductView
		var v usecase.VariantView
		if err := rows.Scan(&p.ID, &p.Title, &p.Description, &v.SKU, &v.Attributes, &v.PriceCents); err != nil {
			return nil, fmt.Errorf("select products: %w", err)
		}
		// A row of the product of the previous row adds a variant to it.
		if n := len(products); n > 0 && products[n-1].ID == p.ID {
			products[n-1].Variants = append(products[n-1].Variants, v)
			continue
		}
		p.Variants = []usecase.VariantView{v}
		products = append(products, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("select products: %w", err)
	}
	return products, nil
}

// getProduct selects the product with id $1 with its variants, one row per
// variant ordered by SKU. A product without a variant has no rows.
const getProduct = `
	SELECT p.id::text, p.title, p.description, v.sku, v.attributes, v.price_cents
	FROM products p
	JOIN variants v ON v.product_id = p.id
	WHERE p.id = $1::uuid
	ORDER BY v.sku`

// GetProduct implements usecase.ProductReader.
func (r *ProductReader) GetProduct(ctx context.Context, id string) (usecase.ProductView, error) {
	rows, err := r.pool.Query(ctx, getProduct, id)
	if err != nil {
		return usecase.ProductView{}, fmt.Errorf("select product: %w", err)
	}
	defer rows.Close()

	var p usecase.ProductView
	for rows.Next() {
		var v usecase.VariantView
		if err := rows.Scan(&p.ID, &p.Title, &p.Description, &v.SKU, &v.Attributes, &v.PriceCents); err != nil {
			return usecase.ProductView{}, fmt.Errorf("select product: %w", err)
		}
		p.Variants = append(p.Variants, v)
	}
	if err := rows.Err(); err != nil {
		return usecase.ProductView{}, fmt.Errorf("select product: %w", err)
	}
	if len(p.Variants) == 0 {
		return usecase.ProductView{}, usecase.ErrNotFound
	}
	return p, nil
}
