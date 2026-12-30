# Architecture Decision Records

Each record is short: context, decision, consequences. New decisions get the next number; a superseded record is kept and marked as such.

| # | Decision |
|---|---|
| [0001](0001-monorepo-with-shared-and-platform-modules.md) | Monorepo with per-service modules plus `shared` and `platform` |
| [0002](0002-inventory-as-separate-service.md) | Inventory is a separate service |
| [0003](0003-orchestrated-order-saga.md) | Order saga is orchestrated by `orders` |
| [0004](0004-envoy-grpc-json-transcoding.md) | Envoy with gRPC-JSON transcoding as the API gateway |
| [0005](0005-database-per-service.md) | Database per service |
| [0006](0006-kafka-messaging-conventions.md) | Kafka messaging conventions |
| [0007](0007-stripe-hosted-checkout.md) | Stripe Hosted Checkout with webhooks as source of truth |
| [0008](0008-authentication-model.md) | Authentication and authorization model |
| [0009](0009-local-and-cluster-deployment.md) | Compose for infrastructure, Helm for Kind and staging |
| [0010](0010-taskfile.md) | Taskfile as the task runner |
| [0011](0011-envoy-in-local-compose.md) | Envoy runs in local compose (amends 0009) |
| [0012](0012-envoy-upstreams-by-service-name.md) | Envoy addresses upstreams by service name; one configuration for compose and the cluster (amends 0011) |
| [0013](0013-keycloak-persists-to-a-database.md) | Keycloak persists to a database; the realm export is the initial state (amends 0008) |
| [0014](0014-go-service-template.md) | Go service template: layers, use cases, CQRS at the application level, ports, wiring |
| [0015](0015-service-wiring.md) | Service wiring: shared resources in `New`, a function per component, components run concurrently (amends 0014) |
| [0016](0016-input-validation.md) | Input validation: the use case checks its input, inbound adapters check request format for their clients; errors logged by the interceptor (amends 0014) |
| [0017](0017-frontend-stack.md) | Frontend stack: JavaScript ready for TypeScript, shadcn/ui, openid-client, generated API client (amends 0008) |
| [0018](0018-javascript-type-check-in-ci.md) | The JavaScript type check runs in `task check` and CI (amends 0017) |
| [0019](0019-session-in-several-cookies.md) | The web session keeps the ID token and may span several cookies (amends 0017) |
| [0020](0020-page-numbers-for-browsable-lists.md) | Lists that people browse use page numbers and a total; a proto field is deleted only with its number and name reserved |
| [0021](0021-cluster-deployment.md) | Cluster deployment: images, charts, entry point, Secrets, migrations and realm in Kind; what staging still needs (amends 0009, 0013) |
| [0022](0022-contracts-module.md) | The module of the API contracts is named `contracts` and holds nothing else (amends 0001) |
| [0023](0023-guest-and-user-carts.md) | Guest and user carts: one resource with an optional token, a guest id in a header, a merge at every login (amends 0008) |
| [0024](0024-carts-in-redis.md) | Carts in Redis: the system of record, one value per cart saved with a version check, a Redis user per service |
