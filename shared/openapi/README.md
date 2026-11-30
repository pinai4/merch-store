# OpenAPI specs

This directory holds the hand-written OpenAPI specs of the endpoints that are
plain HTTP and not described in proto (docs/architecture/README.md §5.1): the
Stripe webhook of `payments` and the SSE stream of `notifications`. They are
added in phases 4 and 6.

The spec of the REST/JSON API is generated from proto and lives in
[`../gen/openapi/merch.swagger.json`](../gen/openapi/merch.swagger.json). Do not
edit it by hand: change the proto files and run `task shared:proto:gen`. The
spec is committed, and the JS client of the web apps is generated from it.

What proto does not carry (the API title and version, security definitions,
error responses, examples) is set in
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
  client must convert them, for example with `Number()` for values known to be
  safe integers such as prices in cents, or with `BigInt()` otherwise.
- Fields with default values (`0`, `""`, empty lists) may be omitted from a
  response; a client treats a missing field as its default.
