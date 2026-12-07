package migrator

import (
	"context"
	"errors"
	"fmt"
	"io/fs"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
)

// Up applies the migrations in migrations that are not applied yet, in
// version order. The migration files are at the root of migrations. Up
// returns nil when there is nothing to apply.
//
// When a migration fails, the error names its file; the migrations before it
// stay applied.
func Up(ctx context.Context, pool *pgxpool.Pool, migrations fs.FS) (err error) {
	// The *sql.DB borrows connections from the pool; closing it does not
	// close the pool.
	db := stdlib.OpenDBFromPool(pool)
	defer func() {
		if cerr := db.Close(); cerr != nil {
			err = errors.Join(err, fmt.Errorf("close migration connection: %w", cerr))
		}
	}()

	locker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		return fmt.Errorf("create migration lock: %w", err)
	}

	provider, err := goose.NewProvider(goose.DialectPostgres, db, migrations, goose.WithSessionLocker(locker))
	if err != nil {
		return fmt.Errorf("load migrations: %w", err)
	}

	if _, err := provider.Up(ctx); err != nil {
		// err is returned whole: goose joins into it the errors of releasing
		// the lock and the connection.
		if partial, ok := errors.AsType[*goose.PartialError](err); ok {
			return fmt.Errorf("apply migration %s: %w", partial.Failed.Source.Path, err)
		}

		return fmt.Errorf("apply migrations: %w", err)
	}

	return nil
}
