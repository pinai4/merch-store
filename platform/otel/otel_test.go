package otel_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/baggage"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"

	potel "github.com/pinai4/merch-store/platform/otel"
)

// setEnv clears the OTEL_* variables that Setup or the exporters read, so
// the environment of the machine running the tests does not leak in, then
// sets vars. It also restores the global provider and propagator after the
// test.
func setEnv(t *testing.T, vars map[string]string) {
	t.Helper()
	for _, k := range []string{
		"OTEL_TRACES_EXPORTER",
		"OTEL_EXPORTER_OTLP_PROTOCOL",
		"OTEL_EXPORTER_OTLP_TRACES_PROTOCOL",
		"OTEL_EXPORTER_OTLP_ENDPOINT",
		"OTEL_EXPORTER_OTLP_TRACES_ENDPOINT",
		"OTEL_TRACES_SAMPLER",
		"OTEL_TRACES_SAMPLER_ARG",
	} {
		t.Setenv(k, "")
	}
	for k, v := range vars {
		t.Setenv(k, v)
	}

	tp, prop := otel.GetTracerProvider(), otel.GetTextMapPropagator()
	t.Cleanup(func() {
		otel.SetTracerProvider(tp)
		otel.SetTextMapPropagator(prop)
	})
}

// collector is an OTLP/HTTP endpoint that counts the requests it gets.
type collector struct {
	url      string
	requests atomic.Int32
	paths    chan string
}

func newCollector(t *testing.T) *collector {
	t.Helper()
	c := &collector{paths: make(chan string, 16)}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.requests.Add(1)
		select {
		case c.paths <- r.URL.Path:
		default:
		}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)
	c.url = srv.URL
	return c
}

// endSpan starts and ends one span with the global tracer provider and
// returns its context.
func endSpan(t *testing.T, name string) trace.SpanContext {
	t.Helper()
	_, span := otel.Tracer("test").Start(t.Context(), name)
	span.End()
	return span.SpanContext()
}

func TestSetupNone(t *testing.T) {
	c := newCollector(t)
	setEnv(t, map[string]string{
		"OTEL_TRACES_EXPORTER":        "none",
		"OTEL_EXPORTER_OTLP_ENDPOINT": c.url,
	})

	shutdown, err := potel.Setup(t.Context())
	require.NoError(t, err)

	sc := endSpan(t, "work")
	require.NoError(t, shutdown(t.Context()))

	assert.True(t, sc.IsValid(), "spans get valid ids without an exporter")
	assert.Zero(t, c.requests.Load(), "no request reaches the OTLP endpoint")
}

func TestSetupOTLP(t *testing.T) {
	c := newCollector(t)
	setEnv(t, map[string]string{
		"OTEL_TRACES_EXPORTER":        "otlp",
		"OTEL_EXPORTER_OTLP_ENDPOINT": c.url,
	})

	shutdown, err := potel.Setup(t.Context())
	require.NoError(t, err)

	endSpan(t, "work")
	require.NoError(t, shutdown(t.Context()))

	require.Positive(t, c.requests.Load(), "shutdown flushes the span to the OTLP endpoint")
	assert.Equal(t, "/v1/traces", <-c.paths)
}

func TestSetupConsole(t *testing.T) {
	setEnv(t, map[string]string{"OTEL_TRACES_EXPORTER": "console"})

	r, w, err := os.Pipe()
	require.NoError(t, err)
	stdout := os.Stdout
	os.Stdout = w
	t.Cleanup(func() { os.Stdout = stdout })

	shutdown, err := potel.Setup(t.Context())
	require.NoError(t, err)

	sc := endSpan(t, "console-span")
	require.NoError(t, shutdown(t.Context()))
	os.Stdout = stdout
	require.NoError(t, w.Close())

	out, err := io.ReadAll(r)
	require.NoError(t, err)
	assert.Contains(t, string(out), `"Name":"console-span"`)
	assert.Contains(t, string(out), sc.TraceID().String())
}

func TestSetupInvalid(t *testing.T) {
	tests := []struct {
		name string
		vars map[string]string
		want string
	}{
		{
			name: "unknown exporter",
			vars: map[string]string{"OTEL_TRACES_EXPORTER": "jaeger"},
			want: `OTEL_TRACES_EXPORTER: must be one of none, console, otlp, got "jaeger"`,
		},
		{
			name: "unsupported protocol",
			vars: map[string]string{"OTEL_EXPORTER_OTLP_PROTOCOL": "http/json"},
			want: `OTEL_EXPORTER_OTLP_PROTOCOL: must be http/protobuf or grpc, got "http/json"`,
		},
		{
			name: "traces protocol overrides the general one",
			vars: map[string]string{
				"OTEL_EXPORTER_OTLP_PROTOCOL":        "grpc",
				"OTEL_EXPORTER_OTLP_TRACES_PROTOCOL": "http/json",
			},
			want: `OTEL_EXPORTER_OTLP_TRACES_PROTOCOL: must be http/protobuf or grpc, got "http/json"`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setEnv(t, tt.vars)
			before := otel.GetTracerProvider()

			shutdown, err := potel.Setup(t.Context())

			require.EqualError(t, err, "otel: "+tt.want)
			assert.Nil(t, shutdown)
			assert.Same(t, before, otel.GetTracerProvider(), "nothing is registered on error")
		})
	}
}

func TestSetupPropagator(t *testing.T) {
	setEnv(t, map[string]string{"OTEL_TRACES_EXPORTER": "none"})

	shutdown, err := potel.Setup(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, shutdown(t.Context())) })

	carrier := propagation.HeaderCarrier{}
	carrier.Set("traceparent", "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01")
	carrier.Set("baggage", "user=alice")

	ctx := otel.GetTextMapPropagator().Extract(t.Context(), carrier)

	sc := trace.SpanContextFromContext(ctx)
	assert.Equal(t, "4bf92f3577b34da6a3ce929d0e0e4736", sc.TraceID().String())
	assert.Equal(t, "00f067aa0ba902b7", sc.SpanID().String())
	assert.True(t, sc.IsSampled())
	assert.True(t, sc.IsRemote())
	assert.Equal(t, "alice", baggage.FromContext(ctx).Member("user").Value())
}
