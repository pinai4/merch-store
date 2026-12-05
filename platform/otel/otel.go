package otel

import (
	"context"
	"fmt"
	"os"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// Values of OTEL_TRACES_EXPORTER and OTEL_EXPORTER_OTLP_PROTOCOL.
const (
	exporterNone    = "none"
	exporterConsole = "console"
	exporterOTLP    = "otlp"

	protocolHTTP = "http/protobuf"
	protocolGRPC = "grpc"
)

// Setup creates the tracer provider configured by the OTEL_* environment
// variables, registers it and the W3C trace context and baggage propagator
// globally, and returns the function that flushes the buffered spans and
// stops the provider (see the package documentation).
//
// Setup returns an error when a variable has an unsupported value or the
// exporter cannot be created; it registers nothing in that case.
func Setup(ctx context.Context) (shutdown func(context.Context) error, err error) {
	var opts []sdktrace.TracerProviderOption
	exp, err := newExporter(ctx)
	if err != nil {
		return nil, fmt.Errorf("otel: %w", err)
	}
	if exp != nil {
		opts = append(opts, sdktrace.WithBatcher(exp))
	}

	tp := sdktrace.NewTracerProvider(opts...)
	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))
	return tp.Shutdown, nil
}

// newExporter returns the exporter selected by OTEL_TRACES_EXPORTER, or nil
// for none.
func newExporter(ctx context.Context) (sdktrace.SpanExporter, error) {
	name := envOr("OTEL_TRACES_EXPORTER", exporterOTLP)
	switch name {
	case exporterNone:
		return nil, nil
	case exporterConsole:
		// The writer is passed explicitly: stdouttrace's default is the
		// os.Stdout of package initialisation.
		return stdouttrace.New(stdouttrace.WithWriter(os.Stdout))
	case exporterOTLP:
		return newOTLPExporter(ctx)
	}
	return nil, fmt.Errorf("OTEL_TRACES_EXPORTER: must be one of none, console, otlp, got %q", name)
}

// newOTLPExporter returns the OTLP exporter for the protocol selected by
// OTEL_EXPORTER_OTLP_TRACES_PROTOCOL or OTEL_EXPORTER_OTLP_PROTOCOL. The
// exporter reads the other OTEL_EXPORTER_OTLP_* variables itself.
func newOTLPExporter(ctx context.Context) (sdktrace.SpanExporter, error) {
	key := "OTEL_EXPORTER_OTLP_TRACES_PROTOCOL"
	proto := os.Getenv(key)
	if proto == "" {
		key = "OTEL_EXPORTER_OTLP_PROTOCOL"
		proto = envOr(key, protocolHTTP)
	}
	switch proto {
	case protocolHTTP:
		return otlptracehttp.New(ctx)
	case protocolGRPC:
		return otlptracegrpc.New(ctx)
	}
	return nil, fmt.Errorf("%s: must be http/protobuf or grpc, got %q", key, proto)
}

// envOr returns the value of the environment variable key, or def when the
// variable is unset or empty. The OpenTelemetry specification treats an
// empty value as unset.
func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
