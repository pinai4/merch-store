# Local compose stack

docker-compose runs the infrastructure of the local development loop; Go services and web apps run from the host ([§11 Environments and deployment](../../docs/architecture/README.md#11-environments-and-deployment), ADR [0009](../../docs/architecture/adr/0009-local-and-cluster-deployment.md) and [0011](../../docs/architecture/adr/0011-envoy-in-local-compose.md)). The stack holds only what the current phase uses; Kafka, MinIO and Mailpit are added with the first service that needs them.

The compose project is named `merch-store`, so its containers and volumes are named `merch-store-*` whatever the directory is called.

## Prerequisites

The tools installed on the host, with their minimum versions, are listed in [`docs/process/dependencies.md`](../../docs/process/dependencies.md#installed-by-hand); `task doctor` checks them. The stack needs Docker with the Compose plugin, Task, and curl and jq for `compose:token` and `compose:keycloak:export`.

## First start

From the repository root:

```sh
cp deploy/compose/.env.example deploy/compose/.env   # once; .env is gitignored
task compose:up
```

`.env` holds the host ports and the passwords of the stack. When `.env.example` gets a new variable, add it to your `.env`; compose names a missing one when it stops. The values in `.env.example` are for local development only. Services do not read this file ([§9](../../docs/architecture/README.md#9-configuration-and-secrets)); each service gets its own configuration.

## Tasks

| Task | What it does |
|---|---|
| `task compose:up` | Starts the stack and returns when every container is healthy (`docker compose up -d --wait`). On an empty stack it creates the databases and Keycloak imports the realm; afterwards it starts the existing data and warns when the files the databases were created from have changed ([Data and `compose:reset`](#data-and-composereset)). Fails with a message if `deploy/compose/.env` is missing. |
| `task compose:down` | Stops and removes the containers. The volumes of Postgres and Redis, and so all data, Keycloak's included, are kept. |
| `task compose:reset` | Removes the containers and the volumes, then runs `compose:up`: the databases are created again from scratch, Redis is empty and Keycloak imports the realm from the repository. All local data is lost. |
| `task compose:keycloak:export` | Exports the `merch` realm and its users from Keycloak into `deploy/keycloak/`; stops Keycloak during the export ([Changing the realm](#changing-the-realm)). |
| `task compose:token` | Prints an access token of the dev user `customer`; `task compose:token -- admin` for `admin` ([Tokens from the command line](#tokens-from-the-command-line)). |
| `task compose:envoy:validate` | Checks the Envoy configuration with `envoy --mode validate`, using the image and the mounts of the compose service. CI runs it too. |

For anything else, run `docker compose` from `deploy/compose/`, for example `docker compose logs -f postgres`.

## Data and `compose:reset`

The data of the stack is in two volumes: `postgres-data`, with the service databases and the `keycloak` database, and `redis-data`, with the keys of Redis. `compose:down` and `compose:up` keep both, so users created in the realm, their tokens and the signing keys survive a restart.

Two directories are applied only to an empty stack:

- [`deploy/postgres/init/`](../postgres/init/): Postgres runs the init scripts only on an empty volume;
- [`deploy/keycloak/`](../keycloak/): Keycloak imports the realm only into an empty database (`--import-realm` skips a realm that already exists).

**A change to the realm or to the init scripts → `task compose:reset`; local data is lost. Export your own realm changes first** with `task compose:keycloak:export`, or they are lost too. This includes changes that arrive with `git pull` or a branch switch.

`compose:up` warns when either directory has changed since the databases were created, and tells you to run `compose:reset`; it does not reset by itself. It compares hashes that it writes to `deploy/compose/.stack-hash` (gitignored) when it creates the Postgres volume ([`stack-hash.sh`](stack-hash.sh)). `compose:keycloak:export` updates the realm hash, because after it the files match the database.

## Postgres

One instance with one database and one user per service ([§6 Data ownership](../../docs/architecture/README.md#6-data-ownership), ADR [0005](../../docs/architecture/adr/0005-database-per-service.md)), and one for Keycloak (ADR [0013](../../docs/architecture/adr/0013-keycloak-persists-to-a-database.md)). The init script [`deploy/postgres/init/10-service-databases.sh`](../postgres/init/10-service-databases.sh) creates them on the first start with an empty volume:

- the user and the database have the same name, and the user owns its database;
- the password comes from `<NAME>_DB_PASSWORD` in `.env`;
- a user can connect only to its own database; `postgres` and `template1` accept only the superuser `postgres` (password `POSTGRES_PASSWORD`).

| Used by | Database | User | Password variable |
|---|---|---|---|
| `catalog` | `catalog` | `catalog` | `CATALOG_DB_PASSWORD` |
| Keycloak | `keycloak` | `keycloak` | `KEYCLOAK_DB_PASSWORD` |

Connection string of a service running on the host, with the values of `.env.example`:

```text
postgres://catalog:catalog@localhost:5432/catalog
```

The init script runs only once per volume. After a change to it, or to a password in `.env`, run `task compose:reset`; this deletes all local data ([Data and `compose:reset`](#data-and-composereset)).

### Demo data

After the first `compose:up` and after every `compose:reset` the service databases are empty. `task catalog:seed` creates the tables of the catalog and loads the demo products of [`demo.sql`](../../services/catalog/internal/app/seed/demo.sql). It connects with `DATABASE_URL` of `services/catalog/.env`, and the service does not have to run.

It can be run again: it adds missing rows and does not update existing ones.

### Opening `psql`

To open `psql` without installing it on the host, run it in the Postgres container, from `deploy/compose/` with the stack running; `localhost:5432` is the server inside the container, whatever `POSTGRES_PORT` is:

```sh
docker compose exec postgres psql "postgres://catalog:catalog@localhost:5432/catalog"
```

## Redis

One instance with one user per service, which can access only the keys with the prefix of the service ([§6 Data ownership](../../docs/architecture/README.md#6-data-ownership), ADR [0024](../../docs/architecture/adr/0024-carts-in-redis.md)). Redis is the system of record for carts, not a cache: it writes every change to an append-only file in the `redis-data` volume and never evicts keys.

| Used by | User | Keys | Password variable |
|---|---|---|---|
| `cart` | `cart` | `cart:*` | `CART_REDIS_PASSWORD` |
| Admin work, the health check | `default` | all | `REDIS_PASSWORD` |

A client without a password is refused. A service user can read and write its keys and use transactions; commands that list or delete keys of other services, such as `SCAN`, `KEYS` and `FLUSHDB`, scripts and pub/sub are denied.

Connection string of a service running on the host, with the values of `.env.example`:

```text
redis://cart:cart@localhost:6379
```

The settings are in [`deploy/redis/redis.conf`](../redis/redis.conf); [`deploy/redis/start.sh`](../redis/start.sh) creates the users from the passwords on every start. So, unlike with Postgres, no change needs `compose:reset`, and the data is kept:

- a password in `.env`: run `task compose:up`, which recreates the container;
- a file in `deploy/redis/`: run `docker compose restart redis` from `deploy/compose/`; `compose:up` does not notice it.

To open `redis-cli` without installing it on the host, run it in the Redis container, from `deploy/compose/` with the stack running. As the service user, and as the administrator:

```sh
docker compose exec redis sh -c 'REDISCLI_AUTH="$CART_REDIS_PASSWORD" redis-cli --user cart'
docker compose exec redis sh -c 'REDISCLI_AUTH="$REDIS_PASSWORD" redis-cli'
```

## Keycloak

The identity provider, with one realm `merch` ([§5.4](../../docs/architecture/README.md#54-authentication-and-authorization), ADR [0008](../../docs/architecture/adr/0008-authentication-model.md), [0013](../../docs/architecture/adr/0013-keycloak-persists-to-a-database.md)). It keeps its data in the `keycloak` database of Postgres ([Postgres](#postgres)) and starts after Postgres is healthy. It is reached only through Envoy, on `http://auth.merch.localhost:8080`; its own port is not published on the host.

| What | URL |
|---|---|
| Issuer (`AUTH_ISSUER_URL` of the services) | `http://auth.merch.localhost:8080/realms/merch` |
| Discovery document | `http://auth.merch.localhost:8080/realms/merch/.well-known/openid-configuration` |
| Account console of a dev user | `http://auth.merch.localhost:8080/realms/merch/account` |
| Admin console | `http://auth.merch.localhost:8080/admin/`, user `KEYCLOAK_ADMIN_USERNAME` of `.env` |

Keycloak trusts the `X-Forwarded-*` headers from Envoy (`KC_PROXY_HEADERS=xforwarded`). Envoy sends `X-Forwarded-Proto` and `X-Forwarded-Port` (`append_x_forwarded_port` in `envoy.yaml`); without the port Keycloak would take the request for one to port 80 and reject browser requests from `http://auth.merch.localhost:8080` with `Invalid origin`, for example the account console after login.

The issuer is the same for the browser, Envoy and the services (ADR [0011](../../docs/architecture/adr/0011-envoy-in-local-compose.md)): `KC_HOSTNAME` in `compose.yaml` fixes it, whatever host a request comes from. Access tokens carry the audience `merch-api` (`AUTH_AUDIENCE` of the services) and the realm roles in `realm_access.roles`.

### The realm

The realm lives in [`deploy/keycloak/`](../keycloak/) as a Keycloak export: the realm in `merch-realm.json`, the users in `merch-users-0.json`. It is the initial state: Keycloak imports both when it starts with an empty database, that is on the first `compose:up` and after `compose:reset`. Later changes made in the console stay in the database until the next `compose:reset`; export them to keep them ([Changing the realm](#changing-the-realm)).

| Part | Contents |
|---|---|
| Realm roles | `customer`, `admin` |
| Client `marketplace` | Confidential, Authorization Code with PKCE `S256` required, no other flows. Redirect URI `http://merch.localhost:8080/api/auth/callback/keycloak`, post-logout redirect `http://merch.localhost:8080/*`, web origin `http://merch.localhost:8080`. Secret `KEYCLOAK_MARKETPLACE_CLIENT_SECRET` in `.env.example` |
| Client `dev-cli` | Public, direct access grants (username and password) only; for tokens from the command line in local development |
| Client scope `merch-api` | Audience mapper adding `merch-api` to access tokens; a default scope of `marketplace` and `dev-cli` |

### Dev users

| Username | Password | Realm roles |
|---|---|---|
| `customer` | `customer` | `customer` |
| `admin` | `admin` | `customer`, `admin` |

Both have a verified email and no required actions. The passwords, the client secret and the admin console password are public and for the local stack only. The `admin` user of the `merch` realm is not the administrator of the admin console, who belongs to the `master` realm.

### Tokens from the command line

```sh
task compose:token              # access token of customer
task compose:token -- admin     # access token of admin
curl -H "Authorization: Bearer $(task compose:token)" http://api.merch.localhost:8080/v1/products
```

A token lives 5 minutes.

### Changing the realm

1. Make the change in the admin console, in the `merch` realm.
2. Run `task compose:keycloak:export`. It stops Keycloak for about half a minute, exports the realm and the users into `deploy/keycloak/` and starts Keycloak again with the same data. Keycloak requires the server to be stopped for an export ([Keycloak documentation](https://www.keycloak.org/server/importExport)).
3. Review the diff and commit it. An export without changes gives no diff: the task sorts the lists that Keycloak writes in a different order each time.

To take a realm change from the repository, for example after `git pull`, run `task compose:reset` ([Data and `compose:reset`](#data-and-composereset)).

The export leaves out the realm keys, so no private key is kept in the repository. Keycloak generates new signing keys when it imports the realm, that is on the first `compose:up` and after `compose:reset`; tokens issued before that no longer verify.

Do not edit the JSON by hand unless the change cannot be made in the console. Keycloak writes the file in its own form, and the next export would rewrite a hand-made layout.

### Logging in with curl

Keycloak treats `*.localhost` as a secure context, as browsers do, and sets its login cookies with `Secure` even over HTTP. Chrome and Firefox send them back; curl drops them, so a scripted login through the login form needs the cookies passed by hand with `-H "Cookie: ..."`. `compose:token` does not use cookies.

## Envoy gateway

Envoy is the single entry point, as in the cluster ([§5.1](../../docs/architecture/README.md#51-external-api), ADR [0004](../../docs/architecture/adr/0004-envoy-grpc-json-transcoding.md), [0011](../../docs/architecture/adr/0011-envoy-in-local-compose.md), [0012](../../docs/architecture/adr/0012-envoy-upstreams-by-service-name.md)). Its configuration is [`deploy/envoy/envoy.yaml`](../envoy/envoy.yaml), the same file in every environment. It listens on host port `8080` and routes by host:

| Host | Upstream | Notes |
|---|---|---|
| `api.merch.localhost` | `catalog:50051` (gRPC) | REST/JSON transcoded to gRPC from [`contracts/gen/descriptor/merch.binpb`](../../contracts/gen/descriptor/merch.binpb); gRPC errors become a JSON `google.rpc.Status` body. A JWT is required except on the public routes ([JWT validation](#jwt-validation)). With a valid token, a path that matches no HTTP rule and a raw gRPC call get 404 from Envoy (a gRPC client sees `UNIMPLEMENTED`): the external API is REST only; without one, 401 (`UNAUTHENTICATED`). |
| `merch.localhost` | `marketplace:3000` | WebSocket upgrade allowed, for the hot reload of `next dev`. |
| `auth.merch.localhost` | `keycloak:8080` | The `Host` header is passed unchanged. See [Keycloak](#keycloak). |
| any other host | — | 404 from Envoy. |

The port is fixed: it is part of the public URLs, the Keycloak issuer and the redirect URIs of the realm, so changing it would break login. If `8080` is taken on your machine, free it.

When an upstream is not running, Envoy answers 503, for example `GET http://api.merch.localhost:8080/v1/products` without `catalog`.

Envoy reads `envoy.yaml` and the descriptor set when it starts, and `compose:up` keeps a running Envoy. After a change to either, for example new public routes or a regenerated `merch.binpb`, run `docker compose restart envoy` from `deploy/compose/`. A change to the `envoy` service in `compose.yaml`, such as `extra_hosts`, is applied by `compose:up`, which recreates the container.

### JWT validation

The API host is default deny ([§5.4](../../docs/architecture/README.md#54-authentication-and-authorization)): Envoy checks the access token of every request with the `jwt_authn` filter, except on the public routes, and passes the `Authorization` header on to the service, which verifies the token again. The marketplace and Keycloak hosts are not checked.

- **Public routes** are listed in [`deploy/envoy/envoy.yaml`](../envoy/envoy.yaml), on the `api` virtual host, by method and path; the list is the only place to add one. Now: `GET /v1/products`, `GET /v1/products/{id}` and `GET /v1/variants`.
- **Token:** only from `Authorization: Bearer <token>`, issued by the `merch` realm (issuer `http://auth.merch.localhost:8080/realms/merch`) with the audience `merch-api`. `task compose:token` gives one.
- **Errors** have a JSON `google.rpc.Status` body:

  | Case | Status | Body |
  |---|---|---|
  | No token, a bad signature, an expired token, a wrong issuer | 401 | `{"code":16,"message":"Jwt is missing"}` (the message names the reason) |
  | A token without the `merch-api` audience | 403 | `{"code":7,"message":"Audiences in Jwt are not allowed"}` |

- **Signing keys:** Envoy fetches them from Keycloak inside the network and keeps them 5 minutes; it does not fetch them again for a token with an unknown key. The keys are stored in the `keycloak` database, so they do not change on `compose:up` or `compose:down`, nor when the Keycloak container is recreated, and Envoy can keep running. They change only when the realm is imported again, on `compose:reset`, which recreates Envoy as well. If you get 401 `Jwks doesn't have key to match kid or alg from Jwt` after recreating the database another way, run `docker compose restart envoy`.

```sh
curl -i http://api.merch.localhost:8080/v1/orders                  # 401
curl -i -H "Authorization: Bearer $(task compose:token)" \
  http://api.merch.localhost:8080/v1/orders                        # 404: passes the check, no such method
curl -i http://api.merch.localhost:8080/v1/products                # public: 503 without catalog
```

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
4. Run `task compose:envoy:validate`, then `task compose:up` (it recreates Envoy for the new `extra_hosts` line and so loads the new `envoy.yaml`).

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
| Redis | — | — | `6379` (`REDIS_PORT`) |
| Keycloak | — | through Envoy only (`auth.merch.localhost:8080`); `8080` inside the network | management `9000` (health), inside the network only |
| `catalog` | `50051` | — | — |
| `marketplace` | — | `3000` | — |
