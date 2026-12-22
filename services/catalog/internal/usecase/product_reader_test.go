package usecase_test

import (
	"context"
	"fmt"
	"slices"

	"github.com/pinai4/merch-store/services/catalog/internal/usecase"
)

// fakeReader serves products from memory, ordered by id, and records the calls
// that read products.
type fakeReader struct {
	products []usecase.ProductView
	err      error
	countErr error
	calls    []readerCall
}

type readerCall struct {
	offset  int
	afterID string
	limit   int
	id      string
}

func (f *fakeReader) ListProducts(_ context.Context, offset, limit int) ([]usecase.ProductView, error) {
	f.calls = append(f.calls, readerCall{offset: offset, limit: limit})
	if f.err != nil {
		return nil, f.err
	}
	start := min(offset, len(f.products))
	end := min(start+limit, len(f.products))
	return f.products[start:end], nil
}

// CountProducts is not recorded in calls.
func (f *fakeReader) CountProducts(context.Context) (int, error) {
	return len(f.products), f.countErr
}

func (f *fakeReader) ListProductsAfter(_ context.Context, afterID string, limit int) ([]usecase.ProductView, error) {
	f.calls = append(f.calls, readerCall{afterID: afterID, limit: limit})
	if f.err != nil {
		return nil, f.err
	}
	start := slices.IndexFunc(f.products, func(p usecase.ProductView) bool { return p.ID > afterID })
	if start < 0 {
		return nil, nil
	}
	end := min(start+limit, len(f.products))
	return f.products[start:end], nil
}

func (f *fakeReader) GetProduct(_ context.Context, id string) (usecase.ProductView, error) {
	f.calls = append(f.calls, readerCall{id: id})
	if f.err != nil {
		return usecase.ProductView{}, f.err
	}
	i := slices.IndexFunc(f.products, func(p usecase.ProductView) bool { return p.ID == id })
	if i < 0 {
		return usecase.ProductView{}, usecase.ErrNotFound
	}
	return f.products[i], nil
}

// newProducts returns n products with UUID ids in ascending order.
func newProducts(n int) []usecase.ProductView {
	products := make([]usecase.ProductView, n)
	for i := range products {
		products[i] = usecase.ProductView{
			ID:    fmt.Sprintf("01980a5c-1c00-7000-8000-%012d", i+1),
			Title: fmt.Sprintf("Product %d", i+1),
			Variants: []usecase.VariantView{
				{SKU: fmt.Sprintf("SKU-%d", i+1), PriceCents: 100},
			},
		}
	}
	return products
}
