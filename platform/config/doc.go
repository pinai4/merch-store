// Package config loads a service's configuration from environment variables
// and reports every problem at once (docs/architecture/README.md §9).
//
// The service owns one root struct. A platform package that needs
// configuration exports a plain Config section with env and envDefault tags
// and no prefix; the service embeds it with envPrefix, so variable names are
// the same in every service:
//
//	type Config struct {
//		DatabaseURL string             `env:"DATABASE_URL,required"`
//		Log         logger.Config      `envPrefix:"LOG_"`
//		GRPC        grpcx.ServerConfig `envPrefix:"GRPC_"`
//	}
//
//	func main() {
//		cfg, err := config.Load[Config]()
//		if err != nil {
//			log.Fatal(err)
//		}
//		// ...
//	}
//
// A section, or the root struct, may have a method Validate() error, which
// [Load] calls after parsing. Its messages name the variables without the
// section prefix; Load adds the prefix:
//
//	func (c Config) Validate() error {
//		if c.ShutdownTimeout <= 0 {
//			return errors.New("SHUTDOWN_TIMEOUT: must be positive")
//		}
//		return nil
//	}
//
// With GRPC_SHUTDOWN_TIMEOUT=0 and DATABASE_URL unset, Load returns one error
// with one problem per line:
//
//	DATABASE_URL: required variable is not set
//	GRPC_SHUTDOWN_TIMEOUT: must be positive
//
// Validate is not called for a section when a variable in it or in its
// nested sections is missing, empty or malformed, because the fields hold
// zero values and Validate would only repeat the problem. A problem anywhere
// therefore also skips Validate of the root struct.
//
// Services do not read .env files; the Taskfile loads them for local runs.
package config
