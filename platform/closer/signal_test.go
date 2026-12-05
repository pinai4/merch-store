//go:build unix

package closer_test

import (
	"os"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pinai4/merch-store/platform/closer"
)

// TestSIGTERMRunsTheSteps sends SIGTERM to the test process. SignalContext
// catches it, so the process keeps running and the steps run as in main.
func TestSIGTERMRunsTheSteps(t *testing.T) {
	ctx, stop := closer.SignalContext(t.Context())
	defer stop()

	var rec recorder
	c := closer.New(time.Second)
	c.Add("first", rec.step("first", nil))
	c.Add("second", rec.step("second", nil))

	require.NoError(t, syscall.Kill(os.Getpid(), syscall.SIGTERM))

	select {
	case <-ctx.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("SIGTERM did not cancel the signal context")
	}

	require.NoError(t, c.Close(t.Context()))
	assert.Equal(t, []string{"second", "first"}, rec.ran())
}
