// Package redistest gives integration tests an empty Redis, running in a
// container started by testcontainers-go (docs/architecture/README.md §12).
//
//	//go:build integration
//
//	package redis_test
//
//	func TestCartRepository(t *testing.T) {
//		client := redistest.Client(t)
//		// ... test the repository against client
//	}
//
// # Isolation
//
// Every call returns a client of its own empty Redis. Tests do not share
// keys. A test must not rely on how Redis is provided: today each call starts
// its own container, which may change.
//
// The client connects as the default user, without a password and with access
// to every key. The users and the settings of deploy/redis/ are not applied,
// so a test does not notice a command that the user of a service may not run.
//
// The modules bundled with the image, such as JSON and search, are not loaded,
// as in the local stack: their commands fail in a test too.
//
// # Docker
//
// The tests need a running Docker daemon. When it cannot be reached, [Client]
// fails the test with a message that starts with
// "redistest: Docker is not available"; it never skips the test.
//
// The client is closed and the container removed by t.Cleanup, after the test
// and its subtests finish. If the test process is killed, the testcontainers
// reaper (Ryuk) removes the container.
package redistest
