# Merch Store — High-Level Architecture

Status: draft v1. Individual decisions are recorded in [`adr/`](adr/).

## 1. Purpose and goals

Merch Store is an online shop for merchandise (t-shirts, mugs, pens). Customers browse a catalog, fill a cart, pay through Stripe, and follow their orders. An administrator manages products, stock, orders and payments in a separate admin panel.

The project is a pet project with two explicit goals:

- **Industry-like structure and process.** The codebase, contracts, deployment and workflow should look like a product built by a professional team.
- **Parallel work without interference.** Component and package boundaries must let several developers work on different services at the same time.

### In scope

- Catalog with product variants (SKU), images, search and filters.
- Guest and user carts, checkout, payment through Stripe (test mode).
- Order tracking with live status updates, e-mail notifications.
- Admin panel: products, stock, orders, payments, order cancellation with refund.

### Out of scope (possible extensions)

- `customers` service (profile, address book).
- Dedicated search engine (Elasticsearch/OpenSearch).
- Multi-currency, taxes, i18n, partial refunds, returns after delivery.
- Rate limiting at the gateway, service mesh / mTLS, GitOps (Argo CD), Vault.
- Real shipping carrier integration.

## 2. Technology stack

| Concern | Choice |
|---|---|
| Backend | Go microservices |
| Service-to-service transport | gRPC |
| Message bus | Kafka (KRaft mode) |
| Database | PostgreSQL (one database per service) |
| Carts, cache, pub/sub | Redis |
| Object storage | MinIO (S3-compatible) |
| Identity and access | Keycloak (OIDC) |
| API gateway | Envoy (gRPC-JSON transcoding, JWT validation) |
| Frontend | Next.js (JavaScript, ready for TypeScript), Tailwind CSS with shadcn/ui, openid-client |
| Payments | Stripe Hosted Checkout + webhooks |
| E-mail | SMTP (Mailpit in dev) |
| Contracts | Protobuf managed with `buf`; OpenAPI generated from proto |
| Observability | OpenTelemetry, Prometheus, Grafana, structured logs |
| Deployment | docker-compose (infrastructure and Envoy), Kubernetes (Kind, staging) with Helm |
| CI/CD | GitHub Actions; images in GHCR once a staging cluster exists (ADR 0021) |
| Task runner | Taskfile |

## 3. System context

```mermaid
flowchart LR
    customer([Customer])
    admin([Administrator])

    subgraph system[Merch Store]
        marketplace[Marketplace web app]
        adminpanel[Admin web app]
        backend[Backend services]
    end

    keycloak[Keycloak]
    stripe[Stripe]
    smtp[SMTP server]

    customer --> marketplace
    admin --> adminpanel
    marketplace --> backend
    adminpanel --> backend
    marketplace -. login .-> keycloak
    adminpanel -. login .-> keycloak
    backend -- create session, refund --> stripe
    stripe -- webhooks --> backend
    customer -. pays on hosted page .-> stripe
    backend -- order e-mails --> smtp
```

## 4. Containers

```mermaid
flowchart TB
    browser([Browser])

    subgraph edge[Edge]
        envoy[Envoy gateway]
    end

    subgraph web[Web apps - Next.js]
        marketplace[marketplace]
        adminweb[admin]
    end

    subgraph services[Go services]
        catalog[catalog]
        inventory[inventory]
        cart[cart]
        orders[orders<br/>saga orchestrator]
        payments[payments]
        shipping[shipping]
        notifications[notifications]
    end

    subgraph infra[Infrastructure]
        pg[(PostgreSQL<br/>db per service)]
        redis[(Redis)]
        kafka[[Kafka]]
        minio[(MinIO)]
        keycloak[Keycloak]
    end

    stripe[Stripe]
    smtp[SMTP]

    browser --> envoy
    envoy --> marketplace
    envoy --> adminweb
    envoy --> keycloak
    marketplace -- REST/JSON --> envoy
    adminweb -- REST/JSON --> envoy
    envoy -- gRPC --> catalog
    envoy -- gRPC --> inventory
    envoy -- gRPC --> cart
    envoy -- gRPC --> orders
    envoy -- gRPC --> payments
    envoy -- gRPC --> shipping
    envoy -- SSE --> notifications
    stripe -- webhook --> envoy

    orders -- gRPC: prices --> catalog
    cart -- gRPC: validate SKU --> catalog

    catalog --- pg
    inventory --- pg
    orders --- pg
    payments --- pg
    shipping --- pg
    cart --- redis
    catalog --- redis
    notifications --- redis
    catalog --- minio

    orders <--> kafka
    inventory <--> kafka
    payments <--> kafka
    shipping <--> kafka
    catalog --> kafka
    kafka --> cart
    kafka --> notifications

    payments --> stripe
    notifications --> smtp
```

