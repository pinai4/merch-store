package usecase

import "github.com/google/uuid"

// validProductID reports whether id has the form of a product id: a UUID in
// canonical form, as the queries return it. Anything else was not issued by
// the catalog and would fail in the database instead.
func validProductID(id string) bool {
	parsed, err := uuid.Parse(id)
	return err == nil && parsed.String() == id
}
