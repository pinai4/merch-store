package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"sync"

	grpcv1 "github.com/pinai4/merch-store/services/catalog/internal/adapters/in/grpc/v1"

	"github.com/pinai4/merch-store/platform/auth"
	"github.com/pinai4/merch-store/platform/closer"
	"github.com/pinai4/merch-store/platform/grpcx"
	"github.com/pinai4/merch-store/platform/logger"
	potel "github.com/pinai4/merch-store/platform/otel"
	catalogv1 "github.com/pinai4/merch-store/shared/gen/go/proto/merch/catalog/v1"
)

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
// components, then the components. ctx bounds the background work started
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

	// Components.
	grpcServer, err := newGRPCServer(ctx, cfg, log, c)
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

// newGRPCServer builds the gRPC server of every served API version with the
// auth interceptor and its token verifier. It fails when a registered method
// has no rule in the auth policy.
func newGRPCServer(ctx context.Context, cfg Config, log *slog.Logger, c *closer.Closer) (component, error) {
	verifier, err := auth.NewVerifier(ctx, cfg.Auth, log)
	if err != nil {
		return component{}, err
	}
	policy := grpcv1.Policy()
	srv := grpcx.New(cfg.GRPC, log, grpcx.WithUnaryInterceptors(auth.UnaryInterceptor(verifier, policy)))
	catalogv1.RegisterCatalogServiceServer(srv.GRPC(), grpcv1.NewCatalogServer())

	if err := policy.Check(srv.GRPC().GetServiceInfo()); err != nil {
		return component{}, fmt.Errorf("auth policy: %w", err)
	}
	c.Add("grpc server", srv.Stop)
	return component{name: "grpc server", serve: srv.Serve}, nil
}
