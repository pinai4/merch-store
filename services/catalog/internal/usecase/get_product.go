package usecase

import (
	"context"
	"errors"
	"fmt"
)

// GetProductQuery selects one product shown on the marketplace.
type GetProductQuery struct {
	// ID is the id of the product, as ProductView.ID returns it.
	ID string
}

// GetProductHandler returns one product with its variants.
type GetProductHandler struct {
	products ProductReader
}

// NewGetProductHandler returns the handler of GetProductQuery.
func NewGetProductHandler(products ProductReader) *GetProductHandler {
	return &GetProductHandler{products: products}
}

// Handle returns the product that q selects. It fails with ErrInvalidArgument
// when the id is not a product id, and with ErrNotFound when no product shown
// on the marketplace has it.
func (h *GetProductHandler) Handle(ctx context.Context, q GetProductQuery) (ProductView, error) {
	if !validProductID(q.ID) {
		return ProductView{}, fmt.Errorf("%w: product id %q is malformed", ErrInvalidArgument, q.ID)
	}
	product, err := h.products.GetProduct(ctx, q.ID)
	if errors.Is(err, ErrNotFound) {
		return ProductView{}, fmt.Errorf("%w: product %s does not exist", ErrNotFound, q.ID)
	}
	if err != nil {
		return ProductView{}, fmt.Errorf("get product %s: %w", q.ID, err)
	}
	return product, nil
}