### 4.1 Web applications

| App | Path | Audience | Notes |
|---|---|---|---|
| marketplace | `web/marketplace` | customers, guests | catalog, cart, checkout, orders page |
| admin | `web/admin` | role `admin` | products, stock, orders, payments, cancellation |

Both apps share a UI package (`web/packages/ui`, Tailwind CSS and shadcn/ui) and the JS API client generated from OpenAPI (`web/packages/api-client`) in one pnpm workspace rooted in `web/`. They are written in JavaScript with the conventions that keep a later move to TypeScript small (ADR 0017). The Next.js server side acts as the backend-for-frontend: it holds the session, attaches the access token to API calls, composes data for pages and proxies the SSE stream. Tokens never reach browser JavaScript.

### 4.2 Backend services

| Service | Responsibility | Owns | Sync API | Async |
|---|---|---|---|---|
| **catalog** | products, variants (SKU), categories, prices, image keys, search | Postgres, Redis cache, MinIO objects | public read API, admin CRUD, presigned upload URLs | publishes `catalog.events` |
| **inventory** | stock levels per SKU, reservations with TTL | Postgres | availability read, admin stock adjustments | consumes `inventory.commands`, publishes `inventory.events` |
| **cart** | guest and user carts (SKU + quantity only), merge at every login (ADR 0023) | Redis | read the cart; add, change and remove items; merge | consumes `orders.events` (clear cart on `OrderCreated`) |
| **orders** | order aggregate, state machine, saga orchestration, deadlines | Postgres | create/list/get order, admin list/cancel | publishes `orders.events` and command topics, consumes reply events |
| **payments** | Stripe wrapper: checkout sessions, webhooks, refunds, payment ledger | Postgres | admin payments read, Stripe webhook endpoint (HTTP) | consumes `payments.commands`, publishes `payments.events` |
| **shipping** | shipments behind a carrier provider interface; fake carrier advances statuses on a timer | Postgres | shipment read | consumes `shipping.commands`, publishes `shipping.events` |
| **notifications** | pushes status updates to UI over SSE, sends order e-mails | Redis pub/sub (no durable data) | SSE endpoint (HTTP) | consumes all `*.events` topics |

Admin functionality is exposed by each owning service as a separate gRPC service (for example `OrdersAdminService`) guarded by the `admin` role. There is no reporting service; simple joins are done in the admin app's server side.

## 5. Communication

### 5.1 External API

- Envoy is the single entry point. It routes by host: API, marketplace, admin, Keycloak.
- REST/JSON requests are transcoded to gRPC using HTTP annotations in the proto files. Proto is the single source of truth for contracts.
- Lists that people browse are paged by number: the request has `page` (starting at 1) and `page_size`, the response `total_size` (ADR 0020).
- Envoy validates Keycloak JWTs on protected routes and forwards the token downstream.
- Two endpoints are plain HTTP and described by hand-written OpenAPI: the Stripe webhook (`payments`) and the SSE stream (`notifications`).
- Envoy uses a static configuration (ConfigMap); no xDS control plane.

### 5.2 Synchronous calls (gRPC)

Used for queries that need an immediate answer:

- `orders → catalog`: authoritative prices and titles at checkout (stored as a snapshot in the order).
- `cart → catalog`: SKU validation when adding items.

A price coming from the browser or the cart is never trusted.

### 5.3 Asynchronous messaging (Kafka)

Used for every state transition that crosses a service boundary.

| Topic | Producer | Consumers |
|---|---|---|
| `orders.events` | orders | cart, notifications |
| `inventory.commands` | orders | inventory |
| `inventory.events` | inventory | orders, notifications |
| `payments.commands` | orders | payments |
| `payments.events` | payments | orders, notifications |
| `shipping.commands` | orders | shipping |
| `shipping.events` | shipping | orders, notifications |
| `catalog.events` | catalog | catalog cache invalidation, inventory (new SKU) |
| `<topic>.dlq` | consumers | manual inspection |

Rules:

- Messages are protobuf; schemas live in `contracts` (no Schema Registry).
- Partition key is `order_id` for order-related topics, which preserves per-order ordering.
- Delivery is at-least-once. Producers use a **transactional outbox**; consumers are **idempotent** via a processed-messages table.
- Messages that cannot be processed go to a dead-letter topic.

### 5.4 Authentication and authorization

