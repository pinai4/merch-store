package v1

import (
	catalogv1 "github.com/pinai4/merch-store/shared/gen/go/proto/merch/catalog/v1"
)

// CatalogServer serves merch.catalog.v1.CatalogService. Methods it does not
// implement yet return Unimplemented.
type CatalogServer struct {
	catalogv1.UnimplementedCatalogServiceServer
}

// NewCatalogServer returns the CatalogService server.
func NewCatalogServer() *CatalogServer {
	return &CatalogServer{}
}
