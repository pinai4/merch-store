package v1

import (
	"github.com/pinai4/merch-store/platform/auth"
	catalogv1 "github.com/pinai4/merch-store/shared/gen/go/proto/merch/catalog/v1"
)

// Policy returns the access rules of the methods of merch.catalog.v1. The
// product listing is public: guests browse the catalog
// (docs/architecture/README.md §5.4).
func Policy() auth.Policy {
	return auth.Policy{
		catalogv1.CatalogService_ListProducts_FullMethodName: auth.Public(),
		catalogv1.CatalogService_GetProduct_FullMethodName:   auth.Public(),
	}
}
