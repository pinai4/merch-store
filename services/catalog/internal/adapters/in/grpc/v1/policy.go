package v1

import (
	catalogv1 "github.com/pinai4/merch-store/contracts/gen/go/proto/merch/catalog/v1"
	"github.com/pinai4/merch-store/platform/auth"
)

// Policy returns the access rules of the methods of merch.catalog.v1. The
// whole API is public: guests browse the catalog
// (docs/architecture/README.md §5.4).
func Policy() auth.Policy {
	return auth.Policy{
		catalogv1.CatalogService_ListProducts_FullMethodName: auth.Public(),
		catalogv1.CatalogService_GetProduct_FullMethodName:   auth.Public(),
		catalogv1.CatalogService_GetVariants_FullMethodName:  auth.Public(),
	}
}
