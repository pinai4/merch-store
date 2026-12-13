package main

import (
	"context"
	"fmt"
	"os"

	"github.com/pinai4/merch-store/services/catalog/internal/app"

	"github.com/pinai4/merch-store/platform/closer"
	"github.com/pinai4/merch-store/platform/config"
)

func main() {
	os.Exit(run())
}

// run returns the exit code. Errors before the service is built go to
// stderr; Run logs its own errors.
func run() int {
	cfg, err := config.Load[app.Config]()
	if err != nil {
		fmt.Fprintf(os.Stderr, "catalog: invalid configuration:\n%v\n", err)
		return 1
	}

	ctx, stop := closer.SignalContext(context.Background())
	defer stop()

	a, err := app.New(ctx, cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "catalog: start: %v\n", err)
		return 1
	}
	if err := a.Run(ctx); err != nil {
		return 1
	}
	return 0
}
