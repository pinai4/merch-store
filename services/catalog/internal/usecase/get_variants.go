package usecase

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// MaxVariantSKUs is the largest number of SKUs in one GetVariantsQuery.
const MaxVariantSKUs = 50

// GetVariantsQuery selects variants by their SKUs.
type GetVariantsQuery struct {
	// SKUs has 1 to MaxVariantSKUs values, repeated ones included.
	SKUs []string
}

// GetVariantsHandler returns variants of any products with the id and the
// title of their product.
type GetVariantsHandler struct {
	products ProductReader
}

// NewGetVariantsHandler returns the handler of GetVariantsQuery.
func NewGetVariantsHandler(products ProductReader) *GetVariantsHandler {
	return &GetVariantsHandler{products: products}
}

// Handle returns the variants that q selects, ordered by SKU, each once. A SKU
// that does not exist is left out. It fails with ErrInvalidArgument when q has
// no SKU or more than MaxVariantSKUs.
func (h *GetVariantsHandler) Handle(ctx context.Context, q GetVariantsQuery) ([]ProductVariantView, error) {
	if len(q.SKUs) == 0 {
		return nil, fmt.Errorf("%w: at least one SKU is required", ErrInvalidArgument)
	}
	if len(q.SKUs) > MaxVariantSKUs {
		return nil, fmt.Errorf("%w: at most %d SKUs are allowed, got %d", ErrInvalidArgument, MaxVariantSKUs, len(q.SKUs))
	}

	skus := uniqueSKUs(q.SKUs)
	if len(skus) == 0 {
		return nil, nil
	}
	variants, err := h.products.GetVariants(ctx, skus)
	if err != nil {
		return nil, fmt.Errorf("get variants: %w", err)
	}
	return variants, nil
}

// uniqueSKUs returns the SKUs that can exist, sorted, each once. An empty SKU
// and one with a zero byte cannot; the database rejects a text with a zero
// byte with an error.
func uniqueSKUs(requested []string) []string {
	skus := slices.Clone(requested)
	skus = slices.DeleteFunc(skus, func(sku string) bool {
		return sku == "" || strings.ContainsRune(sku, 0)
	})
	slices.Sort(skus)
	return slices.Compact(skus)
}
