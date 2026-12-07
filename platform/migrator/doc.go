// Package migrator applies the SQL migrations that a service embeds in its
// binary (ADR 0005: migrations live in the owning service).
//
// The service keeps its migrations in migrations/, embeds them and passes
// them to [Up] with the files at the root of the file system:
//
//	//go:embed migrations/*.sql
//	var migrationFiles embed.FS
//
//	func migrate(ctx context.Context, pool *pgxpool.Pool) error {
//		files, err := fs.Sub(migrationFiles, "migrations")
//		if err != nil {
//			return fmt.Errorf("migrations: %w", err)
//		}
//		return migrator.Up(ctx, pool, files)
//	}
//
// The service calls it at startup, before it serves requests, or from a
// command.
//
// # Migration files
//
// Migrations are run by goose (github.com/pressly/goose/v3). A file is named
// <version>_<name>.sql, for example 00001_create_products.sql, and versions
// are applied in ascending order. The file starts with the annotation that
// marks the up migration:
//
//	-- +goose Up
//	CREATE TABLE products (id bigint PRIMARY KEY, title text NOT NULL);
//
// A new migration must have a higher version than every applied one: when a
// lower version is added later, for example from a branch merged after
// 00003 was applied, Up fails with "detected 1 missing (out-of-order)
// migration" and applies nothing.
//
// Down migrations are not run by this package. The applied versions are
// recorded in the table goose_db_version.
//
// # Transactions, locking and errors
//
// Each migration runs in its own transaction. A migration that fails is
// rolled back, the migrations before it stay applied, and [Up] returns an
// error that names the file:
//
//	apply migration 00002_add_prices.sql: partial migration error (type:sql,version:2): ERROR: column "price" does not exist (SQLSTATE 42703)
//
// The next call starts from the failed migration. Running Up when everything
// is applied does nothing.
//
// Up holds a PostgreSQL advisory lock while it runs, so replicas that start
// at the same time apply each migration once: one applies them and the
// others wait for the lock, then find nothing to apply.
//
// The package does not log; the service logs the returned error.
package migrator
