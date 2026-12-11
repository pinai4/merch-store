# Local compose stack

docker-compose runs the infrastructure of the local development loop; Go services and web apps run from the host ([§11 Environments and deployment](../../docs/architecture/README.md#11-environments-and-deployment), ADR [0009](../../docs/architecture/adr/0009-local-and-cluster-deployment.md) and [0011](../../docs/architecture/adr/0011-envoy-in-local-compose.md)). The stack holds only what the current phase uses; Redis, Kafka, MinIO and Mailpit are added with the first service that needs them.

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
| `task compose:up` | Starts the stack and returns when every container is healthy (`docker compose up -d --wait`). Keycloak always starts from a new container, so the realm is the one in the repository ([Keycloak](#keycloak)); Envoy too, so it fetches the new signing keys ([JWT validation](#jwt-validation)). Fails with a message if `deploy/compose/.env` is missing. |
| `task compose:down` | Stops and removes the containers. The Postgres volume, and so its data, is kept; Keycloak data is removed. |
| `task compose:reset` | Removes the containers and the volumes, then runs `compose:up`: the databases are created again from scratch. |
| `task compose:keycloak:export` | Exports the `merch` realm and its users from the running Keycloak into `deploy/keycloak/` ([Changing the realm](#changing-the-realm)). |
| `task compose:token` | Prints an access token of the dev user `customer`; `task compose:token -- admin` for `admin` ([Tokens from the command line](#tokens-from-the-command-line)). |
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

To open `psql` without installing it on the host, run it in the Postgres container, from `deploy/compose/` with the stack running; `localhost:5432` is the server inside the container, whatever `POSTGRES_PORT` is:

```sh
docker compose exec postgres psql "postgres://catalog:catalog@localhost:5432/catalog"
```

## Keycloak

The identity provider, with one realm `merch` ([§5.4](../../docs/architecture/README.md#54-authentication-and-authorization), ADR [0008](../../docs/architecture/adr/0008-authentication-model.md)). It is reached only through Envoy, on `http://auth.merch.localhost:8080`; its own port is not published on the host.

| What | URL |
|---|---|
| Issuer (`AUTH_ISSUER_URL` of the services) | `http://auth.merch.localhost:8080/realms/merch` |
| Discovery document | `http://auth.merch.localhost:8080/realms/merch/.well-known/openid-configuration` |
| Account console of a dev user | `http://auth.merch.localhost:8080/realms/merch/account` |
| Admin console | `http://auth.merch.localhost:8080/admin/`, user `KEYCLOAK_ADMIN_USERNAME` of `.env` |

Keycloak trusts the `X-Forwarded-*` headers from Envoy (`KC_PROXY_HEADERS=xforwarded`). Envoy sends `X-Forwarded-Proto` and `X-Forwarded-Port` (`append_x_forwarded_port` in `envoy.yaml`); without the port Keycloak would take the request for one to port 80 and reject browser requests from `http://auth.merch.localhost:8080` with `Invalid origin`, for example the account console after login.

The issuer is the same for the browser, Envoy and the services (ADR [0011](../../docs/architecture/adr/0011-envoy-in-local-compose.md)): `KC_HOSTNAME` in `compose.yaml` fixes it, whatever host a request comes from. Access tokens carry the audience `merch-api` (`AUTH_AUDIENCE` of the services) and the realm roles in `realm_access.roles`.

### The realm

The realm lives in [`deploy/keycloak/`](../keycloak/) as a Keycloak export: the realm in `merch-realm.json`, the users in `merch-users-0.json`. Keycloak imports both when it starts with an empty database, and `compose:up` always gives it one, so a change made only in the console is lost at the next `compose:up`.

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
2. Run `task compose:keycloak:export`. It stops Keycloak for about half a minute, exports the realm and the users into `deploy/keycloak/` and starts Keycloak again with the same data.
3. Review the diff and commit it. An export without changes gives no diff.

The export leaves out the realm keys: Keycloak generates new signing keys on every `compose:up`, so tokens issued before it no longer verify, and no private key is kept in the repository.

Do not edit the JSON by hand unless the change cannot be made in the console. Keycloak writes the file in its own form, and the next export would rewrite a hand-made layout.

### Logging in with curl

Keycloak treats `*.localhost` as a secure context, as browsers do, and sets its login cookies with `Secure` even over HTTP. Chrome and Firefox send them back; curl drops them, so a scripted login through the login form needs the cookies passed by hand with `-H "Cookie: ..."`. `compose:token` does not use cookies.

## Envoy gateway

Envoy is the single entry point, as in the cluster ([§5.1](../../docs/architecture/README.md#51-external-api), ADR [0004](../../docs/architecture/adr/0004-envoy-grpc-json-transcoding.md), [0011](../../docs/architecture/adr/0011-envoy-in-local-compose.md), [0012](../../docs/architecture/adr/0012-envoy-upstreams-by-service-name.md)). Its configuration is [`deploy/envoy/envoy.yaml`](../envoy/envoy.yaml), the same file in every environment. It listens on host port `8080` and routes by host:

| Host | Upstream | Notes |
|---|---|---|
| `api.merch.localhost` | `catalog:50051` (gRPC) | REST/JSON transcoded to gRPC from [`shared/gen/descriptor/merch.binpb`](../../shared/gen/descriptor/merch.binpb); gRPC errors become a JSON `google.rpc.Status` body. A JWT is required except on the public routes ([JWT validation](#jwt-validation)). With a valid token, a path that matches no HTTP rule and a raw gRPC call get 404 from Envoy (a gRPC client sees `UNIMPLEMENTED`): the external API is REST only; without one, 401 (`UNAUTHENTICATED`). |
| `merch.localhost` | `marketplace:3000` | |
| `auth.merch.localhost` | `keycloak:8080` | The `Host` header is passed unchanged. See [Keycloak](#keycloak). |
| any other host | — | 404 from Envoy. |

The port is fixed: it is part of the public URLs, the Keycloak issuer and the redirect URIs of the realm, so changing it would break login. If `8080` is taken on your machine, free it.

When an upstream is not running, Envoy answers 503, for example `GET http://api.merch.localhost:8080/v1/products` without `catalog`.

### JWT validation

The API host is default deny ([§5.4](../../docs/architecture/README.md#54-authentication-and-authorization)): Envoy checks the access token of every request with the `jwt_authn` filter, except on the public routes, and passes the `Authorization` header on to the service, which verifies the token again. The marketplace and Keycloak hosts are not checked.

- **Public routes** are listed in [`deploy/envoy/envoy.yaml`](../envoy/envoy.yaml), on the `api` virtual host, by method and path; the list is the only place to add one. Now: `GET /v1/products` and `GET /v1/products/{id}`.
- **Token:** only from `Authorization: Bearer <token>`, issued by the `merch` realm (issuer `http://auth.merch.localhost:8080/realms/merch`) with the audience `merch-api`. `task compose:token` gives one.
- **Errors** have a JSON `google.rpc.Status` body:

  | Case | Status | Body |
  |---|---|---|
  | No token, a bad signature, an expired token, a wrong issuer | 401 | `{"code":16,"message":"Jwt is missing"}` (the message names the reason) |
  | A token without the `merch-api` audience | 403 | `{"code":7,"message":"Audiences in Jwt are not allowed"}` |

- **Signing keys:** Envoy fetches them from Keycloak inside the network and keeps them 5 minutes; it does not fetch them again for a token with an unknown key. Keycloak gets new keys on every `compose:up`, so `compose:up` recreates Envoy as well. A restart keeps the keys; if you recreate the Keycloak container another way, run `docker compose restart envoy`, or the new tokens get 401 `Jwks doesn't have key to match kid or alg from Jwt` for up to 5 minutes.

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
| Keycloak | — | through Envoy only (`auth.merch.localhost:8080`); `8080` inside the network | management `9000` (health), inside the network only |
| `catalog` | `50051` | — | — |
| `marketplace` | — | `3000` | — |
