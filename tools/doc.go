// Package tools pins the Go development tools used by the repository, such as
// buf and the protoc plugins. Tools are declared with tool directives in this
// module's go.mod and run with "go tool <name>", so local runs and CI use the
// same versions.
//
// buf is held at v1.74.0: v1.75.0 requires an untagged commit of
// google.golang.org/protobuf, the module that also provides protoc-gen-go, so
// upgrading buf would move protoc-gen-go off a released version. Upgrade both
// once a protobuf release satisfies buf.
//
// The module also holds the repository's own generators under cmd/, run the
// same way: openapi2to3 derives the OpenAPI 3 spec of contracts from the
// OpenAPI 2 spec (contracts/openapi/README.md).
//
// This module exports no code and is not imported by any other module.
package tools
