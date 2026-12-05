package closer

import (
	"sync"
	"testing"
)

// TestDeliberateRace checks that CI runs the race detector. It is reverted
// before merge.
func TestDeliberateRace(t *testing.T) {
	var n int
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() { n++ })
	}
	wg.Wait()
	t.Log(n)
}
