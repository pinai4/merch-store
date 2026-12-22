package usecase

import (
	"context"
	"fmt"
)

const (
	// DefaultPageSize is the page size of ListProducts when the query does
	// not set one.
	DefaultPageSize = 20
	// MaxPageSize is the largest page ListProducts returns; a larger page
	// size is reduced to it.
	MaxPageSize = 100
)

// ListProductsQuery selects one page of the products shown on the
// marketplace.
type ListProductsQuery struct {
	// PageSize is the maximum number of products to return. Zero means
	// DefaultPageSize; a value above MaxPageSize is reduced to it.
	PageSize int
	// Page is the number of the page, starting at 1. Zero means the first
	// page.
	Page int
	// PageToken is the NextPageToken of a previous result. It selects the
	// page instead of Page; the two cannot be combined.
	PageToken string
}

// ListProductsResult is one page of products.
type ListProductsResult struct {
	Products []ProductView
	// TotalSize is the number of products on all pages. It is not set for a
	// query by PageToken.
	TotalSize int
	// NextPageToken selects the next page; it is empty on the last page.
	NextPageToken string
}

// ListProductsHandler returns the products page by page, in a stable order.
type ListProductsHandler struct {
	products ProductReader
}

// NewListProductsHandler returns the handler of ListProductsQuery.
func NewListProductsHandler(products ProductReader) *ListProductsHandler {
	return &ListProductsHandler{products: products}
}

// Handle returns the page of products that q selects; a page after the last
// one has no products. It fails with ErrInvalidArgument when the page size or
// the page number is negative, when the page token was not returned by this
// handler, or when q has both a page number and a page token.
func (h *ListProductsHandler) Handle(ctx context.Context, q ListProductsQuery) (ListProductsResult, error) {
	pageSize, err := pageSize(q.PageSize)
	if err != nil {
		return ListProductsResult{}, err
	}
	if q.Page < 0 {
		return ListProductsResult{}, fmt.Errorf("%w: page must not be negative, got %d", ErrInvalidArgument, q.Page)
	}
	if q.PageToken != "" {
		if q.Page != 0 {
			return ListProductsResult{}, fmt.Errorf("%w: page and page token must not be used together", ErrInvalidArgument)
		}
		return h.listByToken(ctx, q.PageToken, pageSize)
	}

	total, err := h.products.CountProducts(ctx)
	if err != nil {
		return ListProductsResult{}, fmt.Errorf("count products: %w", err)
	}
	// Pages before the requested one. Comparing them with the total first
	// keeps the offset within it, whatever page number the client sends.
	skip := max(q.Page, 1) - 1
	if skip > total/pageSize || skip*pageSize >= total {
		return ListProductsResult{TotalSize: total}, nil
	}
	offset := skip * pageSize
	products, err := h.products.ListProducts(ctx, offset, pageSize)
	if err != nil {
		return ListProductsResult{}, fmt.Errorf("list products: %w", err)
	}
	return ListProductsResult{
		Products:      products,
		TotalSize:     total,
		NextPageToken: nextPageToken(products, offset, total),
	}, nil
}

// pageSize returns the number of products to return for the requested size.
func pageSize(requested int) (int, error) {
	switch {
	case requested < 0:
		return 0, fmt.Errorf("%w: page size must not be negative, got %d", ErrInvalidArgument, requested)
	case requested == 0:
		return DefaultPageSize, nil
	default:
		return min(requested, MaxPageSize), nil
	}
}
