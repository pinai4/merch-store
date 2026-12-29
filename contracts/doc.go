// Package contracts is the root of the API contracts module: proto and OpenAPI
// sources and the Go code generated from them (under gen/go).
//
// The module holds only contracts between services and with external clients
// (ADR 0022). Services import contracts to talk to each other; contracts never
// imports a service.
package contracts
