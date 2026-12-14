// Package seed holds the demo data of the catalog for local development.
package seed

import _ "embed"

// Demo is the SQL that inserts the demo products and their variants.
//
//go:embed demo.sql
var Demo string
