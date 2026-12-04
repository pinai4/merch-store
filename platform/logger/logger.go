package logger

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"

	"go.opentelemetry.io/otel/trace"
)

// Config is the logging section of a service's configuration. The service
// embeds it with envPrefix:"LOG_".
type Config struct {
	// Level is the minimum level written: debug, info, warn or error, in
	// any case.
	Level string `env:"LEVEL" envDefault:"info"`
	// Format is json for machine-readable output or text for reading
	// locally.
	Format string `env:"FORMAT" envDefault:"json"`
}

// level returns the slog level named by s, in any case.
func level(s string) (slog.Level, bool) {
	switch strings.ToLower(s) {
	case "debug":
		return slog.LevelDebug, true
	case "info":
		return slog.LevelInfo, true
	case "warn":
		return slog.LevelWarn, true
	case "error":
		return slog.LevelError, true
	}
	return 0, false
}

const (
	formatJSON = "json"
	formatText = "text"
)

// Validate reports an unknown level or format. config.Load calls it after
// parsing and adds the section prefix to the messages.
func (c Config) Validate() error {
	var errs []error
	if _, ok := level(c.Level); !ok {
		errs = append(errs, fmt.Errorf("LEVEL: must be one of debug, info, warn, error, got %q", c.Level))
	}
	if c.Format != formatJSON && c.Format != formatText {
		errs = append(errs, fmt.Errorf("FORMAT: must be json or text, got %q", c.Format))
	}
	return errors.Join(errs...)
}

// New returns a logger that writes records at cfg.Level and above to w in
// cfg.Format and adds the trace context of each record (see the package
// documentation).
//
// cfg must be valid; config.Load checks it at startup. New panics when
// cfg.Validate fails, because that is a mistake in the service's wiring.
func New(cfg Config, w io.Writer) *slog.Logger {
	if err := cfg.Validate(); err != nil {
		panic("logger: invalid Config: " + err.Error())
	}

	lvl, _ := level(cfg.Level)
	opts := &slog.HandlerOptions{Level: lvl}
	var h slog.Handler
	if cfg.Format == formatText {
		h = slog.NewTextHandler(w, opts)
	} else {
		h = slog.NewJSONHandler(w, opts)
	}
	return slog.New(traceHandler{h})
}

// traceHandler adds trace_id and span_id of the span in the record's
// context.
type traceHandler struct {
	slog.Handler
}

func (h traceHandler) Handle(ctx context.Context, r slog.Record) error {
	if sc := trace.SpanContextFromContext(ctx); sc.IsValid() {
		r.AddAttrs(
			slog.String("trace_id", sc.TraceID().String()),
			slog.String("span_id", sc.SpanID().String()),
		)
	}
	return h.Handler.Handle(ctx, r)
}

func (h traceHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return traceHandler{h.Handler.WithAttrs(attrs)}
}

func (h traceHandler) WithGroup(name string) slog.Handler {
	return traceHandler{h.Handler.WithGroup(name)}
}
