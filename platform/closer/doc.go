// Package closer stops a service gracefully: it runs the shutdown steps the
// service registered, in reverse order of registration, under one deadline.
//
// The service registers a step right after it creates a resource, so the
// resources are released in reverse order of creation: the gRPC server stops
// before the database pool it uses is closed. [SignalContext] gives a context
// that is cancelled on SIGINT or SIGTERM; when it is done, main calls
// [Closer.Close]:
//
//	func main() {
//		ctx, stop := closer.SignalContext(context.Background())
//		defer stop()
//
//		c := closer.New(cfg.ShutdownTimeout)
//		pool := ... // connect
//		c.Add("postgres", func(context.Context) error { pool.Close(); return nil })
//		srv := ... // build
//		c.Add("grpc server", srv.Stop)
//
//		err := srv.Serve(ctx) // returns after SIGINT or SIGTERM
//		// ...
//
//		// The signal context is already cancelled; Close gets a fresh one.
//		if err := c.Close(context.Background()); err != nil {
//			log.Error("shutdown", "err", err)
//		}
//	}
//
// # Steps and errors
//
// Steps run one at a time. A step that fails does not stop the steps after
// it. [Closer.Close] returns the errors of all steps joined with
// [errors.Join], each prefixed with the step's name:
//
//	grpc server: context deadline exceeded
//	postgres: connection reset
//
// The package does not log; the service logs the returned error.
//
// # Deadline
//
// All steps share one deadline: the timeout given to [New], or the deadline
// of the context passed to Close if that is earlier. A step gets a context
// that is cancelled at the deadline and should return then. Close does not
// wait for a step past the deadline: it reports the step with the context's
// error and leaves it running. Steps that have not started by the deadline
// are not run and are reported as "<name>: not run: context deadline
// exceeded". A context that is already cancelled when Close is called
// therefore runs no step.
//
// Close runs once. Later and concurrent calls wait for the first one and
// return its result. Registering a step after Close has started is a mistake
// in the service's wiring, and [Closer.Add] panics.
package closer
