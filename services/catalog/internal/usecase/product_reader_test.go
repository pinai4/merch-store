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
	offset int
	limit  int
	id     string
	skus   []string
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

func (f *fakeReader) GetVariants(_ context.Context, skus []string) ([]usecase.ProductVariantView, error) {
	f.calls = append(f.calls, readerCall{skus: skus})
	if f.err != nil {
		return nil, f.err
	}
	var variants []usecase.ProductVariantView
	for _, p := range f.products {
		for _, v := range p.Variants {
			if slices.Contains(skus, v.SKU) {
				variants = append(variants, usecase.ProductVariantView{VariantView: v, ProductID: p.ID, ProductTitle: p.Title})
			}
		}
	}
	return variants, nil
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
