// Package grpcx builds the gRPC server of a service, so every service gets
// the same interceptor order, health service and shutdown behaviour.
//
// The service embeds [ServerConfig] with the GRPC_ prefix, so the variables
// are GRPC_HOST, GRPC_PORT, GRPC_REFLECTION and GRPC_SHUTDOWN_TIMEOUT in
// every service. It registers its handlers on [Server.GRPC], runs [Server.Serve]
// and registers [Server.Stop] in its closer:
//
//	type Config struct {
//		Log  logger.Config      `envPrefix:"LOG_"`
//		GRPC grpcx.ServerConfig `envPrefix:"GRPC_"`
//	}
//
//	func main() {
//		// ... config, logger, closer, otel
//		srv := grpcx.NewServer(cfg.GRPC, log, grpcx.WithUnaryInterceptors(authInterceptor))
//		catalogv1.RegisterCatalogServiceServer(srv.GRPC(), handler)
//		c.Add("grpc server", srv.Stop)
//
//		if err := srv.Serve(ctx); err != nil { // returns after SIGINT or SIGTERM
//			log.Error("grpc server", "err", err)
//		}
//		// c.Close stops the server gracefully.
//	}
//
// # Interceptor chain
//
// Every call goes through the same base chain, which a service cannot
// remove or reorder:
//
//  1. the otelgrpc stats handler, which starts the server span from the
//     incoming W3C trace context;
//  2. logging: one line per finished call, with the method, the status
//     code, the duration and, through platform/logger, the trace and span
//     ids. Calls to the health service are not logged. The level follows the
//     code: Info for OK and client errors, Warn for codes such as
//     DeadlineExceeded or PermissionDenied, Error for Internal, Unknown and
//     similar;
//  3. recovery: a panic in a handler or in a later interceptor becomes an
//     Internal error without details for the client; the panic and its
//     stack are logged. The server keeps serving.
//
// Interceptors given with [WithUnaryInterceptors] run after the base chain,
// so they see the span, are logged and are covered by recovery.
//
// Only unary calls have interceptors. Streaming calls, such as the health
// Watch and reflection, get the stats handler only.
//
// # Health and reflection
//
// The grpc.health.v1 health service is always registered. The overall
// status (service name "") is SERVING once [Server.Serve] has started and
// NOT_SERVING from the moment [Server.Stop] is called. Stop does not pause
// after the switch: it stops accepting new connections and calls right
// away, so a client that has not seen NOT_SERVING yet gets Unavailable. The
// health status tells clients and orchestrators that the server is going
// away; it does not hold the server open for them.
//
// The server reflection service is registered only when
// [ServerConfig.Reflection] is true.
//
// # Shutdown
//
// [Server.Serve] returns when its context is done but leaves the server
// running, so the closer can stop the components in order. [Server.Stop]
// waits for the running calls until the earlier of its context's deadline
// and [ServerConfig.ShutdownTimeout]; then it closes all connections and
// returns the context's error. Handlers still running at that point get a
// cancelled context and are not waited for.
//
// An open health Watch stream, as used by gRPC client-side health checking
// or by grpcurl watching health, counts as a running call: it receives
// NOT_SERVING but stays open. While such a stream is connected, Stop waits
// for the whole deadline and returns the context's error even when no other
// call is running.
package grpcx
