package v1_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"

	grpcv1 "github.com/pinai4/merch-store/services/catalog/internal/adapters/in/grpc/v1"
	"github.com/pinai4/merch-store/services/catalog/internal/usecase"

	catalogv1 "github.com/pinai4/merch-store/contracts/gen/go/proto/merch/catalog/v1"
)

// stubReader returns the same products, or err, on every call. GetProduct
// returns the first product, or ErrNotFound when there is none; GetVariants
// returns the variants of all products.
type stubReader struct {
	products []usecase.ProductView
	err      error
}

func (s stubReader) ListProducts(context.Context, int, int) ([]usecase.ProductView, error) {
	return s.products, s.err
}

func (s stubReader) CountProducts(context.Context) (int, error) {
	return len(s.products), s.err
}

func (s stubReader) GetProduct(context.Context, string) (usecase.ProductView, error) {
	if s.err != nil {
		return usecase.ProductView{}, s.err
	}
	if len(s.products) == 0 {
		return usecase.ProductView{}, usecase.ErrNotFound
	}
	return s.products[0], nil
}

func (s stubReader) GetVariants(context.Context, []string) ([]usecase.ProductVariantView, error) {
	var variants []usecase.ProductVariantView
	for _, p := range s.products {
		for _, v := range p.Variants {
			variants = append(variants, usecase.ProductVariantView{VariantView: v, ProductID: p.ID, ProductTitle: p.Title})
		}
	}
	return variants, s.err
}

func newServer(r usecase.ProductReader) *grpcv1.CatalogServer {
	return grpcv1.NewCatalogServer(
		usecase.NewListProductsHandler(r),
		usecase.NewGetProductHandler(r),
		usecase.NewGetVariantsHandler(r),
	)
}

// mug is a product with two variants, and mugMessage its message.
var (
	mug = usecase.ProductView{
		ID:          "01980a5c-1c00-7000-8000-000000000002",
		Title:       "Gopher Mug",
		Description: "Ceramic mug.",
		Variants: []usecase.VariantView{
			{SKU: "MUG-BLACK", Attributes: map[string]string{"colour": "black"}, PriceCents: 1600},
			{SKU: "MUG-WHITE", Attributes: map[string]string{"colour": "white"}, PriceCents: 1450},
		},
	}
	mugMessage = &catalogv1.Product{
		Id:          "01980a5c-1c00-7000-8000-000000000002",
		Title:       "Gopher Mug",
		Description: "Ceramic mug.",
		Variants: []*catalogv1.Variant{
			{Sku: "MUG-BLACK", Attributes: map[string]string{"colour": "black"}, PriceCents: 1600},
			{Sku: "MUG-WHITE", Attributes: map[string]string{"colour": "white"}, PriceCents: 1450},
		},
	}
)

func TestCatalogServer_ListProducts(t *testing.T) {
	srv := newServer(stubReader{products: []usecase.ProductView{mug}})

	resp, err := srv.ListProducts(t.Context(), &catalogv1.ListProductsRequest{PageSize: 5})
	require.NoError(t, err)

	want := &catalogv1.ListProductsResponse{Products: []*catalogv1.Product{mugMessage}, TotalSize: 1}
	assert.Truef(t, proto.Equal(want, resp), "got %v", resp)

	t.Run("the page number is passed on", func(t *testing.T) {
		resp, err := srv.ListProducts(t.Context(), &catalogv1.ListProductsRequest{PageSize: 5, Page: 2})
		require.NoError(t, err)

		want := &catalogv1.ListProductsResponse{TotalSize: 1}
		assert.Truef(t, proto.Equal(want, resp), "got %v", resp)
	})
}

func TestCatalogServer_ListProductsErrors(t *testing.T) {
	tests := []struct {
		name        string
		reader      stubReader
		req         *catalogv1.ListProductsRequest
		wantCode    codes.Code
		wantMessage string
		wantLogged  string
	}{
		{
			name:        "a negative page size",
			req:         &catalogv1.ListProductsRequest{PageSize: -1},
			wantCode:    codes.InvalidArgument,
			wantMessage: "invalid argument: page size must not be negative, got -1",
			wantLogged:  "page size must not be negative",
		},
		{
			name:        "a negative page",
			req:         &catalogv1.ListProductsRequest{Page: -1},
			wantCode:    codes.InvalidArgument,
			wantMessage: "invalid argument: page must not be negative, got -1",
			wantLogged:  "page must not be negative",
		},
		{
			name:        "a failure of the database",
			reader:      stubReader{err: errors.New("password authentication failed for user catalog")},
			req:         &catalogv1.ListProductsRequest{},
			wantCode:    codes.Internal,
			wantMessage: "internal error",
			wantLogged:  "count products: password authentication failed for user catalog",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := newServer(tt.reader).ListProducts(t.Context(), tt.req)
			require.Error(t, err)

			// What grpc-go sends to the client.
			st, ok := status.FromError(err)
			require.True(t, ok, "the error carries a gRPC status")
			assert.Equal(t, tt.wantCode, st.Code())
			assert.Equal(t, tt.wantMessage, st.Message())

			// What the logging interceptor of platform/grpcx writes.
			assert.Contains(t, err.Error(), tt.wantLogged)
		})
	}
}

