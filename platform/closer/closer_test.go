package closer_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pinai4/merch-store/platform/closer"
)

// recorder collects the names of the steps that ran, in order.
type recorder struct {
	mu    sync.Mutex
	names []string
}

func (r *recorder) step(name string, err error) func(context.Context) error {
	return func(context.Context) error {
		r.mu.Lock()
		defer r.mu.Unlock()
		r.names = append(r.names, name)
		return err
	}
}

func (r *recorder) ran() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.names...)
}

func TestReverseOrder(t *testing.T) {
	var rec recorder
	c := closer.New(time.Second)
	c.Add("first", rec.step("first", nil))
	c.Add("second", rec.step("second", nil))
	c.Add("third", rec.step("third", nil))

	require.NoError(t, c.Close(t.Context()))
	assert.Equal(t, []string{"third", "second", "first"}, rec.ran())
}

func TestFailingStepsDoNotStopTheOthers(t *testing.T) {
	errFirst := errors.New("first failed")
	errThird := errors.New("third failed")

	var rec recorder
	c := closer.New(time.Second)
	c.Add("first", rec.step("first", errFirst))
	c.Add("second", rec.step("second", nil))
	c.Add("third", rec.step("third", errThird))

	err := c.Close(t.Context())

	assert.Equal(t, []string{"third", "second", "first"}, rec.ran())
	require.ErrorIs(t, err, errFirst)
	require.ErrorIs(t, err, errThird)
	assert.Equal(t, "third: third failed\nfirst: first failed", err.Error())
}

func TestTimeout(t *testing.T) {
	const timeout = 50 * time.Millisecond
	// Generous bound for slow CI runners; far below a step that hangs forever.
	const bound = time.Second

	t.Run("a step gets a context cancelled at the deadline", func(t *testing.T) {
		// Close may return before the step does, so the step reports
		// through a channel.
		stepErr := make(chan error, 1)
		c := closer.New(timeout)
		c.Add("slow", func(ctx context.Context) error {
			<-ctx.Done()
			stepErr <- ctx.Err()
			return ctx.Err()
		})

		start := time.Now()
		err := c.Close(t.Context())

		assert.Less(t, time.Since(start), bound)
		require.ErrorIs(t, <-stepErr, context.DeadlineExceeded)
		require.ErrorIs(t, err, context.DeadlineExceeded)
		assert.Equal(t, "slow: context deadline exceeded", err.Error())
	})

	t.Run("Close returns within the timeout when a step ignores its context", func(t *testing.T) {
		release := make(chan struct{})
		t.Cleanup(func() { close(release) })

		var rec recorder
		c := closer.New(timeout)
		c.Add("not started", rec.step("not started", nil))
		c.Add("hanging", func(context.Context) error {
			<-release
			return nil
		})
		c.Add("before", rec.step("before", nil))

		start := time.Now()
		err := c.Close(t.Context())

		assert.Less(t, time.Since(start), bound)
		assert.Equal(t, []string{"before"}, rec.ran())
		require.ErrorIs(t, err, context.DeadlineExceeded)
		assert.Equal(t,
			"hanging: context deadline exceeded\n"+
				"not started: not run: context deadline exceeded",
			err.Error())
	})

	t.Run("an earlier deadline of the caller's context applies", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), timeout)
		defer cancel()

		c := closer.New(time.Hour)
		c.Add("slow", func(ctx context.Context) error {
			<-ctx.Done()
			return ctx.Err()
		})

		start := time.Now()
		err := c.Close(ctx)

		assert.Less(t, time.Since(start), bound)
		require.ErrorIs(t, err, context.DeadlineExceeded)
	})

	t.Run("a cancelled context runs no step", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		var rec recorder
		c := closer.New(time.Second)
		c.Add("step", rec.step("step", nil))

		err := c.Close(ctx)

		assert.Empty(t, rec.ran())
		require.ErrorIs(t, err, context.Canceled)
		assert.Equal(t, "step: not run: context canceled", err.Error())
	})
}

func TestCloseRunsOnce(t *testing.T) {
	errStep := errors.New("failed")

	var rec recorder
	c := closer.New(time.Second)
	c.Add("step", rec.step("step", errStep))

	first := c.Close(t.Context())
	second := c.Close(t.Context())

	assert.Equal(t, []string{"step"}, rec.ran())
	require.ErrorIs(t, first, errStep)
	assert.Equal(t, first, second)
}

func TestConcurrentCloseWaitsForTheFirst(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})

	c := closer.New(time.Second)
	c.Add("step", func(context.Context) error {
		close(started)
		<-release
		return errors.New("failed")
	})

	firstErr := make(chan error, 1)
	go func() { firstErr <- c.Close(t.Context()) }()
	<-started

	secondErr := make(chan error, 1)
	go func() { secondErr <- c.Close(t.Context()) }()

	select {
	case err := <-secondErr:
		t.Fatalf("second Close returned %v before the first finished", err)
	case <-time.After(20 * time.Millisecond):
	}

	close(release)
	first, second := <-firstErr, <-secondErr
	require.EqualError(t, first, "step: failed")
	assert.Equal(t, first, second)
}

func TestAddAfterClosePanics(t *testing.T) {
	c := closer.New(time.Second)
	require.NoError(t, c.Close(t.Context()))

	assert.PanicsWithValue(t, `closer: Add("late") after Close`, func() {
		c.Add("late", func(context.Context) error { return nil })
	})
}

func TestNewPanicsOnNonPositiveTimeout(t *testing.T) {
	assert.PanicsWithValue(t, "closer: timeout must be positive, got 0s", func() {
		closer.New(0)
	})
}
