# Local compose stack

docker-compose runs the infrastructure of the local development loop; Go services and web apps run from the host ([§11 Environments and deployment](../../docs/architecture/README.md#11-environments-and-deployment), ADR [0009](../../docs/architecture/adr/0009-local-and-cluster-deployment.md) and [0011](../../docs/architecture/adr/0011-envoy-in-local-compose.md)). The stack holds only what the current phase uses; Redis, Kafka, MinIO and Mailpit are added with the first service that needs them.

The compose project is named `merch-store`, so its containers and volumes are named `merch-store-*` whatever the directory is called.

## Prerequisites

- **Docker** with the Compose plugin (`docker compose`, v2.17 or later: `compose:up` uses `--wait-timeout`).
- **[Task](https://taskfile.dev) v3**, see the root [`README.md`](../../README.md#getting-started).

## First start

From the repository root:

```sh
cp deploy/compose/.env.example deploy/compose/.env   # once; .env is gitignored
task compose:up
```

`.env` holds the host ports and the passwords of the stack. The values in `.env.example` are for local development only. Services do not read this file ([§9](../../docs/architecture/README.md#9-configuration-and-secrets)); each service gets its own configuration.

## Tasks

| Task | What it does |
|---|---|
| `task compose:up` | Starts the stack and returns when every container is healthy (`docker compose up -d --wait`). Fails with a message if `deploy/compose/.env` is missing. |
| `task compose:down` | Stops and removes the containers. Volumes, and so the data, are kept. |
| `task compose:reset` | Removes the containers and the volumes, then runs `compose:up`: the databases are created again from scratch. |
| `task compose:envoy:validate` | Checks the Envoy configuration with `envoy --mode validate`, using the image and the mounts of the compose service. CI runs it too. |

For anything else, run `docker compose` from `deploy/compose/`, for example `docker compose logs -f postgres`.

## Postgres

One instance with one database and one user per service ([§6 Data ownership](../../docs/architecture/README.md#6-data-ownership), ADR [0005](../../docs/architecture/adr/0005-database-per-service.md)). The init script [`postgres/init/10-service-databases.sh`](postgres/init/10-service-databases.sh) creates them on the first start with an empty volume:

- the user and the database are named after the service, and the user owns its database;
- the password comes from `<SERVICE>_DB_PASSWORD` in `.env`;
- a service user can connect only to its own database; `postgres` and `template1` accept only the superuser `postgres` (password `POSTGRES_PASSWORD`).

| Service | Database | User | Password variable |
|---|---|---|---|
| `catalog` | `catalog` | `catalog` | `CATALOG_DB_PASSWORD` |

Connection string of a service running on the host, with the values of `.env.example`:

```text
postgres://catalog:catalog@localhost:5432/catalog
```

The init script runs only once per volume. After a change to it, or to a password in `.env`, run `task compose:reset`; this deletes all local data.

To open `psql` without installing it on the host (Linux; `--network host` makes `localhost` the host):

```sh
docker run --rm -it --network host postgres:19.0-alpine \
  psql "postgres://catalog:catalog@localhost:5432/catalog"
```

## Envoy gateway

Envoy is the single entry point, as in the cluster ([§5.1](../../docs/architecture/README.md#51-external-api), ADR [0004](../../docs/architecture/adr/0004-envoy-grpc-json-transcoding.md), [0011](../../docs/architecture/adr/0011-envoy-in-local-compose.md), [0012](../../docs/architecture/adr/0012-envoy-upstreams-by-service-name.md)). Its configuration is [`deploy/envoy/envoy.yaml`](../envoy/envoy.yaml), the same file in every environment. It listens on host port `8080` and routes by host:

| Host | Upstream | Notes |
|---|---|---|
| `api.merch.localhost` | `catalog:50051` (gRPC) | REST/JSON transcoded to gRPC from [`shared/gen/descriptor/merch.binpb`](../../shared/gen/descriptor/merch.binpb); gRPC errors become a JSON `google.rpc.Status` body. A path that matches no HTTP rule and a raw gRPC call get 404 from Envoy (a gRPC client sees `UNIMPLEMENTED`): the external API is REST only. |
| `merch.localhost` | `marketplace:3000` | |
| `auth.merch.localhost` | `keycloak:8080` | The `Host` header is passed unchanged. Returns 503 until Keycloak is added to the stack. |
| any other host | — | 404 from Envoy. |

The port is fixed: it is part of the public URLs, the Keycloak issuer and the redirect URIs of the realm, so changing it would break login. If `8080` is taken on your machine, free it.

When an upstream is not running, Envoy answers 503, for example `GET http://api.merch.localhost:8080/v1/products` without `catalog`.

### Upstream names

Envoy addresses each upstream by its service name and the port it has in the cluster. In the cluster the name is a Kubernetes Service. In compose, `extra_hosts` of the `envoy` service maps the name to the host, where the service runs:

```yaml
extra_hosts:
  - "catalog:host-gateway"
  - "marketplace:host-gateway"
```

To route to a new service or web app that runs from the host:

1. Add its cluster and route to `deploy/envoy/envoy.yaml`, with the service name and its port from [Ports](#ports).
2. Add `"<name>:host-gateway"` to `extra_hosts` in `compose.yaml`.
3. Run the service on the host on that port, listening on all interfaces (`0.0.0.0`): Envoy connects from the Docker network, not from `localhost`. Go services do so by default (`GRPC_HOST`).
4. Run `task compose:envoy:validate`, then `task compose:up`.

A component that runs inside compose, such as Keycloak, needs no `extra_hosts` line: its compose service name already resolves.

### Admin interface

The admin interface listens on `127.0.0.1:9901` inside the container only; the health check uses its `/ready`. To read it, for example the state of the upstreams:

```sh
docker compose exec envoy bash -c \
  "exec 3<>/dev/tcp/127.0.0.1/9901; printf 'GET /clusters HTTP/1.1\r\nHost: localhost\r\nConnection: close\r\n\r\n' >&3; cat <&3"
```

### Resolving `*.localhost`

The hosts must resolve to the loopback address on the machine that sends the request.

- **Browsers** (Chrome, Firefox) resolve every `*.localhost` name to loopback themselves.
- **curl** does the same (checked with curl 8.5).
- **Go programs and other tools** use the system resolver. On Linux with systemd-resolved (Ubuntu, Fedora and others) `*.localhost` resolves to `127.0.0.1` and `::1`; Envoy listens on both. Check with `getent hosts api.merch.localhost`.

If the check prints nothing, for example on macOS or on Linux without systemd-resolved, add the hosts to `/etc/hosts`:

```text
127.0.0.1 merch.localhost api.merch.localhost auth.merch.localhost
```

## Ports

Ports of the local stack and of the services that run on the host. A service listens on the same port as its Service in the cluster, because Envoy addresses it by name and port in both ([Upstream names](#upstream-names)).

| Component | gRPC | HTTP | Other |
|---|---|---|---|
| Envoy | — | `8080` (fixed) | admin `9901`, inside the container only |
| Postgres | — | — | `5432` (`POSTGRES_PORT`) |
| `catalog` | `50051` | — | — |
| `marketplace` | — | `3000` | — |
