# OpenAPI specs

This directory holds the hand-written OpenAPI specs of the endpoints that are
plain HTTP and not described in proto (docs/architecture/README.md §5.1): the
Stripe webhook of `payments` and the SSE stream of `notifications`. They are
added in phases 4 and 6.

The spec of the REST/JSON API is generated from proto by `protoc-gen-openapiv2`
as OpenAPI 2.0 (Swagger) and lives in
[`../gen/openapi/merch.swagger.json`](../gen/openapi/merch.swagger.json). An
OpenAPI 3.0 spec is derived from it, with the same paths, operations and
schemas, in
[`../gen/openapi/merch.openapi.json`](../gen/openapi/merch.openapi.json); the
JS client of the web apps is generated from the v3 spec, because
`openapi-typescript` reads OpenAPI 3 only (ADR 0017). The conversion is done by
`openapi2to3` in the `tools` module (`tools/cmd/openapi2to3`, built on
kin-openapi's `openapi2conv`), which `task contracts:proto:gen` runs right after
`buf generate`.

Do not edit either spec by hand: change the proto files and run
`task contracts:proto:gen`, then `task web:api:gen`, which regenerates the types
of the JS client in `web/packages/api-client` from the v3 spec. Both specs and
the client types are committed, and the generated-code checks in CI fail when
any of them differs from the proto sources.

What proto does not carry (the API title and version, security definitions,
header parameters, error responses, examples) is set in
[`../openapiv2.config.yaml`](../openapiv2.config.yaml), the configuration of
`protoc-gen-openapiv2`. The proto files import no OpenAPI options.

## JSON mapping

The REST/JSON API is served by Envoy gRPC-JSON transcoding (ADR 0004), which
follows the [proto3 JSON mapping](https://protobuf.dev/programming-guides/json/).
The generated spec describes the same mapping:

- Field names are lowerCamelCase: `price_cents` in proto is `priceCents` in
  JSON.
- `int64` and `uint64` fields are JSON strings, for example
  `"priceCents": "1999"`, because a JavaScript `number` cannot hold every
  64-bit integer. The spec marks them as `type: string, format: int64`. The JS
  client must convert them: with `int64ToNumber` of `@merch-store/api-client`
  for values known to be safe integers such as prices in cents, or with
  `BigInt()` otherwise.
- Fields with default values (`0`, `""`, empty lists) may be omitted from a
  response; a client treats a missing field as its default.