- One Keycloak realm `merch`, exported to JSON in the repository. Keycloak persists to a Postgres database in every environment; the export is the initial state, imported into an empty database (ADR 0013).
- Clients: `marketplace`, `admin`, plus one confidential client per service for client-credentials calls.
- Roles: `customer`, `admin`.
- Web apps use Authorization Code + PKCE through `openid-client`; the access, refresh and ID tokens are kept in an encrypted (JWE) httpOnly session, cut into at most three cookies and read and written only by the `sessionStore` module (ADR 0019). The Next.js server refreshes the access token before it expires (ADR 0017). The refresh runs in the Next.js Proxy before the request is handled, because Server Components cannot set cookies; concurrent refreshes of one session are deduplicated within the process. A refresh token that Keycloak refuses ends the session, and the user is a guest again; while Keycloak cannot be reached, the session is kept and the refresh is tried again with the next request.
- `state`, `nonce` and the PKCE verifier of a started login are kept in a separate encrypted cookie for 10 minutes, sent only to the callback.
- Logout is a `POST` accepted only from the app's own origin. It removes the session cookies and sends the browser to the end-session endpoint of Keycloak with `id_token_hint`, so the Keycloak session ends without a confirmation page (ADR 0019).
- Envoy rejects unauthenticated requests on protected routes; every service verifies signature and roles again using `platform` middleware.
- Default deny on the API host: every route needs a valid access token with the audience `merch-api`, except the public routes, an explicit list in `deploy/envoy/envoy.yaml` (method and path). A new REST method is protected until it is added there. Envoy answers 401 for a missing or invalid token and 403 for a wrong audience, with a JSON `google.rpc.Status` body.
- Signing keys are rotated in three steps, because Envoy fetches the keys again only when its cache expires (5 minutes), not on an unknown key id: publish the new key without signing with it, make it the active key after the cache time, keep the old key for verification until the tokens it signed have expired.
- Background work (saga steps, Kafka consumers) uses service tokens obtained with client credentials.
- Guests can only use catalog and cart. A guest is identified by a random UUID that the Next.js server creates, keeps in an httpOnly cookie and sends to the cart API in the `Guest-Id` header. Whoever knows the id can use the cart, so it does not appear in URLs or logs (ADR 0023).
- The cart API serves guests and users at the same paths, with an optional token: with a token the cart belongs to the user (`sub`), without one to the guest in `Guest-Id`. An invalid or expired token is rejected with 401, by Envoy and by the service, and never treated as a guest (ADR 0023).
- The guest cart is merged into the user's cart at every login. Checkout requires a login, so it relies on the same merge, and the merged cart is shown before the order is placed (ADR 0023).

### 5.5 Live updates (SSE)

The browser has no access token, so it does not connect to `notifications` directly. It opens the stream against its own Next.js app, which proxies it and attaches the token.

```mermaid
sequenceDiagram
    autonumber
    participant B as Browser
    participant W as Next.js server
    participant E as Envoy
    participant N as notifications
    participant R as Redis pub/sub
    participant K as Kafka

    B->>W: EventSource /api/events (session cookie)
    W->>W: read session, refresh access token if expired
    W->>E: GET SSE endpoint (Authorization: Bearer)
    E->>N: forward after JWT validation
    N->>N: verify token, take user id
    N->>R: subscribe to the user's channel
    K-)N: order event
    N-)R: publish to the user's channel
    R-)N: deliver to the replica holding the connection
    N--)W: SSE event
    W--)B: SSE event (streamed, not buffered)
```

Rules:

- **Token expiry.** `notifications` validates the token on connect and closes the stream when the token expires. `EventSource` reconnects automatically and the Next.js server attaches a fresh token.
- **Events are hints, not the source of truth.** An event can be missed while the connection is down, so after every reconnect the frontend re-reads the order through the regular API.
- **Gateway.** The request timeout is disabled on the SSE route in Envoy so long-lived connections are not cut.
- **Scaling limit.** Envoy also fronts the marketplace, so the stream crosses it twice: browser → Envoy → Next.js → Envoy → `notifications`. Each connected user therefore holds two streams in Envoy, an inbound and an outbound socket in Next.js, and one connection in `notifications`. The stream is opened only on pages that wait for a status and closed when the user leaves them. This is acceptable at small scale, but the Next.js proxy is the weak link: its pods would have to scale with the number of open connections rather than with page load.
- **Evolution path.** At large scale the real-time path moves to its own public host (for example `events.<host>`) with a dedicated load balancer, and the browser connects to `notifications` directly using a short-lived one-time ticket issued by the Next.js server. The internal part (Kafka → `notifications` → Redis pub/sub) stays the same.

## 6. Data ownership

- One PostgreSQL instance per environment, one database and one DB user per service. A service never reads another service's tables.
- Migrations live inside the owning service. The service embeds them and applies them through `platform/migrator` at startup, before it serves requests.
- One Redis per environment, one Redis user per service, which can access only the keys with the prefix of the service (ADR 0024).
- Data needed from another service is fetched over gRPC or copied from events (orders keeps a snapshot of price, title and shipping address).
- Money is stored as integer cents (`int64`), single currency USD.

