package logger_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/trace"

	"github.com/pinai4/merch-store/platform/config"
	"github.com/pinai4/merch-store/platform/logger"
)

var (
	traceID = trace.TraceID{0x4b, 0xf9, 0x2f, 0x35, 0x77, 0xb3, 0x4d, 0xa6, 0xa3, 0xce, 0x92, 0x9d, 0x0e, 0x0e, 0x47, 0x36}
	spanID  = trace.SpanID{0x00, 0xf0, 0x67, 0xaa, 0x0b, 0xa9, 0x02, 0xb7}
)

func spanContext(t *testing.T) context.Context {
	t.Helper()
	sc := trace.NewSpanContext(trace.SpanContextConfig{
		TraceID:    traceID,
		SpanID:     spanID,
		TraceFlags: trace.FlagsSampled,
	})
	return trace.ContextWithSpanContext(t.Context(), sc)
}

func jsonConfig() logger.Config {
	return logger.Config{Level: "info", Format: "json"}
}

// lines decodes every JSON line written to buf.
func lines(t *testing.T, buf *bytes.Buffer) []map[string]any {
	t.Helper()
	var out []map[string]any
	for line := range strings.Lines(buf.String()) {
		var m map[string]any
		require.NoError(t, json.Unmarshal([]byte(line), &m), "line: %s", line)
		out = append(out, m)
	}
	return out
}

func onlyLine(t *testing.T, buf *bytes.Buffer) map[string]any {
	t.Helper()
	ls := lines(t, buf)
	require.Len(t, ls, 1)
	return ls[0]
}

func TestTraceContext(t *testing.T) {
	t.Run("a valid span adds trace_id and span_id", func(t *testing.T) {
		var buf bytes.Buffer
		logger.New(jsonConfig(), &buf).InfoContext(spanContext(t), "hello")

		line := onlyLine(t, &buf)
		assert.Equal(t, traceID.String(), line["trace_id"])
		assert.Equal(t, spanID.String(), line["span_id"])
	})

	t.Run("ids stay at the top level after With", func(t *testing.T) {
		var buf bytes.Buffer
		logger.New(jsonConfig(), &buf).With("service", "catalog").InfoContext(spanContext(t), "hello")

		line := onlyLine(t, &buf)
		assert.Equal(t, "catalog", line["service"])
		assert.Equal(t, traceID.String(), line["trace_id"])
		assert.Equal(t, spanID.String(), line["span_id"])
	})

	t.Run("ids go inside a group opened with WithGroup", func(t *testing.T) {
		var buf bytes.Buffer
		logger.New(jsonConfig(), &buf).WithGroup("grpc").InfoContext(spanContext(t), "call", "method", "List")

		line := onlyLine(t, &buf)
		assert.NotContains(t, line, "trace_id")
		group, ok := line["grpc"].(map[string]any)
		require.True(t, ok, "grpc group: %v", line["grpc"])
		assert.Equal(t, traceID.String(), group["trace_id"])
		assert.Equal(t, spanID.String(), group["span_id"])
	})

	t.Run("no span adds neither field", func(t *testing.T) {
		var buf bytes.Buffer
		logger.New(jsonConfig(), &buf).InfoContext(t.Context(), "hello")

		line := onlyLine(t, &buf)
		assert.NotContains(t, line, "trace_id")
		assert.NotContains(t, line, "span_id")
	})

	t.Run("an invalid span context adds neither field", func(t *testing.T) {
		var buf bytes.Buffer
		ctx := trace.ContextWithSpanContext(t.Context(), trace.SpanContext{})
		logger.New(jsonConfig(), &buf).InfoContext(ctx, "hello")

		line := onlyLine(t, &buf)
		assert.NotContains(t, line, "trace_id")
		assert.NotContains(t, line, "span_id")
	})
}

func TestLevel(t *testing.T) {
	var buf bytes.Buffer
	log := logger.New(logger.Config{Level: "WARN", Format: "json"}, &buf)
	log.Info("dropped")
	log.Warn("kept")
	log.Error("kept too")

	ls := lines(t, &buf)
	require.Len(t, ls, 2)
	assert.Equal(t, "kept", ls[0]["msg"])
	assert.Equal(t, "kept too", ls[1]["msg"])
}

func TestTextFormat(t *testing.T) {
	var buf bytes.Buffer
	logger.New(logger.Config{Level: "debug", Format: "text"}, &buf).DebugContext(spanContext(t), "hello", "k", "v")

	out := buf.String()
	assert.Contains(t, out, "level=DEBUG")
	assert.Contains(t, out, "msg=hello")
	assert.Contains(t, out, "k=v")
	assert.Contains(t, out, "trace_id="+traceID.String())
	assert.Contains(t, out, "span_id="+spanID.String())
}

func TestValidate(t *testing.T) {
	require.NoError(t, logger.Config{Level: "Debug", Format: "text"}.Validate())

	err := logger.Config{Level: "verbose", Format: "xml"}.Validate()
	require.Error(t, err)
	assert.Equal(t,
		`LEVEL: must be one of debug, info, warn, error, got "verbose"`+"\n"+
			`FORMAT: must be json or text, got "xml"`,
		err.Error())
}

func TestNewPanicsOnInvalidConfig(t *testing.T) {
	assert.PanicsWithValue(t,
		`logger: invalid Config: LEVEL: must be one of debug, info, warn, error, got "verbose"`,
		func() { logger.New(logger.Config{Level: "verbose", Format: "json"}, &bytes.Buffer{}) })
}

type serviceConfig struct {
	Log logger.Config `envPrefix:"LOG_"`
}

func unsetLogEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{"LOG_LEVEL", "LOG_FORMAT"} {
		t.Setenv(key, "")
		require.NoError(t, os.Unsetenv(key))
	}
}

func TestConfigFromEnvironment(t *testing.T) {
	t.Run("defaults", func(t *testing.T) {
		unsetLogEnv(t)

		cfg, err := config.Load[serviceConfig]()
		require.NoError(t, err)
		assert.Equal(t, logger.Config{Level: "info", Format: "json"}, cfg.Log)
	})

	t.Run("an unknown level fails with the prefixed variable name", func(t *testing.T) {
		unsetLogEnv(t)
		t.Setenv("LOG_LEVEL", "verbose")

		_, err := config.Load[serviceConfig]()
		require.Error(t, err)
		assert.Equal(t, `LOG_LEVEL: must be one of debug, info, warn, error, got "verbose"`, err.Error())
	})
}
