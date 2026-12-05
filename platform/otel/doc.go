// Package otel sets up OpenTelemetry tracing for a service
// (docs/architecture/README.md §10).
//
// The package has no Config section: [Setup] reads the standard OTEL_*
// environment variables, so they are named the same in every service and in
// every OpenTelemetry tool. The service registers the returned shutdown
// function in its closer, so the buffered spans are flushed on exit:
//
//	import (
//		"github.com/pinai4/merch-store/platform/closer"
//		potel "github.com/pinai4/merch-store/platform/otel"
//	)
//
//	func main() {
//		// ...
//		shutdown, err := potel.Setup(ctx)
//		if err != nil {
//			log.Error("otel setup", "err", err)
//			os.Exit(1)
//		}
//		c.Add("otel", shutdown)
//		// ...
//	}
//
// The package shares its name with go.opentelemetry.io/otel; a file that
// imports both gives one of them another name, as above.
//
// # Environment
//
// OTEL_TRACES_EXPORTER selects where spans go:
//
//   - otlp (the default, as in the OpenTelemetry specification) sends them to
//     an OTLP collector. OTEL_EXPORTER_OTLP_TRACES_PROTOCOL or
//     OTEL_EXPORTER_OTLP_PROTOCOL selects http/protobuf (the default) or
//     grpc; the exporter reads the endpoint, headers, timeout and the other
//     OTEL_EXPORTER_OTLP_* variables itself.
//   - console writes them to stdout as JSON, for local debugging.
//   - none exports nothing: no exporter is created and no connection is
//     made. Spans still get valid trace and span ids, so log lines carry
//     them and the trace context is propagated.
//
// Any other value, or an unsupported OTLP protocol such as http/json, makes
// Setup return an error. An empty variable counts as unset.
//
// The OpenTelemetry SDK reads the other variables: OTEL_SERVICE_NAME and
// OTEL_RESOURCE_ATTRIBUTES for the resource, OTEL_TRACES_SAMPLER and
// OTEL_TRACES_SAMPLER_ARG for sampling, OTEL_BSP_* for batching.
// OTEL_PROPAGATORS is not supported: the propagator is always W3C trace
// context and baggage.
//
// # Global state
//
// Setup registers the tracer provider and the propagator with
// [go.opentelemetry.io/otel.SetTracerProvider] and
// [go.opentelemetry.io/otel.SetTextMapPropagator]. This is the one exception
// to the rule that platform keeps no package-level state: the OpenTelemetry
// instrumentation libraries, such as otelgrpc, read the global provider and
// propagator. Call Setup once, at startup.
//
// Errors that happen while spans are exported in the background, such as an
// unreachable collector, go to the OpenTelemetry global error handler, which
// writes them to stderr with the standard log package.
//
// # Shutdown
//
// The shutdown function exports the spans still buffered and stops the
// provider; spans ended after it are dropped. It returns when the export is
// done or ctx is done, whichever comes first.
package otel
