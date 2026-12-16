package usecase_test

import (
	"encoding/base64"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pinai4/merch-store/services/catalog/internal/usecase"
)

func TestListProductsHandler_PageSize(t *testing.T) {
	tests := []struct {
		name      string
		pageSize  int
		wantLimit int
	}{
		{"zero uses the default", 0, usecase.DefaultPageSize + 1},
		{"a size within the limits is kept", 7, 8},
		{"the maximum is kept", usecase.MaxPageSize, usecase.MaxPageSize + 1},
		{"a size above the maximum is reduced", usecase.MaxPageSize + 1, usecase.MaxPageSize + 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := &fakeReader{}
			h := usecase.NewListProductsHandler(reader)

			_, err := h.Handle(t.Context(), usecase.ListProductsQuery{PageSize: tt.pageSize})
			require.NoError(t, err)

			require.Len(t, reader.calls, 1)
			assert.Equal(t, tt.wantLimit, reader.calls[0].limit, "one product more than the page")
		})
	}

	t.Run("a negative size is rejected before reading", func(t *testing.T) {
		reader := &fakeReader{}
		h := usecase.NewListProductsHandler(reader)

		_, err := h.Handle(t.Context(), usecase.ListProductsQuery{PageSize: -1})

		require.ErrorIs(t, err, usecase.ErrInvalidArgument)
		require.ErrorContains(t, err, "page size")
		assert.Empty(t, reader.calls)
	})
}

func TestListProductsHandler_Paging(t *testing.T) {
	products := newProducts(5)
	h := usecase.NewListProductsHandler(&fakeReader{products: products})

	var got []usecase.ProductView
	var pages int
	token := ""
	for {
		res, err := h.Handle(t.Context(), usecase.ListProductsQuery{PageSize: 2, PageToken: token})
		require.NoError(t, err)
		pages++
		got = append(got, res.Products...)
		if res.NextPageToken == "" {
			break
		}
		require.Less(t, pages, 10, "paging does not end")
		token = res.NextPageToken
	}

	assert.Equal(t, products, got, "every product once, in order")
	assert.Equal(t, 3, pages)
}

func TestListProductsHandler_LastPage(t *testing.T) {
	tests := []struct {
		name     string
		products int
		pageSize int
		wantLen  int
	}{
		{"no products", 0, 3, 0},
		{"fewer products than the page", 2, 3, 2},
		{"exactly a page", 3, 3, 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := usecase.NewListProductsHandler(&fakeReader{products: newProducts(tt.products)})

			res, err := h.Handle(t.Context(), usecase.ListProductsQuery{PageSize: tt.pageSize})
			require.NoError(t, err)

			assert.Len(t, res.Products, tt.wantLen)
			assert.Empty(t, res.NextPageToken)
		})
	}
}

func TestListProductsHandler_MalformedToken(t *testing.T) {
	enc := func(s string) string { return base64.RawURLEncoding.EncodeToString([]byte(s)) }
	tests := []struct {
		name  string
		token string
	}{
		{"not base64", "not a token!"},
		{"not JSON", enc("after")},
		{"a JSON array", enc(`["01980a5c-1c00-7000-8000-000000000001"]`)},
		{"an unknown field", enc(`{"after":"01980a5c-1c00-7000-8000-000000000001","x":1}`)},
		{"trailing data", enc(`{"after":"01980a5c-1c00-7000-8000-000000000001"}{}`)},
		{"no cursor", enc(`{}`)},
		{"a cursor that is not a UUID", enc(`{"after":"1"}`)},
		{"a UUID in another form", enc(`{"after":"01980A5C-1C00-7000-8000-000000000001"}`)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := &fakeReader{}
			h := usecase.NewListProductsHandler(reader)

			_, err := h.Handle(t.Context(), usecase.ListProductsQuery{PageToken: tt.token})

			require.ErrorIs(t, err, usecase.ErrInvalidArgument)
			require.ErrorContains(t, err, "page token")
			assert.Empty(t, reader.calls)
		})
	}
}

func TestListProductsHandler_ReaderError(t *testing.T) {
	errDB := errors.New("connection refused")
	h := usecase.NewListProductsHandler(&fakeReader{err: errDB})

	_, err := h.Handle(t.Context(), usecase.ListProductsQuery{})

	require.ErrorIs(t, err, errDB)
	assert.NotErrorIs(t, err, usecase.ErrInvalidArgument)
}
