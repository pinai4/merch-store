package usecase_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pinai4/merch-store/services/catalog/internal/usecase"
)

// newSKUs returns n different SKUs in ascending order.
func newSKUs(n int) []string {
	skus := make([]string, n)
	for i := range skus {
		skus[i] = fmt.Sprintf("SKU-%03d", i+1)
	}
	return skus
}

func TestGetVariantsHandler_Found(t *testing.T) {
	reader := &fakeReader{products: newProducts(3)}
	h := usecase.NewGetVariantsHandler(reader)

	got, err := h.Handle(t.Context(), usecase.GetVariantsQuery{SKUs: []string{"SKU-3", "NOPE", "SKU-1"}})
	require.NoError(t, err)

	assert.Equal(t, []usecase.ProductVariantView{
		{
			SKU:          "SKU-1",
			PriceCents:   100,
			ProductID:    "01980a5c-1c00-7000-8000-000000000001",
			ProductTitle: "Product 1",
		},
		{
			SKU:          "SKU-3",
			PriceCents:   100,
			ProductID:    "01980a5c-1c00-7000-8000-000000000003",
			ProductTitle: "Product 3",
		},
	}, got)
	assert.Len(t, reader.calls, 1, "one call for all SKUs")
}

func TestGetVariantsHandler_SKUsRead(t *testing.T) {
	tests := []struct {
		name string
		skus []string
		want []string
	}{
		{"a repeated SKU is read once", []string{"B", "A", "B"}, []string{"A", "B"}},
		{"the maximum is accepted", newSKUs(50), newSKUs(50)},
		{"an empty SKU is left out", []string{"", "A"}, []string{"A"}},
		{"a SKU with a zero byte is left out", []string{"A\x00", "A"}, []string{"A"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := &fakeReader{}
			h := usecase.NewGetVariantsHandler(reader)

			_, err := h.Handle(t.Context(), usecase.GetVariantsQuery{SKUs: tt.skus})
			require.NoError(t, err)

			assert.Equal(t, []readerCall{{skus: tt.want}}, reader.calls)
		})
	}

	t.Run("nothing is read when no SKU can exist", func(t *testing.T) {
		reader := &fakeReader{}
		h := usecase.NewGetVariantsHandler(reader)

		got, err := h.Handle(t.Context(), usecase.GetVariantsQuery{SKUs: []string{""}})
		require.NoError(t, err)

		assert.Empty(t, got)
		assert.Empty(t, reader.calls)
	})

	t.Run("the query is not changed", func(t *testing.T) {
		skus := []string{"B", "", "A", "B"}
		h := usecase.NewGetVariantsHandler(&fakeReader{})

		_, err := h.Handle(t.Context(), usecase.GetVariantsQuery{SKUs: skus})
		require.NoError(t, err)

		assert.Equal(t, []string{"B", "", "A", "B"}, skus)
	})
}

func TestGetVariantsHandler_InvalidNumberOfSKUs(t *testing.T) {
	repeated := make([]string, 51)
	for i := range repeated {
		repeated[i] = "A"
	}
	tests := []struct {
		name        string
		skus        []string
		wantMessage string
	}{
		{"no SKU", nil, "at least one SKU is required"},
		{"above the maximum", newSKUs(51), "at most 50 SKUs are allowed, got 51"},
		{"repeated SKUs count", repeated, "at most 50 SKUs are allowed, got 51"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := &fakeReader{}
			h := usecase.NewGetVariantsHandler(reader)

			_, err := h.Handle(t.Context(), usecase.GetVariantsQuery{SKUs: tt.skus})

			require.ErrorIs(t, err, usecase.ErrInvalidArgument)
			require.ErrorContains(t, err, tt.wantMessage)
			assert.Empty(t, reader.calls)
		})
	}
}

func TestGetVariantsHandler_ReaderError(t *testing.T) {
	errDB := errors.New("connection refused")
	h := usecase.NewGetVariantsHandler(&fakeReader{err: errDB})

	_, err := h.Handle(t.Context(), usecase.GetVariantsQuery{SKUs: []string{"A"}})

	require.ErrorIs(t, err, errDB)
	assert.NotErrorIs(t, err, usecase.ErrInvalidArgument)
}
