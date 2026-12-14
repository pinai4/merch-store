// Command seed applies the migrations of the catalog database and loads the
// demo products into it. It is a separate binary so that the service does not
// carry the demo data.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/pinai4/merch-store/services/catalog/internal/app"
	"github.com/pinai4/merch-store/services/catalog/internal/seed"

	"github.com/pinai4/merch-store/platform/closer"
	"github.com/pinai4/merch-store/platform/config"
)

// seedConfig is the part of the service's environment the command needs.
type seedConfig struct {
	DatabaseURL string `env:"DATABASE_URL,required"`
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "catalog seed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("catalog seed: the demo products are loaded")
}

func run() error {
	cfg, err := config.Load[seedConfig]()
	if err != nil {
		return fmt.Errorf("invalid configuration:\n%w", err)
	}
	ctx, stop := closer.SignalContext(context.Background())
	defer stop()
	return app.Seed(ctx, cfg.DatabaseURL, seed.Demo)
}
