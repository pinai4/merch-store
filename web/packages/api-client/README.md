# @merch-store/api-client

Client of the external REST/JSON API for the Next.js server of the web apps (ADR 0017). Requests are sent with [`openapi-fetch`](https://openapi-ts.dev/openapi-fetch/); their paths, parameters and responses are typed by `schema.d.ts`, which [`openapi-typescript`](https://openapi-ts.dev/) generates from the OpenAPI 3 spec in [`contracts/gen/openapi/merch.openapi.json`](../../../contracts/gen/openapi/merch.openapi.json).

## Contents

| Path              | What                                                                                                       |
| ----------------- | ---------------------------------------------------------------------------------------------------------- |
| `src/client.js`   | `createApiClient`: the client factory. Server-only.                                                        |
| `src/int64.js`    | `int64ToNumber`: converts an `int64` value, sent as a JSON string, to a number.                            |
| `src/schema.d.ts` | Types of the API, generated; never edited by hand. Exported as `@merch-store/api-client/schema` for JSDoc. |
| `src/index.js`    | Entry point `@merch-store/api-client`, exports the two functions.                                          |

## Use the client

The client runs only on the Next.js server: the module imports `server-only`, so a client component that imports it fails the build, and the access token never reaches the browser.

```js
import { createApiClient, int64ToNumber } from "@merch-store/api-client";

import { getEnv } from "@/config/env";

const api = createApiClient({
  baseUrl: getEnv().API_URL,
  // Optional. Called before every request; return undefined for a guest.
  getAccessToken: async () => session?.accessToken,
});

const { data, error } = await api.GET("/v1/products/{id}", {
  params: { path: { id } },
});
const priceCents = int64ToNumber(data?.product?.variants?.[0]?.priceCents);
```

When `getAccessToken` returns a token, the request carries `Authorization: Bearer <token>`; without the function, or when it returns `undefined`, the request has no `Authorization` header.

Header parameters are passed in the same way as path parameters. The cart of a guest is identified by `Guest-Id`:

```js
await api.POST("/v1/cart/items", {
  params: { header: { "Guest-Id": guestId } },
  body: { sku, quantity: 1 },
});
```

The first argument of `GET` is one of the keys of `paths` in `schema.d.ts`, the path as written in the spec with its `{placeholders}`. The path, the parameters and the response fields are checked against `schema.d.ts` by the type check (ADR 0018): in the editor through `checkJs`, and by `task web:typecheck`, which `task check` and CI run. A path that is not in the spec, a wrong parameter or an `int64` field used as a number fails the check.

The types are not checked at runtime: `data` is the parsed JSON as the API sent it, so a response that does not match the spec is not detected.

A type of the schema is referenced in JSDoc:

```js
/** @typedef {import("@merch-store/api-client/schema").components["schemas"]["Product"]} Product */
```

The API follows the proto3 JSON mapping ([`contracts/openapi/README.md`](../../../contracts/openapi/README.md#json-mapping)): `int64` fields are strings, and fields with default values may be missing. Convert prices and other values known to be safe integers with `int64ToNumber`; it returns `0` for a missing field and throws a `RangeError` for a value that is not a safe integer.

## Regenerate the types

After a change of the proto files:

```sh
task contracts:proto:gen   # proto → OpenAPI v2 and v3 specs
task web:api:gen        # OpenAPI v3 spec → src/schema.d.ts
```

Commit `schema.d.ts` with the specs. The CI `web` job regenerates it and fails when the committed file differs.
