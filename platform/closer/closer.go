package closer

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"
)

// Closer holds the shutdown steps of a service. Create it with [New].
type Closer struct {
	timeout time.Duration

	mu      sync.Mutex
	steps   []step
	closing bool

	once sync.Once
	err  error
}

type step struct {
	name string
	fn   func(context.Context) error
}

// New returns a Closer whose [Closer.Close] runs all steps within timeout.
//
// New panics when timeout is not positive, because that is a mistake in the
// service's wiring.
func New(timeout time.Duration) *Closer {
	if timeout <= 0 {
		panic(fmt.Sprintf("closer: timeout must be positive, got %s", timeout))
	}
	return &Closer{timeout: timeout}
}

// Add registers a shutdown step. name identifies the step in the error
// returned by [Closer.Close]. Steps run in reverse order of registration.
//
// Add is safe for concurrent use. It panics when Close has already started.
func (c *Closer) Add(name string, fn func(context.Context) error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closing {
		panic(fmt.Sprintf("closer: Add(%q) after Close", name))
	}
	c.steps = append(c.steps, step{name: name, fn: fn})
}

// Close runs the registered steps in reverse order of registration under one
// deadline and returns the joined errors of all steps (see the package
// documentation). It runs the steps once; later calls return the same
// result.
func (c *Closer) Close(ctx context.Context) error {
	c.once.Do(func() {
		c.err = c.close(ctx)
	})
	return c.err
}

func (c *Closer) close(ctx context.Context) error {
	c.mu.Lock()
	c.closing = true
	steps := c.steps
	c.mu.Unlock()

	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	var errs []error
	for _, s := range slices.Backward(steps) {
		if err := ctx.Err(); err != nil {
			errs = append(errs, fmt.Errorf("%s: not run: %w", s.name, err))
			continue
		}
		if err := run(ctx, s.fn); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", s.name, err))
		}
	}
	return errors.Join(errs...)
}

// run calls fn and waits until it returns or ctx is done, whichever comes
// first. A step that ignores ctx is left running.
func run(ctx context.Context, fn func(context.Context) error) error {
	done := make(chan error, 1)
	go func() {
		done <- fn(ctx)
	}()

	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		// Prefer the step's own result if it returned at the same moment.
		select {
		case err := <-done:
			return err
		default:
			return ctx.Err()
		}
	}
}