| Store | Used by | Content |
|---|---|---|
| PostgreSQL | catalog, inventory, orders, payments, shipping | system of record, outbox, processed messages |
| Redis | cart | system of record for carts: written to disk (AOF), never evicted; a guest cart expires 30 days after its last change, a user's cart does not expire (ADR 0024) |
| Redis | catalog | product and listing cache, invalidated by catalog events |
| Redis | notifications | pub/sub fan-out between replicas |
| MinIO | catalog | product images, uploaded through presigned URLs |

Catalog model: `Product → Variant (SKU)`. Price and stock are attached to the SKU, and the SKU is the identifier used by cart, orders and inventory.

Inventory protects against overselling with an atomic conditional update (`UPDATE ... WHERE available >= qty`) inside a single transaction per order: all lines are reserved or none.

## 7. Order flow

### 7.1 State machine

```mermaid
stateDiagram-v2
    [*] --> PENDING
    PENDING --> RESERVED: stock reserved
    PENDING --> CANCELLED: out of stock / timeout
    RESERVED --> AWAITING_PAYMENT: checkout session created
    RESERVED --> CANCELLED: session creation failed / timeout
    AWAITING_PAYMENT --> PAID: payment succeeded
    AWAITING_PAYMENT --> CANCELLED: payment failed / session expired
    PAID --> SHIPPED: shipment dispatched
    PAID --> REFUNDED: cancelled by admin, refund done
    SHIPPED --> DELIVERED
    DELIVERED --> [*]
    CANCELLED --> [*]
    REFUNDED --> [*]
```

### 7.2 Checkout saga (happy path)

`orders` is the orchestrator: it owns the state machine and sends commands; other services reply with events.

```mermaid
sequenceDiagram
    autonumber
    actor C as Customer
    participant W as marketplace (Next.js)
    participant O as orders
    participant Cat as catalog
    participant I as inventory
    participant P as payments
    participant S as Stripe
    participant Sh as shipping
    participant N as notifications

    C->>W: Place order (address, cart)
    W->>O: POST /orders (Idempotency-Key)
    O->>Cat: GetVariants (gRPC) — prices
    O-->>W: order PENDING
    O-)I: ReserveStock (command)
    Note over O: OrderCreated event clears the cart
    I-)O: StockReserved
    O-)P: CreateCheckoutSession (command)
    P->>S: Create Checkout Session
    P-)O: CheckoutSessionCreated (url)
    O-)N: order AWAITING_PAYMENT (url)
    N-->>W: SSE: checkout url
    W-->>C: Redirect to Stripe
    C->>S: Pay
    S->>P: Webhook checkout.session.completed
    P-)O: PaymentSucceeded
    O-)I: CommitReservation (command)
    O-)Sh: CreateShipment (command)
    Sh-)O: ShipmentDispatched
    Sh-)O: ShipmentDelivered
    O-)N: status changes
    N-->>W: SSE: PAID / SHIPPED / DELIVERED
```

### 7.3 Failure handling and compensation

| Situation | Reaction |
|---|---|
| Not enough stock | order → `CANCELLED` |
| Payment failed or Stripe session expired | release reservation, order → `CANCELLED` |
| A saga step missed its deadline | background worker in `orders` finds overdue orders and compensates; for the payment step it first reconciles with the Stripe API so a paid order is never cancelled |
| Admin cancels a paid, not yet shipped order | Stripe refund + return stock, order → `REFUNDED` |
| Duplicate request or message | idempotency key on `POST /orders`; idempotent consumers; Stripe webhook events deduplicated by event id |

Reservations have a TTL of about 30 minutes, matching the Stripe Checkout session lifetime. A successful payment turns the reservation into a stock deduction.

`payments` treats Stripe webhooks as the source of truth, verifies their signature and keeps its own ledger (payments, refunds, received webhook log). Card data never enters the system.

## 8. Repository structure

Monorepo with independent Go modules tied together by `go.work`.

