//go:build integration

package pgtest_test

import (
	"embed"
	"io/fs"
	"testing"

	"github.com/moby/moby/client"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"

	"github.com/pinai4/merch-store/platform/testcontainers/pgtest"
)

//go:embed testdata/*.sql
var testdata embed.FS

func TestPoolAppliesMigrations(t *testing.T) {
	pool := pgtest.Pool(t, migrations(t))

	var exists bool
	err := pool.QueryRow(t.Context(), "SELECT to_regclass('products') IS NOT NULL").Scan(&exists)
	require.NoError(t, err)
	assert.True(t, exists, "table products exists")

	var version int64
	err = pool.QueryRow(t.Context(), "SELECT max(version_id) FROM goose_db_version WHERE is_applied").Scan(&version)
	require.NoError(t, err)
	assert.Equal(t, int64(1), version)
}

func TestPoolRemovesContainerAfterTest(t *testing.T) {
	docker, err := testcontainers.NewDockerClientWithOpts(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() { _ = docker.Close() })

	var id string
	t.Run("uses pool", func(t *testing.T) {
		pool := pgtest.Pool(t, migrations(t))
		id = containerWithPublicPort(t, docker, pool.Config().ConnConfig.Port)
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
func containerWithPublicPort(t *testing.T, docker *testcontainers.DockerClient, port uint16) string {
	t.Helper()

	list, err := docker.ContainerList(t.Context(), client.ContainerListOptions{})
	require.NoError(t, err)

	for _, ctr := range list.Items {
		for _, p := range ctr.Ports {
			if p.PublicPort == port {
				return ctr.ID
			}
		}
	}
	require.Failf(t, "container not found", "no running container publishes port %d", port)

	return ""
}

func migrations(t *testing.T) fs.FS {
	t.Helper()

	dir, err := fs.Sub(testdata, "testdata")
	require.NoError(t, err)

	return dir
}
