package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pinai4/merch-store/platform/closer"
	"github.com/pinai4/merch-store/platform/logger"
)

// TestNew_DatabaseUnavailable checks that the service does not start without
// its database and that the error does not show the password.
func TestNew_DatabaseUnavailable(t *testing.T) {
	t.Setenv("OTEL_TRACES_EXPORTER", "none")
	tests := []struct {
		name string
		url  string
	}{
		{"nothing listens on the port", fmt.Sprintf("postgres://catalog:s3cret@127.0.0.1:%d/catalog", freePort(t))},
		{"malformed URL", "postgres://catalog:s3cret@127.0.0.1:port/catalog"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := New(t.Context(), Config{
				Log:             logger.Config{Level: "error", Format: "text"},
				DatabaseURL:     tt.url,
				ShutdownTimeout: 5 * time.Second,
			})

			require.ErrorContains(t, err, "postgres: ")
			assert.NotContains(t, err.Error(), "s3cret")
		})
	}
}

func TestRun(t *testing.T) {
	// blocking is a component that runs until its context is done.
	blocking := func(stopped *bool) component {
		return component{name: "blocking", serve: func(ctx context.Context) error {
			<-ctx.Done()
			*stopped = true
			return nil
		}}
	}
	// newApp returns an App with comps and a shutdown step that records it ran.
	newApp := func(closed *bool, comps ...component) *App {
		c := closer.New(5 * time.Second)
		c.Add("step", func(context.Context) error { *closed = true; return nil })
		return &App{log: slog.New(slog.DiscardHandler), closer: c, components: comps}
	}

	t.Run("a failing component stops the others and its error is returned", func(t *testing.T) {
		var stopped, closed bool
		failing := component{name: "failing", serve: func(context.Context) error {
			return errors.New("cannot listen")
		}}
		a := newApp(&closed, blocking(&stopped), failing)

		err := a.Run(t.Context())

		require.EqualError(t, err, "failing: cannot listen")
		assert.True(t, stopped, "the other component is stopped")
		assert.True(t, closed, "the shutdown steps run")
	})

	t.Run("cancelling the context stops every component cleanly", func(t *testing.T) {
		var stoppedA, stoppedB, closed bool
		a := newApp(&closed, blocking(&stoppedA), blocking(&stoppedB))
		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		require.NoError(t, a.Run(ctx))
		assert.True(t, stoppedA)
		assert.True(t, stoppedB)
		assert.True(t, closed)
	})
}

// freePort returns a TCP port that was free a moment ago.
func freePort(t *testing.T) int {
	t.Helper()
	lis, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	port := lis.Addr().(*net.TCPAddr).Port
	require.NoError(t, lis.Close())
	return port
}