```
.
├── services/
│   ├── catalog/            # each service: own go.mod
│   ├── inventory/
│   ├── cart/
│   ├── orders/
│   ├── payments/
│   ├── shipping/
│   └── notifications/
├── contracts/              # module: API contracts and generated code
│   ├── proto/merch/<service>/v1/
│   ├── openapi/            # hand-written OpenAPI (webhook, SSE)
│   └── gen/                # generated and committed, one directory per kind
│       ├── go/proto/       # Go code from proto
│       ├── openapi/        # OpenAPI from proto
│       └── descriptor/     # descriptor set for Envoy
├── platform/               # module: cross-service infrastructure libraries
│   ├── logger/  closer/  config/  auth/  grpcx/
│   ├── kafka/  outbox/  migrator/  otel/  testcontainers/
├── tools/                  # module: pinned Go dev tools (`tool` directives, run with `go tool`)
├── web/
│   ├── marketplace/
│   ├── admin/
│   └── packages/           # shared UI, generated API client
├── deploy/
│   ├── compose/            # infrastructure for local development
│   ├── docker/             # Dockerfiles of the Go services and of the marketplace
│   ├── helm/               # generic chart for services and web apps, infrastructure charts, values per component and environment
│   ├── kind/               # local cluster configuration, deploy script, dev Secrets
│   ├── envoy/
│   ├── postgres/           # init scripts: a database and a role per service
│   ├── redis/              # settings and start script: a user per service
│   └── keycloak/           # realm export
├── tests/
│   └── e2e/                # Playwright scenarios against the whole system
├── docs/
│   └── architecture/
│       ├── README.md       # this document
│       └── adr/
├── .github/workflows/
├── CODEOWNERS
├── Taskfile.yml
└── go.work
```

### 8.1 Dependency rules

