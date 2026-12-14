// Package migrations embeds the SQL migrations of the catalog database. It
// holds nothing else: go:embed cannot read files of a parent directory, so the
// package sits next to the files it embeds and not under internal/
// (docs/architecture/README.md §8.1).
package migrations

import "embed"

// FS holds the migration files at its root, as migrator.Up expects them.
//
//go:embed *.sql
var FS embed.FS
