package usecase

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
)

// listByToken returns the page of products that token selects.
func (h *ListProductsHandler) listByToken(ctx context.Context, token string, pageSize int) (ListProductsResult, error) {
	afterID, err := decodePageToken(token)
	if err != nil {
		return ListProductsResult{}, err
	}

	// One product more than the page tells whether a next page exists.
	products, err := h.products.ListProductsAfter(ctx, afterID, pageSize+1)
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

// nextPageToken returns the token of the page after products, which start at
// offset in a list of total products, or an empty string when they are the
// last page.
func nextPageToken(products []ProductView, offset, total int) string {
	if len(products) == 0 || offset+len(products) >= total {
		return ""
	}
	return encodePageToken(products[len(products)-1].ID)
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

// decodePageToken returns the product id the page starts after. A token that
// encodePageToken did not return is ErrInvalidArgument.
func decodePageToken(token string) (string, error) {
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
	if !validProductID(t.After) {
		return "", errMalformed
	}
	return t.After, nil
}
