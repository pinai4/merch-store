package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	grpcv1 "github.com/pinai4/merch-store/services/catalog/internal/adapters/in/grpc/v1"
	"github.com/pinai4/merch-store/services/catalog/internal/adapters/out/postgres"
	"github.com/pinai4/merch-store/services/catalog/internal/usecase"
	"github.com/pinai4/merch-store/services/catalog/migrations"

	catalogv1 "github.com/pinai4/merch-store/contracts/gen/go/proto/merch/catalog/v1"
	"github.com/pinai4/merch-store/platform/auth"
	"github.com/pinai4/merch-store/platform/closer"
	"github.com/pinai4/merch-store/platform/grpcx"
	"github.com/pinai4/merch-store/platform/logger"
	"github.com/pinai4/merch-store/platform/migrator"
	potel "github.com/pinai4/merch-store/platform/otel"
)

// postgresPingTimeout limits the first connection to the database, so that a
// server that does not answer stops the start instead of blocking it.
const postgresPingTimeout = 10 * time.Second

// App is the catalog service: the resources its components share and the
// components that run on them.
type App struct {
	log    *slog.Logger
	closer *closer.Closer

	// components run in Run; the set is fixed in New.
	components []component
}

// component is a part of the service that runs until it is stopped: a gRPC
// server, a Kafka consumer, a worker. serve blocks until ctx is done and then
// returns nil, or returns an error when the component cannot run. The
// component is stopped by the shutdown step its builder registered.
type component struct {
	name  string
	serve func(ctx context.Context) error
}

// New builds the service from cfg: first the resources shared by the
// components, then the components. It applies the database migrations, so the
// components start on the current schema. ctx bounds the background work started
// here, such as the refresh of the token signing keys; pass the context that
// is cancelled when the service stops. Every resource and component registers
// its shutdown step right after it is created; when New fails, what was
// created so far is released.
//
// cfg must come from config.Load, which validates it.
func New(ctx context.Context, cfg Config) (_ *App, err error) {
	log := logger.New(cfg.Log, os.Stdout)
	c := closer.New(cfg.ShutdownTimeout)
	defer func() {
		if err != nil {
			err = errors.Join(err, c.Close(context.WithoutCancel(ctx)))
		}
	}()

	// Resources shared by the components.
	shutdownOtel, err := potel.Setup(ctx)
	if err != nil {
		return nil, err
	}
	c.Add("otel", shutdownOtel)

	pool, err := newPostgresPool(ctx, cfg.DatabaseURL, c)
	if err != nil {
		return nil, err
	}
	if err := migrator.Up(ctx, pool, migrations.FS); err != nil {
		return nil, err
	}

	// Components.
	grpcServer, err := newGRPCServer(ctx, cfg, log, c, pool)
	if err != nil {
		return nil, err
	}

	return &App{log: log, closer: c, components: []component{grpcServer}}, nil
}

// Run runs all components until ctx is done or one of them fails, which
// stops the others, and then runs the shutdown steps. It returns the errors of
// the components and of the shutdown joined; nil means a clean stop.
func (a *App) Run(ctx context.Context) error {
	runCtx, stopAll := context.WithCancel(ctx)
	defer stopAll()

	errs := make([]error, len(a.components))
	var wg sync.WaitGroup
	for i, comp := range a.components {
		wg.Go(func() {
			if err := comp.serve(runCtx); err != nil {
				a.log.ErrorContext(ctx, "component failed", "component", comp.name, "err", err)
				errs[i] = fmt.Errorf("%s: %w", comp.name, err)
				stopAll()
			}
		})
	}
	wg.Wait()

	a.log.InfoContext(ctx, "shutting down")
	// ctx is already cancelled on a signal; the shutdown gets a fresh one.
	if err := a.closer.Close(context.WithoutCancel(ctx)); err != nil {
		a.log.ErrorContext(ctx, "shutdown", "err", err)
		errs = append(errs, err)
	} else {
		a.log.InfoContext(ctx, "stopped")
	}
	return errors.Join(errs...)
}

// newPostgresPool returns a connection pool to the database at url after
// checking that the database answers.
func newPostgresPool(ctx context.Context, url string, c *closer.Closer) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("postgres: %w", err)
	}
	// Close waits until every connection is returned to the pool; the closer
	// limits the wait.
	c.Add("postgres", func(context.Context) error { pool.Close(); return nil })

	pingCtx, cancel := context.WithTimeout(ctx, postgresPingTimeout)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		return nil, fmt.Errorf("postgres: ping: %w", err)
	}
	return pool, nil
}

// newGRPCServer builds the gRPC server of every served API version with the
// auth interceptor and its token verifier, and the use cases it calls with
// their ports on pool. It fails when a registered method has no rule in the
// auth policy.
func newGRPCServer(ctx context.Context, cfg Config, log *slog.Logger, c *closer.Closer, pool *pgxpool.Pool) (component, error) {
	verifier, err := auth.NewVerifier(ctx, cfg.Auth, log)
	if err != nil {
		return component{}, err
	}
	policy := grpcv1.Policy()
	srv := grpcx.NewServer(cfg.GRPC, log, grpcx.WithUnaryInterceptors(auth.UnaryInterceptor(verifier, policy)))
	products := postgres.NewProductReader(pool)
	catalogv1.RegisterCatalogServiceServer(srv.GRPC(), grpcv1.NewCatalogServer(
		usecase.NewListProductsHandler(products),
		usecase.NewGetProductHandler(products),
		usecase.NewGetVariantsHandler(products),
	))

	if err := policy.Check(srv.GRPC().GetServiceInfo()); err != nil {
		return component{}, fmt.Errorf("auth policy: %w", err)
	}
	c.Add("grpc server", srv.Stop)
	return component{name: "grpc server", serve: srv.Serve}, nil
}
