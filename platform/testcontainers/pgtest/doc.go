// Package pgtest gives integration tests a Postgres database with a
// service's migrations applied, running in a container started by
// testcontainers-go (docs/architecture/README.md §12).
//
// The test passes the migrations the way the service passes them to
// [migrator.Up], with the files at the root of the file system:
//
//	//go:build integration
//
//	package postgres_test
//
//	func TestProductRepository(t *testing.T) {
//		// migrations is the fs.FS of the service's embedded migrations/*.sql,
//		// with the files at its root.
//		pool := pgtest.Pool(t, migrations)
//		// ... test the repository against pool
//	}
//
// # Isolation
//
// Every call returns its own empty database with the migrations applied.
// Tests do not share data and may commit their own transactions. A test must
// not rely on how the database is provided: today each call starts its own
// container, which may change to a shared container with a database per call.
//
// The database is tuned for speed, not durability: fsync,
// synchronous_commit and full_page_writes are off.
//
// # Docker
//
// The tests need a running Docker daemon. When it cannot be reached, [Pool]
// fails the test with a message that starts with
// "pgtest: Docker is not available"; it never skips the test.
//
// The pool is closed and the container removed by t.Cleanup, after the test
// and its subtests finish. If the test process is killed, the testcontainers
// reaper (Ryuk) removes the container.
package pgtest
