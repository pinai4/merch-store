package usecase_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pinai4/merch-store/services/catalog/internal/usecase"
)

func TestGetProductHandler_Found(t *testing.T) {
	products := newProducts(3)
	reader := &fakeReader{products: products}
	h := usecase.NewGetProductHandler(reader)

	got, err := h.Handle(t.Context(), usecase.GetProductQuery{ID: products[1].ID})
	require.NoError(t, err)

	assert.Equal(t, products[1], got)
	assert.Equal(t, []readerCall{{id: products[1].ID}}, reader.calls)
}

func TestGetProductHandler_NotFound(t *testing.T) {
	h := usecase.NewGetProductHandler(&fakeReader{products: newProducts(1)})

	_, err := h.Handle(t.Context(), usecase.GetProductQuery{ID: "01980a5c-1c00-7000-8000-000000000099"})

	require.ErrorIs(t, err, usecase.ErrNotFound)
	require.ErrorContains(t, err, "product 01980a5c-1c00-7000-8000-000000000099 does not exist")
	assert.NotErrorIs(t, err, usecase.ErrInvalidArgument)
}

func TestGetProductHandler_MalformedID(t *testing.T) {
	tests := []struct {
		name string
		id   string
	}{
		{"empty", ""},
		{"not a UUID", "1"},
		{"upper case", "01980A5C-1C00-7000-8000-000000000001"},
		{"in braces", "{01980a5c-1c00-7000-8000-000000000001}"},
		{"a URN", "urn:uuid:01980a5c-1c00-7000-8000-000000000001"},
		{"without hyphens", "01980a5c1c0070008000000000000001"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := &fakeReader{products: newProducts(1)}
			h := usecase.NewGetProductHandler(reader)

			_, err := h.Handle(t.Context(), usecase.GetProductQuery{ID: tt.id})

			require.ErrorIs(t, err, usecase.ErrInvalidArgument)
			require.ErrorContains(t, err, "product id")
			assert.Empty(t, reader.calls)
		})
	}
}

func TestGetProductHandler_ReaderError(t *testing.T) {
	errDB := errors.New("connection refused")
	h := usecase.NewGetProductHandler(&fakeReader{err: errDB})

	_, err := h.Handle(t.Context(), usecase.GetProductQuery{ID: "01980a5c-1c00-7000-8000-000000000001"})

	require.ErrorIs(t, err, errDB)
	require.NotErrorIs(t, err, usecase.ErrNotFound)
	assert.NotErrorIs(t, err, usecase.ErrInvalidArgument)
}
