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

// listProducts selects a page of the products that have a variant, without the
// first $1 ones, with their variants: one row per variant. OFFSET and LIMIT are
// in the subquery, so they count products, not variants. The rows of a product
// come one after another, its variants ordered by SKU.
const listProducts = `
	SELECT p.id::text, p.title, p.description, v.sku, v.attributes, v.price_cents
	FROM (
		SELECT id, title, description
		FROM products
		WHERE EXISTS (SELECT FROM variants v WHERE v.product_id = products.id)
		ORDER BY id
		LIMIT $2 OFFSET $1
	) p
	JOIN variants v ON v.product_id = p.id
	ORDER BY p.id, v.sku`

// ListProducts implements usecase.ProductReader.
func (r *ProductReader) ListProducts(ctx context.Context, offset, limit int) ([]usecase.ProductView, error) {
	rows, err := r.pool.Query(ctx, listProducts, offset, limit)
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

// countProducts counts the products that listProducts selects from.
const countProducts = `
	SELECT count(*)
	FROM products
	WHERE EXISTS (SELECT FROM variants v WHERE v.product_id = products.id)`

// CountProducts implements usecase.ProductReader.
func (r *ProductReader) CountProducts(ctx context.Context) (int, error) {
	var n int
	if err := r.pool.QueryRow(ctx, countProducts).Scan(&n); err != nil {
		return 0, fmt.Errorf("select product count: %w", err)
	}
	return n, nil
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

// getVariants selects the variants with the SKUs $1 with their products, one
// row per variant.
const getVariants = `
	SELECT v.sku, v.attributes, v.price_cents, p.id::text, p.title
	FROM variants v
	JOIN products p ON p.id = v.product_id
	WHERE v.sku = ANY($1::text[])
	ORDER BY v.sku`

// GetVariants implements usecase.ProductReader.
func (r *ProductReader) GetVariants(ctx context.Context, skus []string) ([]usecase.ProductVariantView, error) {
	rows, err := r.pool.Query(ctx, getVariants, skus)
	if err != nil {
		return nil, fmt.Errorf("select variants: %w", err)
	}
	defer rows.Close()

	var variants []usecase.ProductVariantView
	for rows.Next() {
		var v usecase.ProductVariantView
		if err := rows.Scan(&v.SKU, &v.Attributes, &v.PriceCents, &v.ProductID, &v.ProductTitle); err != nil {
			return nil, fmt.Errorf("select variants: %w", err)
		}
		variants = append(variants, v)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("select variants: %w", err)
	}
	return variants, nil
}
