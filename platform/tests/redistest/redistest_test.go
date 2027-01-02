//go:build integration

package redistest_test

import (
	"net"
	"strconv"
	"testing"

	"github.com/moby/moby/client"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"

	"github.com/pinai4/merch-store/platform/testcontainers/redistest"
)

func TestClientReadsAndWrites(t *testing.T) {
	rdb := redistest.Client(t)

	require.NoError(t, rdb.Set(t.Context(), "cart:test", "value", 0).Err())

	got, err := rdb.Get(t.Context(), "cart:test").Result()
	require.NoError(t, err)
	assert.Equal(t, "value", got)
}

func TestClientStartsEmptyRedis(t *testing.T) {
	first := redistest.Client(t)
	require.NoError(t, first.Set(t.Context(), "cart:test", "value", 0).Err())

	second := redistest.Client(t)

	size, err := second.DBSize(t.Context()).Result()
	require.NoError(t, err)
	assert.Zero(t, size, "keys in the second Redis")
}

// The local stack runs Redis without the modules bundled with the image, so a
// test must not pass with a command of theirs.
func TestClientHasNoBundledModules(t *testing.T) {
	rdb := redistest.Client(t)

	err := rdb.Do(t.Context(), "JSON.SET", "cart:test", "$", "1").Err()
	require.ErrorContains(t, err, "unknown command")
}

func TestClientRemovesContainerAfterTest(t *testing.T) {
	docker, err := testcontainers.NewDockerClientWithOpts(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() { _ = docker.Close() })

	var id string
	t.Run("uses client", func(t *testing.T) {
		rdb := redistest.Client(t)
		_, port, err := net.SplitHostPort(rdb.Options().Addr)
		require.NoError(t, err)
		id = containerWithPublicPort(t, docker, port)
	})
	require.NotEmpty(t, id)

	list, err := docker.ContainerList(t.Context(), client.ContainerListOptions{
		All:     true,
		Filters: make(client.Filters).Add("id", id),
	})
	require.NoError(t, err)
	assert.Empty(t, list.Items, "container %s is removed", id)
}

// containerWithPublicPort returns the id of the running container that
// publishes port on the host.
func containerWithPublicPort(t *testing.T, docker *testcontainers.DockerClient, port string) string {
	t.Helper()

	list, err := docker.ContainerList(t.Context(), client.ContainerListOptions{})
	require.NoError(t, err)

	for _, ctr := range list.Items {
		for _, p := range ctr.Ports {
			if strconv.Itoa(int(p.PublicPort)) == port {
				return ctr.ID
			}
		}
	}
	require.Failf(t, "container not found", "no running container publishes port %s", port)

	return ""
}
