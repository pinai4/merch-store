// Package grpcx builds the gRPC server of a service and its client
// connections to other services. Every server gets the same interceptor
// order, health service and shutdown behaviour; every client the same load
// balancing, tracing and default timeout.
//
// # Server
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
//
// # Client
//
// [NewClient] builds the connection to one upstream service. The calling
// service embeds [ClientConfig] with a prefix named after the upstream, so
// the variables are, for example, CATALOG_ADDR and CATALOG_TIMEOUT. It passes
// [Client.Conn] to the generated client and registers [Client.Close] in its
// closer:
//
//	type Config struct {
//		GRPC    grpcx.ServerConfig `envPrefix:"GRPC_"`
//		Catalog grpcx.ClientConfig `envPrefix:"CATALOG_"`
//	}
//
//	conn, err := grpcx.NewClient(cfg.Catalog)
//	// ...
//	c.Add("catalog client", conn.Close)
//	catalog := catalogv1.NewCatalogServiceClient(conn.Conn())
//
// The connection is lazy: NewClient does no I/O and the first call connects,
// so a service starts while its upstream is down.
//
// The address is resolved with DNS and calls are spread over all addresses
// with round_robin, so a headless Kubernetes Service is balanced per call
// (ADR 0021). The name is resolved again only when a connection breaks, so a
// new replica gets no calls while the existing connections are healthy. A
// gRPC service config published in DNS is ignored.
//
// The otelgrpc stats handler starts a client span for every call and sends
// its W3C trace context, so the trace continues in the called service.
//
// A unary call ends at the earlier of the caller's deadline and
// [ClientConfig.Timeout]. Streaming calls get no default timeout.
//
// A call to an upstream that refuses connections or whose name does not
// resolve fails with Unavailable without waiting for the timeout. When the
// upstream does not answer at all, for example because packets are dropped,
// the call fails with DeadlineExceeded at the timeout. A caller that reports
// an unreachable upstream handles both codes. Calls are not retried by
// configuration.
//
// While the upstream refuses connections, the client tries to connect again
// after a pause that grows from one second to about five. Calls during the
// pause fail with Unavailable, so they can fail for a few seconds after the
// upstream is back.
//
// This limit does not cover DNS. A name that does not resolve is looked up
// again after a pause that grows to about two minutes, and a name that
// resolved is looked up at most every 30 seconds.
//
// Connections are not encrypted: there is no TLS between services.
package grpcx
