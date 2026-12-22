package v1

import (
	"context"

	"github.com/pinai4/merch-store/services/catalog/internal/usecase"

	catalogv1 "github.com/pinai4/merch-store/shared/gen/go/proto/merch/catalog/v1"
)

// CatalogServer serves merch.catalog.v1.CatalogService.
type CatalogServer struct {
	catalogv1.UnimplementedCatalogServiceServer

	listProducts *usecase.ListProductsHandler
	getProduct   *usecase.GetProductHandler
}

// NewCatalogServer returns the CatalogService server on the use case
// handlers.
func NewCatalogServer(listProducts *usecase.ListProductsHandler, getProduct *usecase.GetProductHandler) *CatalogServer {
	return &CatalogServer{listProducts: listProducts, getProduct: getProduct}
}

// ListProducts returns a page of products.
func (s *CatalogServer) ListProducts(ctx context.Context, req *catalogv1.ListProductsRequest) (*catalogv1.ListProductsResponse, error) {
	res, err := s.listProducts.Handle(ctx, usecase.ListProductsQuery{
		PageSize:  int(req.GetPageSize()),
		Page:      int(req.GetPage()),
		PageToken: req.GetPageToken(),
	})
	if err != nil {
		return nil, toStatus(err)
	}

	products := make([]*catalogv1.Product, len(res.Products))
	for i, p := range res.Products {
		products[i] = toProduct(p)
	}
	return &catalogv1.ListProductsResponse{
		Products:      products,
		NextPageToken: res.NextPageToken,
		TotalSize:     int32(res.TotalSize), //nolint:gosec // G115: the number of products fits in int32
	}, nil
}

// GetProduct returns one product with its variants.
func (s *CatalogServer) GetProduct(ctx context.Context, req *catalogv1.GetProductRequest) (*catalogv1.GetProductResponse, error) {
	p, err := s.getProduct.Handle(ctx, usecase.GetProductQuery{ID: req.GetId()})
	if err != nil {
		return nil, toStatus(err)
	}
	return &catalogv1.GetProductResponse{Product: toProduct(p)}, nil
}

// toProduct converts a product read model to its message.
func toProduct(p usecase.ProductView) *catalogv1.Product {
	variants := make([]*catalogv1.Variant, len(p.Variants))
	for i, v := range p.Variants {
		variants[i] = &catalogv1.Variant{
			Sku:        v.SKU,
			Attributes: v.Attributes,
			PriceCents: v.PriceCents,
		}
	}
	return &catalogv1.Product{
		Id:          p.ID,
		Title:       p.Title,
		Description: p.Description,
		Variants:    variants,
	}
}
