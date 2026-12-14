// Package seed loads the demo data of the catalog for local development. Only
// cmd/seed imports it, so the service binary does not carry the data.
package seed

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/pinai4/merch-store/services/catalog/migrations"

	"github.com/pinai4/merch-store/platform/migrator"
)

// demo inserts the demo products and their variants.
//
//go:embed demo.sql
var demo string

// Config is the part of the service's environment the seed needs.
type Config struct {
	// DatabaseURL is the connection string of the catalog database. It holds
	// the password, so it must not be logged.
	DatabaseURL string `env:"DATABASE_URL,required,notEmpty"`
}

// Run applies the migrations, then loads the demo data in one transaction.
// Running it again leaves the existing rows as they are.
func Run(ctx context.Context, cfg Config) error {
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("postgres: %w", err)
	}
	defer pool.Close()

	if err := migrator.Up(ctx, pool, migrations.FS); err != nil {
		return err
	}
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, demo)
		return err
	})
	if err != nil {
		return fmt.Errorf("load demo data: %w", err)
	}
	return nil
}
