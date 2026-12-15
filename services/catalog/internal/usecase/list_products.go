package usecase

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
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
	// PageToken is the NextPageToken of a previous result, or empty for the
	// first page.
	PageToken string
}

// ListProductsResult is one page of products.
type ListProductsResult struct {
	Products []ProductView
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

// Handle returns the page of products that q selects. It fails with
// ErrInvalidArgument when the page size is negative or the page token was not
// returned by this handler.
func (h *ListProductsHandler) Handle(ctx context.Context, q ListProductsQuery) (ListProductsResult, error) {
	pageSize, err := pageSize(q.PageSize)
	if err != nil {
		return ListProductsResult{}, err
	}
	afterID, err := decodePageToken(q.PageToken)
	if err != nil {
		return ListProductsResult{}, err
	}

	// One product more than the page tells whether a next page exists.
	products, err := h.products.ListProducts(ctx, afterID, pageSize+1)
	if err != nil {
		return ListProductsResult{}, fmt.Errorf("list products: %w", err)
	}
	if len(products) <= pageSize {
		return ListProductsResult{Products: products}, nil
	}
	products = products[:pageSize]
	return ListProductsResult{
		Products:      products,
		NextPageToken: encodePageToken(products[len(products)-1].ID),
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

// pageToken is the keyset cursor of ListProducts: the id of the last product
// of the previous page. Clients see it only encoded, as an opaque string.
type pageToken struct {
	After string `json:"after"`
}

// encodePageToken returns the token of the page that starts after the product
// with id afterID.
func encodePageToken(afterID string) string {
	// Marshalling a struct of one string field cannot fail.
	b, _ := json.Marshal(pageToken{After: afterID})
	return base64.RawURLEncoding.EncodeToString(b)
}

// decodePageToken returns the product id the page starts after, or an empty
// string for an empty token, which selects the first page. A token that
// encodePageToken did not return is ErrInvalidArgument.
func decodePageToken(token string) (string, error) {
	if token == "" {
		return "", nil
	}
	errMalformed := fmt.Errorf("%w: page token is malformed", ErrInvalidArgument)

	b, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return "", errMalformed
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var t pageToken
	if err := dec.Decode(&t); err != nil || dec.More() {
		return "", errMalformed
	}
	// Product ids are UUIDs in canonical form; anything else was not issued
	// here and would fail in the database instead.
	if id, err := uuid.Parse(t.After); err != nil || id.String() != t.After {
		return "", errMalformed
	}
	return t.After, nil
}