- A service imports only `contracts` and `platform`, never another service.
- `platform` contains no business logic and does not import `contracts`.
- `depguard` in CI (`.golangci.yml`) enforces that `platform` does not import `contracts`, and the direction of the layers inside a service ([§8.2](#82-service-layout)): `domain` imports no other package of the service, `usecase` imports no `adapters` or `app`, `adapters` import no `app`, and only `app` imports `migrations`. The layer rules select files of every service by path but list the denied packages per service, because depguard matches packages by prefix; a new service adds its entries. Isolation between services comes from Go's `internal/` visibility: a service keeps its packages under `internal/` ([service template](service-template.md)), so no other service can import them. The one exception is the package `migrations`, which only embeds the SQL files next to it, because `go:embed` cannot read a parent directory; any other service package outside `internal/` and `cmd/` is caught in review. Ownership is declared in `CODEOWNERS`.

### 8.2 Service layout

Every Go service follows the same hexagonal template: `domain` (the model and its rules), `usecase` (use cases and the ports they declare), `adapters/in` and `adapters/out` (inbound and outbound adapters, grouped by technology, or by external system for outbound clients) and `app` (wiring and lifecycle), with dependencies pointing inward: `adapters → usecase → domain`. Use cases separate commands from queries, and queries read through read models instead of aggregates.

The layout and the rules are in [service-template.md](service-template.md); the reasons in [ADR 0014](adr/0014-go-service-template.md), for the wiring in [ADR 0015](adr/0015-service-wiring.md) and for validation and error logging in [ADR 0016](adr/0016-input-validation.md).

### 8.3 Contracts

- The module `contracts` holds only contracts between services and with external clients (proto and OpenAPI sources, later also Kafka messages) and the artifacts generated from them. Ports of a service and common helpers do not belong there (ADR 0022).
- `buf` for linting, breaking-change detection and code generation.
- Packages are versioned: `merch.<service>.v1`.
- A field of a message is deleted only together with reserving its number and its name (`reserved 4; reserved "old_name";`), so that no later field reuses them; `buf breaking` fails otherwise (ADR 0020).
- Generated Go code is committed to `contracts`; CI fails if it differs from the proto sources.
- OpenAPI is generated from proto (`protoc-gen-openapiv2`) into one spec in `contracts/gen/openapi/`. An OpenAPI 3 spec is derived from it with Go tooling and committed next to it; the JS client for the web apps is generated from the v3 spec (ADR 0017). Generated files live under `contracts/gen/`, hand-written OpenAPI under `contracts/openapi/`. Metadata that proto does not carry (title, version, security definitions, header parameters, error responses, examples) is set in the plugin configuration `contracts/openapiv2.config.yaml`, not as options in the proto files.
- The proto descriptor set for Envoy transcoding is built with `buf build` as a plain `FileDescriptorSet`, imports included, into `contracts/gen/descriptor/merch.binpb` and committed; the compose and the cluster Envoy mount the same file (ADR 0004, ADR 0011).

## 9. Configuration and secrets

- Environment variables only (12-factor), parsed and validated at startup by `platform/config`. `config.Load` reports every missing, malformed or invalid variable at once, one per line with the variable name, and the service stops.
- Each service owns its root config struct. A `platform` package that needs configuration exports a plain config section with `env` and `envDefault` tags and no prefix, named `Config` or, when the package has several, after its part (`grpcx.ServerConfig`, `grpcx.ClientConfig`); the service embeds it with `envPrefix` (`LOG_`, `GRPC_`, `AUTH_`), so variable names are the same in every service. The prefix of a gRPC client section is the name of the called service (`CATALOG_ADDR`, `CATALOG_TIMEOUT`). Sections are plain structs without getter interfaces; derived values are methods on the value.
- A section may have `Validate() error`. Its messages name the variables without the prefix (`ADDR: must be host:port`); `config.Load` adds the prefix the service set (`GRPC_ADDR: …`). A section is not validated when a variable in it or in its nested sections is missing, empty or malformed, so a problem anywhere also skips the validation of the root struct.
- `otel` has no section of its own and uses the standard `OTEL_*` variables.
- Services do not read `.env` files; the Taskfile loads them for local runs.
- Local: `.env` files with a committed example. Kubernetes: ConfigMap and Secret. Charts refer to Secrets by name and never render them, except for the public dev credentials in the realm import; the dev Secrets of Kind are a committed manifest, those of staging will come from GitHub Secrets at deploy time (ADR 0021).

## 10. Observability

A cross-cutting requirement from the first service:

- OpenTelemetry tracing propagated through gRPC and Kafka headers.
- Prometheus metrics, Grafana dashboards.
- Structured logs carrying the trace id.

The storage stack (Tempo/Jaeger, Loki) is deployed in a dedicated phase.

## 11. Environments and deployment

| Environment | How | Purpose |
|---|---|---|
| local (compose) | docker-compose runs infrastructure (Postgres, Redis, Kafka, Keycloak, MinIO, Mailpit) and the Envoy gateway; Go services and web apps run from the host | fast development loop |
| local (Kind) | the whole system from the same Helm charts as staging | full-system check, end-to-end tests |
| staging | any Kubernetes cluster reachable from GitHub Actions through a kubeconfig secret | integration environment; not set up yet, no phase includes it |

- Envoy is the entry point in every environment, with the same static configuration (`deploy/envoy/envoy.yaml`) in compose and in the cluster. Upstreams are addressed by service DNS name and cluster port (`catalog:50051`): in the cluster the names are Kubernetes Services, in compose `extra_hosts` resolves them to the host, where services and web apps run (ADR 0011, ADR 0012).
- In the cluster Envoy is the only entry point, without an ingress controller; in Kind its Service is a `NodePort` mapped to host port 8080. A CoreDNS rewrite in Kind sends the public hosts to Envoy, so pods use the same URLs as the browser (ADR 0021).
- The Envoy chart mounts `envoy.yaml` and the descriptor set from one ConfigMap, made from the files in the repository; a change to either restarts Envoy on the next deployment.
- A gRPC service has a ClusterIP Service while it runs one replica and a headless one with two or more, so that Envoy balances per request; services that call it directly also use the `round_robin` policy (ADR 0021).
- One generic Helm chart for Go services and web apps with values per component and per environment. Every component is a release of its own, all in one namespace, without an umbrella chart (ADR 0021).
- One Dockerfile builds all Go services, another one the marketplace: the standalone server of Next.js on the `slim` Node.js image. An image is the same for every environment; the demo seed is a separate image, run as a Helm hook in Kind only. Kind uses images built locally from the working tree (ADR 0021).
- `task kind:deploy` builds the images, tags each with a part of its ID, which depends on its content, and installs the releases in the order of their dependencies: Postgres, Keycloak, the services, Envoy, the web apps. A pod restarts only when its image or its ConfigMap changed.
- A migration is compatible with the previous version of its service, which keeps running during a rolling update (ADR 0021).
- Infrastructure uses simple single-replica charts (Kafka in KRaft mode). In production these would be managed services or operators.
- Keycloak runs in the production mode (`start`) in the cluster and in the development mode (`start-dev`) in compose, with the same realm files. The dev users are a separate file, which the chart mounts only when the values of the environment ask for it, as those of Kind do (ADR 0021).
- In compose, all data of the stack, Keycloak's included, is kept between restarts. The Keycloak realm and the Postgres init scripts are applied only to an empty stack, so a change to either is applied by recreating the stack (`task compose:reset`), which deletes local data (ADR 0013). The settings and the users of Redis are applied on every start and need no reset. In Kind, data survives a deployment, and the same changes are applied by recreating the cluster (ADR 0021).
- Stripe webhooks are forwarded locally with the Stripe CLI.
- CI builds and tests only changed paths and builds the images they affect without publishing them. Publishing to GHCR and `helm upgrade` from CI are deferred until a staging cluster exists; the Envoy configuration and the realm are not ready for one yet (ADR 0021).

## 12. Development process

- Trunk-based development: short-lived branches, pull requests into `main`, Conventional Commits.
- Required checks: `golangci-lint` (including `depguard`), unit tests with the race detector, integration tests, `buf lint` and `buf breaking`, generated-code drift check, validation of the Helm charts, build of the affected images (ADR 0021), and a Conventional Commits check of the PR title, which becomes the squash commit message.
- Test levels:
  - unit — `domain` and `usecase`;
  - integration — adapters, migrations, the demo seed and the start and stop of the whole service against real dependencies with testcontainers; `platform/testcontainers` has a helper package per dependency (`pgtest`: an isolated Postgres database with the service's migrations applied; `redistest`: an empty Redis);
  - `platform` — every package has tests of its public behaviour, focused on its contract (for example error aggregation in `config`, shutdown order and timeouts in `closer`, token and role checks in `auth`). Pure wiring is not tested branch by branch. A package that talks to an external system is tested against a real or in-process dependency (testcontainers, `httptest`, `bufconn`) rather than mocks. Its integration tests follow the unit/integration split below (`platform/tests/<package>/`, build tag `integration`). Assertions use `testify` (`require`, `assert`);
  - end-to-end — a few browser scenarios (Playwright, `tests/e2e/`) against the whole system in Kind. Unit and integration tests live inside each service; end-to-end tests belong to no service and talk to the system only through the browser and the public API. The Stripe hosted page is not automated: the scenario stops at the redirect and the payment is simulated with a test webhook. `task e2e` runs them against the running cluster ([`tests/e2e/README.md`](../../tests/e2e/README.md)); it is not part of `task check`, because it needs the cluster and host port 8080. `task e2e:lint` checks their code with ESLint, Prettier and the type check of ADR 0018.
- Unit and integration tests are separated by location and build tag:
  - unit tests sit next to the code they test and run with `task test` (`go test ./...`); CI runs them with the race detector (`task test:race`, `go test -race ./...`), and `task test:race:docker` does the same locally in the `golang` image, because `-race` needs cgo and a C compiler that developer machines need not have;
  - integration tests sit in `<module>/tests/`, in folders named after the tested package; in a service the folder of an adapter mirrors its path below `adapters/` (`tests/out/postgres/`, `tests/in/kafka/`), carry `//go:build integration` and run with `task test:integration` (`go test -count=1 -tags=integration ./tests/...`); they need Docker. `-count=1` bypasses the test cache, which does not track the Docker images and containers the tests use. They test a package from the outside; a service's `tests/` can import its `internal/` packages. `contracts` and `tools` have no integration tests.
- `golangci-lint` builds with the `integration` tag, so integration tests are linted; editors need the setting described in the root `README.md`.
- GitHub Actions workflows are linted with actionlint (`task lint:actions`).
- CI is three GitHub Actions workflows, all started by pull requests:
  - `ci` (`.github/workflows/ci.yml`), also started by every push to `main`. Its job `changes` compares the change with its base once and selects what runs (ADR 0001): `module`, a matrix that lints and tests each affected Go module (`.github/scripts/changed-go-modules.sh`); `proto`, which runs `buf lint`, `buf breaking` and the drift check when `contracts/`, `tools/` or a file that defines how buf runs changed; `actionlint`, when a workflow file, `Taskfile.yml`, `.tool-versions` or `.github/scripts/install-task.sh` changed; `envoy`, which runs `envoy --mode validate` on the gateway configuration when `deploy/envoy/`, `deploy/compose/`, the descriptor set or a file that defines how the check runs changed; `charts`, which lints the Helm charts, renders them with the values of every component and environment and validates the manifests with kubeconform (`task helm:check`) when `deploy/helm/` or a file that defines how the check runs changed; `image`, a matrix that builds the images of each affected Go service (`task images`) without publishing them, when `platform/`, `contracts/`, the module of the service, the Dockerfile, `.dockerignore`, `go.work` or a file that defines how the build runs changed; `web`, which installs the web workspace and runs its lint, type check, unit tests and build (`task web:install`, `web:lint`, `web:typecheck`, `web:test`, `web:build`; ADR 0018) when `web/`, the OpenAPI specs in `contracts/gen/openapi/` or a file that defines how the checks run changed; `web-image`, which builds the image of the marketplace (`task web:image`) without publishing it, when `web/`, its Dockerfile or a file that defines how the build runs changed; `e2e-lint`, which checks the code of the end-to-end tests without running them (`task e2e:lint`), when `tests/e2e/` or a file that defines how the check runs changed. A push without a usable base commit runs every job. The job `ci` always runs and fails if any job failed; the others pass when they succeed or are skipped;
  - `pr-title`, the Conventional Commits check of the title. It stays separate because it also runs when the title is edited, which must not re-run the `ci` jobs;
  - `e2e` (`.github/workflows/e2e.yml`), which runs the end-to-end scenario on a new Kind cluster with the local commands: `task kind:up`, `task kind:deploy`, which builds the images from the commit and publishes nothing, and `task e2e`. It is started by pull requests and pushes to `main` that change the deployed system, the test or a file that defines the build or the tools (a `paths` filter), and by hand. After a failure it keeps the Playwright report and the cluster logs for 7 days. It takes about 3.5 minutes (3:28 to 4:20 in three runs); if it typically takes more than 5, it is switched to manual runs only.
- The ruleset on `main` requires the checks `ci` and `pr-title`; the other jobs are skipped or renamed from one change to the next, `e2e` does not run for every pull request, and a required check that never runs stays pending. So a failed `e2e` does not block the merge: look at its result before merging.
- `task check` runs locally what CI checks: `lint`, `lint:actions`, `compose:envoy:validate`, `helm:check`, `test:race:docker`, `test:integration`, `images`, `web:lint`, `web:typecheck`, `web:test`, `web:build`, `web:image` and `e2e:lint`. It is the only place that lists them; `MODULES` narrows the Go checks to one module, the other checks always run.
- `Taskfile.yml` in the root includes per-service task files: code generation, lint, tests, migrations, compose up, deploy to Kind. Tool versions are pinned in the repository: Go by the `toolchain` directive in `go.work`, Go tools by `tool` directives in `tools/go.mod` (run with `go tool`), binary tools in `.tool-versions`; `task tools` installs the binaries into the project-local `.bin/`. A Go tool whose dependencies conflict with those of `tools/go.mod` is pinned as a binary tool and built with `go install` (actionlint).

## 13. Implementation phases

The marketplace frontend is not a separate phase: it starts in phase 1 and grows with every backend phase, so each phase ends with a feature usable in the browser.

| # | Phase | Backend | Marketplace frontend | Done when the end-to-end test shows |
|---|---|---|---|---|
| 1 | **Walking skeleton** | `platform`, `contracts`, and `catalog` taken through the whole path: Envoy, Keycloak, Postgres, compose, Kind, CI | app scaffold, generated API client, login through Keycloak, one page listing products from `catalog` | a user logs in and sees products |
| 2 | **cart** | guest carts, merge on login | product page, cart page | a guest fills a cart and keeps it after login |
| 3 | **orders + inventory** | order state machine, outbox, reservation saga | checkout page (address, place order), orders page | an order is placed and stock is reserved; an order for an out-of-stock SKU is cancelled |
| 4 | **payments** | Stripe Checkout, webhooks, refunds | redirect to Stripe, success and cancel return pages | the order becomes `PAID` after a simulated Stripe webhook |
| 5 | **shipping** | fake carrier and shipment statuses | shipment status on the order page | the order reaches `DELIVERED` |
| 6 | **notifications** | SSE and e-mail | live status updates instead of page refresh | the status changes on the page without a reload; the order e-mail arrives in Mailpit |
| 7 | **admin panel** | admin RPCs in each service | `web/admin`: products, stock, orders, payments, cancellation | an admin creates a product that appears in the shop; an admin cancels a paid order and it becomes `REFUNDED` |
| 8 | **observability** | tracing, metrics and log storage, dashboards | — | no new scenario; existing ones stay green |

Until phase 6 delivers SSE, the frontend polls the order to get the checkout URL and status changes.

Every phase is finished when its end-to-end check passes in Kind. Phases 1–6 extend one growing purchase scenario rather than adding a new test each time; phase 3 adds the out-of-stock scenario and phase 7 the admin scenarios, so the suite stays at a handful of tests.

## 14. Glossary

| Term | Meaning |
|---|---|
| **Product** | A sellable item as shown in the catalog (for example a t-shirt design). Owned by `catalog`. |
| **Variant / SKU** | A concrete purchasable version of a product (size, colour). Price and stock are attached to the SKU; it is the identifier shared by `catalog`, `cart`, `orders` and `inventory`. |
| **Inventory** | The name of the service (and its database) that keeps track of stock. It is not an entity: there is no `inventory` table or domain object. |
| **Stock** | The data the `inventory` service owns: the quantity of each SKU. Commands, events and entities use this word (`ReserveStock`, `StockReserved`, stock item). There is no separate `stock` service. |
| **Available / reserved** | The two parts of a SKU's stock: units that can still be sold, and units held for orders that are not yet paid. Units physically in the warehouse are the sum of both. |
| **Reservation** | A hold on stock for one order, with a TTL. It is committed when the order is paid and released when the order is cancelled or the TTL expires. |
| **Saga** | The multi-service order process coordinated by `orders`: reserve stock, take payment, ship. |
| **Command** | A message asking one service to do something (`inventory.commands`). Sent by the orchestrator. |
| **Event** | A message stating that something has happened (`inventory.events`). Published by the service that owns the fact. |
| **Compensation** | An action that undoes an earlier saga step, such as releasing a reservation or refunding a payment. |
| **Outbox** | A table written in the same transaction as the business change; a relay publishes its rows to Kafka, so a state change and its message cannot diverge. |
| **Snapshot** | A copy of another service's data taken at a point in time, such as the price and title stored in an order. |
