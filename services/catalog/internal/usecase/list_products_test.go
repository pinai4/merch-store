package usecase_test

import (
	"errors"
	"math"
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
		{"zero uses the default", 0, usecase.DefaultPageSize},
		{"a size within the limits is kept", 7, 7},
		{"the maximum is kept", usecase.MaxPageSize, usecase.MaxPageSize},
		{"a size above the maximum is reduced", usecase.MaxPageSize + 1, usecase.MaxPageSize},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := &fakeReader{products: newProducts(1)}
			h := usecase.NewListProductsHandler(reader)

			_, err := h.Handle(t.Context(), usecase.ListProductsQuery{PageSize: tt.pageSize})
			require.NoError(t, err)

			require.Len(t, reader.calls, 1)
			assert.Equal(t, tt.wantLimit, reader.calls[0].limit)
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

func TestListProductsHandler_Page(t *testing.T) {
	products := newProducts(5)
	tests := []struct {
		name string
		page int
		want []usecase.ProductView
	}{
		{"zero is the first page", 0, products[:2]},
		{"the first page", 1, products[:2]},
		{"a middle page", 2, products[2:4]},
		{"the last page is not full", 3, products[4:]},
		{"the page after the last one is empty", 4, nil},
		{"a page far after the last one is empty", math.MaxInt, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := usecase.NewListProductsHandler(&fakeReader{products: products})

			res, err := h.Handle(t.Context(), usecase.ListProductsQuery{PageSize: 2, Page: tt.page})
			require.NoError(t, err)

			assert.Equal(t, tt.want, res.Products)
			assert.Equal(t, 5, res.TotalSize)
		})
	}

	t.Run("the page after a full last page is empty", func(t *testing.T) {
		h := usecase.NewListProductsHandler(&fakeReader{products: newProducts(4)})

		res, err := h.Handle(t.Context(), usecase.ListProductsQuery{PageSize: 2, Page: 3})
		require.NoError(t, err)

		assert.Empty(t, res.Products)
		assert.Equal(t, 4, res.TotalSize)
	})

	t.Run("no products", func(t *testing.T) {
		h := usecase.NewListProductsHandler(&fakeReader{})

		res, err := h.Handle(t.Context(), usecase.ListProductsQuery{})
		require.NoError(t, err)

		assert.Empty(t, res.Products)
		assert.Zero(t, res.TotalSize)
	})

	t.Run("a negative page is rejected before reading", func(t *testing.T) {
		reader := &fakeReader{products: products}
		h := usecase.NewListProductsHandler(reader)

		_, err := h.Handle(t.Context(), usecase.ListProductsQuery{Page: -1})

		require.ErrorIs(t, err, usecase.ErrInvalidArgument)
		require.ErrorContains(t, err, "page must not be negative")
		assert.Empty(t, reader.calls)
	})
}

func TestListProductsHandler_ReaderError(t *testing.T) {
	errDB := errors.New("connection refused")
	tests := []struct {
		name   string
		reader *fakeReader
	}{
		{"counting", &fakeReader{countErr: errDB}},
		{"reading a page", &fakeReader{products: newProducts(1), err: errDB}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := usecase.NewListProductsHandler(tt.reader).Handle(t.Context(), usecase.ListProductsQuery{})

			require.ErrorIs(t, err, errDB)
			assert.NotErrorIs(t, err, usecase.ErrInvalidArgument)
		})
	}
}
