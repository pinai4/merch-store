package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/pinai4/merch-store/services/catalog/migrations"

	"github.com/pinai4/merch-store/platform/closer"
	"github.com/pinai4/merch-store/platform/migrator"
)

// seedCloseTimeout limits closing the connections after the seed.
const seedCloseTimeout = 5 * time.Second

// Seed applies the migrations to the database at databaseURL and runs sql, one
// or more statements, in one transaction. The caller passes the data, so the
// service binary does not embed it.
func Seed(ctx context.Context, databaseURL, sql string) (err error) {
	c := closer.New(seedCloseTimeout)
	defer func() { err = errors.Join(err, c.Close(context.WithoutCancel(ctx))) }()

	pool, err := newPostgresPool(ctx, databaseURL, c)
	if err != nil {
		return err
	}
	if err := migrator.Up(ctx, pool, migrations.FS); err != nil {
		return err
	}
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, sql)
		return err
	})
	if err != nil {
		return fmt.Errorf("seed: %w", err)
	}
	return nil
}
