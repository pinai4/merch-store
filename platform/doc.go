// Package platform is the root of the cross-service infrastructure libraries:
// logging, configuration, graceful shutdown, auth middleware, gRPC helpers,
// Kafka and outbox wrappers, migrations, OpenTelemetry and testcontainers
// helpers. Each library lives in its own subpackage.
//
// platform contains no business logic and must not import the contracts module.
// Services may import platform; platform never imports a service.
//
// Every package of platform is documented in its own doc.go: what it does,
// the configuration it reads and how a service wires it in, with an example
// where the wiring is not obvious. The other files of the package hold only
// the doc comments of their identifiers.
package platform