func TestCatalogServer_GetProduct(t *testing.T) {
	srv := newServer(stubReader{products: []usecase.ProductView{mug}})

	resp, err := srv.GetProduct(t.Context(), &catalogv1.GetProductRequest{Id: mug.ID})
	require.NoError(t, err)

	want := &catalogv1.GetProductResponse{Product: mugMessage}
	assert.Truef(t, proto.Equal(want, resp), "got %v", resp)
}

func TestCatalogServer_GetProductErrors(t *testing.T) {
	const unknownID = "01980a5c-1c00-7000-8000-000000000099"
	tests := []struct {
		name        string
		reader      stubReader
		req         *catalogv1.GetProductRequest
		wantCode    codes.Code
		wantMessage string
		wantLogged  string
	}{
		{
			name:        "an unknown id",
			req:         &catalogv1.GetProductRequest{Id: unknownID},
			wantCode:    codes.NotFound,
			wantMessage: "not found: product " + unknownID + " does not exist",
			wantLogged:  "product " + unknownID + " does not exist",
		},
		{
			name:        "a malformed id",
			req:         &catalogv1.GetProductRequest{Id: "1"},
			wantCode:    codes.InvalidArgument,
			wantMessage: `invalid argument: product id "1" is malformed`,
			wantLogged:  "product id",
		},
		{
			name:        "no id",
			req:         &catalogv1.GetProductRequest{},
			wantCode:    codes.InvalidArgument,
			wantMessage: `invalid argument: product id "" is malformed`,
			wantLogged:  "product id",
		},
		{
			name:        "a failure of the database",
			reader:      stubReader{err: errors.New("password authentication failed for user catalog")},
			req:         &catalogv1.GetProductRequest{Id: unknownID},
			wantCode:    codes.Internal,
			wantMessage: "internal error",
			wantLogged:  "get product " + unknownID + ": password authentication failed for user catalog",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := newServer(tt.reader).GetProduct(t.Context(), tt.req)
			require.Error(t, err)

			st, ok := status.FromError(err)
			require.True(t, ok, "the error carries a gRPC status")
			assert.Equal(t, tt.wantCode, st.Code())
			assert.Equal(t, tt.wantMessage, st.Message())

			assert.Contains(t, err.Error(), tt.wantLogged)
		})
	}
}

func TestCatalogServer_GetVariants(t *testing.T) {
	srv := newServer(stubReader{products: []usecase.ProductView{mug}})

	resp, err := srv.GetVariants(t.Context(), &catalogv1.GetVariantsRequest{Skus: []string{"MUG-BLACK", "MUG-WHITE"}})
	require.NoError(t, err)

	want := &catalogv1.GetVariantsResponse{Variants: []*catalogv1.ProductVariant{
		{Variant: mugMessage.GetVariants()[0], ProductId: mug.ID, ProductTitle: "Gopher Mug"},
		{Variant: mugMessage.GetVariants()[1], ProductId: mug.ID, ProductTitle: "Gopher Mug"},
	}}
	assert.Truef(t, proto.Equal(want, resp), "got %v", resp)
}

func TestCatalogServer_GetVariantsErrors(t *testing.T) {
	tests := []struct {
		name        string
		reader      stubReader
		req         *catalogv1.GetVariantsRequest
		wantCode    codes.Code
		wantMessage string
		wantLogged  string
	}{
		{
			name:        "no SKU",
			req:         &catalogv1.GetVariantsRequest{},
			wantCode:    codes.InvalidArgument,
			wantMessage: "invalid argument: at least one SKU is required",
			wantLogged:  "at least one SKU is required",
		},
		{
			name:        "too many SKUs",
			req:         &catalogv1.GetVariantsRequest{Skus: make([]string, 51)},
			wantCode:    codes.InvalidArgument,
			wantMessage: "invalid argument: at most 50 SKUs are allowed, got 51",
			wantLogged:  "at most 50 SKUs are allowed",
		},
		{
			name:        "a failure of the database",
			reader:      stubReader{err: errors.New("password authentication failed for user catalog")},
			req:         &catalogv1.GetVariantsRequest{Skus: []string{"MUG-WHITE"}},
			wantCode:    codes.Internal,
			wantMessage: "internal error",
			wantLogged:  "get variants: password authentication failed for user catalog",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := newServer(tt.reader).GetVariants(t.Context(), tt.req)
			require.Error(t, err)

			st, ok := status.FromError(err)
			require.True(t, ok, "the error carries a gRPC status")
			assert.Equal(t, tt.wantCode, st.Code())
			assert.Equal(t, tt.wantMessage, st.Message())

			assert.Contains(t, err.Error(), tt.wantLogged)
		})
	}
}
