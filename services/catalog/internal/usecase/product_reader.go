package usecase

import "context"

// ProductReader reads products for the queries of the catalog.
type ProductReader interface {
	// ListProducts returns up to limit products that have at least one
	// variant, ordered by id, without the first offset ones. Each product has
	// its variants ordered by SKU.
	ListProducts(ctx context.Context, offset, limit int) ([]ProductView, error)
	// CountProducts returns the number of products that have at least one
	// variant.
	CountProducts(ctx context.Context) (int, error)
	// GetProduct returns the product with the given id and its variants
	// ordered by SKU. It returns ErrNotFound when no product has the id or the
	// product has no variant, as ListProducts does not return such a product.
	GetProduct(ctx context.Context, id string) (ProductView, error)
	// GetVariants returns the variants with the given SKUs, ordered by SKU. A
	// SKU that no variant has is left out.
	GetVariants(ctx context.Context, skus []string) ([]ProductVariantView, error)
}

// ProductView is a product as the queries return it.
type ProductView struct {
	ID          string
	Title       string
	Description string
	Variants    []VariantView
}

// VariantView is a purchasable variant of a product.
type VariantView struct {
	SKU        string
	Attributes map[string]string
	// PriceCents is the price of one unit in US cents
	// (docs/architecture/README.md §6).
	PriceCents int64
}

// ProductVariantView is a variant with the product it belongs to.
type ProductVariantView struct {
	VariantView

	ProductID    string
	ProductTitle string
}
