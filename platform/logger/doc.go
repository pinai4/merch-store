// Package logger builds the service's structured logger on log/slog
// (docs/architecture/README.md §10).
//
// The service embeds [Config] with the LOG_ prefix, so the variables are
// LOG_LEVEL and LOG_FORMAT in every service, and passes the parsed section
// to [New]:
//
//	type Config struct {
//		Log logger.Config `envPrefix:"LOG_"`
//	}
//
//	func main() {
//		cfg, err := config.Load[Config]()
//		if err != nil {
//			log.Fatal(err)
//		}
//		log := logger.New(cfg.Log, os.Stdout)
//		// ...
//	}
//
// The package keeps no global state and does not call [slog.SetDefault]; the
// service decides whether to.
//
// # Trace context
//
// A record logged with a context that holds a valid OpenTelemetry span, for
// example with [slog.Logger.InfoContext], gets the attributes trace_id and
// span_id in hex. A record without a span gets neither. The span is read
// with the go.opentelemetry.io/otel/trace API only; the tracer provider is
// set up elsewhere.
//
// The ids are added to the record, so on a logger made with
// [slog.Logger.WithGroup] they are written inside the group, like the other
// attributes of the call:
//
//	{"msg":"call","grpc":{"method":"...","trace_id":"...","span_id":"..."}}
//
// Attributes added with [slog.Logger.With] do not change this: without a
// group the ids stay at the top level.
package logger
