package redistest

import (
	"testing"

	"github.com/redis/go-redis/v9"
	"github.com/testcontainers/testcontainers-go"
	tcredis "github.com/testcontainers/testcontainers-go/modules/redis"
)

// Image is the Redis image of the integration tests. It is the only copy of
// the tag in Go code. Keep it equal to the image of the redis service in
// deploy/compose/compose.yaml, and change the two together
// (docs/process/dependencies.md).
const Image = "redis:8.12.2-alpine"

// Client starts an empty Redis and returns a client connected to it.
//
// The client is closed and Redis removed when the test and its subtests
// finish. Client fails the test when Docker is not available or Redis does not
// start.
func Client(t testing.TB) *redis.Client {
	t.Helper()

	requireDocker(t)

	ctr, err := tcredis.Run(t.Context(), Image,
		// The entrypoint of the image loads the bundled modules (JSON, search
		// and others) only when the command is redis-server itself. Started
		// through a shell, Redis runs without them, as with
		// deploy/redis/start.sh.
		testcontainers.WithCmd("sh", "-c", "exec redis-server"),
	)
	// Registered before the error check: a container that started but did not
	// become ready is removed too.
	testcontainers.CleanupContainer(t, ctr)
	if err != nil {
		t.Fatalf("redistest: start redis container: %v", err)
	}

	url, err := ctr.ConnectionString(t.Context())
	if err != nil {
		t.Fatalf("redistest: redis connection string: %v", err)
	}
	opts, err := redis.ParseURL(url)
	if err != nil {
		t.Fatalf("redistest: parse redis connection string: %v", err)
	}

	client := redis.NewClient(opts)
	// Registered after the container cleanup, so it runs before it: the client
	// is closed while Redis is still up.
	t.Cleanup(func() { _ = client.Close() })

	if err := client.Ping(t.Context()).Err(); err != nil {
		t.Fatalf("redistest: connect to redis: %v", err)
	}

	return client
}

// requireDocker fails the test when the Docker daemon cannot be reached.
// Without this check the failure surfaces as a low-level client error, or as
// a panic when no Docker host can be found at all.
func requireDocker(t testing.TB) {
	t.Helper()

	provider, err := testcontainers.NewDockerProvider()
	if err == nil {
		// Health closes the provider.
		err = provider.Health(t.Context())
	}
	if err != nil {
		t.Fatalf("redistest: Docker is not available; integration tests need a running Docker daemon: %v", err)
	}
}
