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

## Ports

Host ports of the local stack. Services running on the host listen on their own ports; Envoy reaches them through `host.docker.internal` (ADR 0011).

| Component | gRPC | HTTP | Other |
|---|---|---|---|
| Postgres | — | — | `5432` (`POSTGRES_PORT`) |
| `catalog` | `50051` | — | — |
