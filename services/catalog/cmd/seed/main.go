// Command seed applies the migrations of the catalog database and loads the
// demo products into it. It is a separate binary so that the service does not
// carry the demo data.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/pinai4/merch-store/services/catalog/internal/app/seed"

	"github.com/pinai4/merch-store/platform/closer"
	"github.com/pinai4/merch-store/platform/config"
)

func main() {
	os.Exit(run())
}

// run returns the exit code.
func run() int {
	cfg, err := config.Load[seed.Config]()
	if err != nil {
		fmt.Fprintf(os.Stderr, "catalog seed: invalid configuration:\n%v\n", err)
		return 1
	}

	ctx, stop := closer.SignalContext(context.Background())
	defer stop()

	if err := seed.Run(ctx, cfg); err != nil {
		fmt.Fprintf(os.Stderr, "catalog seed: %v\n", err)
		return 1
	}
	fmt.Println("catalog seed: the demo products are loaded")
	return 0
}
