# Go service template

How a Go service is laid out and where code goes. Only what the code does not show and no linter checks is written here; the reasons are in [ADR 0014](adr/0014-go-service-template.md), for the wiring in [ADR 0015](adr/0015-service-wiring.md) and for validation and error logging in [ADR 0016](adr/0016-input-validation.md).

The reference implementation is [`services/catalog`](../../services/catalog): `ListProducts` goes through every layer, from the gRPC adapter through the use case and its read port to the Postgres adapter, with unit tests of the use case and integration tests of the adapter and the service.

## Layout

```
services/<name>/
├── cmd/
│   ├── <name>/main.go      # loads config, calls app
│   └── seed/main.go        # loads config, calls app/seed (`task <name>:seed`)
├── internal/
│   ├── domain/             # aggregates, entities, rules, write repository ports; no external dependencies
│   ├── usecase/            # use case handlers, read ports and read models
│   ├── adapters/
│   │   ├── in/             # inbound (driving) adapters
│   │   │   ├── grpc/v1/    # gRPC server of merch.<name>.v1, error mapping
│   │   │   └── kafka/      # consumers
│   │   └── out/            # outbound (driven) adapters
│   │       ├── postgres/   # read port and repository implementations
│   │       ├── redis/
│   │       ├── kafka/      # producers
│   │       └── <system>/   # client of another service or a third party (inventory, stripe)
│   └── app/                # composition root: wiring, lifecycle, graceful shutdown
│       └── seed/           # demo data for local development and the code that loads it
├── migrations/             # SQL migrations and migrations.go, which embeds them
├── tests/                  # integration tests (//go:build integration), folders mirror the tested package's path
│   ├── app/                # the whole service: start, serve, stop
│   │   └── seed/
│   ├── migrations/
│   ├── in/kafka/
│   ├── out/postgres/
│   └── out/kafka/
├── Taskfile.yml
└── go.mod
```

A folder is created when the service needs it.

The top level of `internal/` holds only `domain`, `usecase`, `adapters` and `app`. New code goes into the one it belongs to, and technical code that several services need goes into `platform`; there is no `utils` or other folder next to the layers.

`migrations` is the only package outside `internal/` and `cmd/`, and it holds nothing but the embedded files ([§8.1](README.md#81-dependency-rules)).

Demo data is loaded by the separate binary `cmd/seed`, never by the service. Only `cmd/seed` imports `internal/app/seed`, so the service binary does not carry the data. It applies the migrations first, so the service does not have to run before it. The seed can be run again without changing the rows it created: fixed ids and `ON CONFLICT DO NOTHING`.

## Container image

[`deploy/docker/go-service.Dockerfile`](../../deploy/docker/go-service.Dockerfile) builds the images of every service ([ADR 0021](adr/0021-cluster-deployment.md)): `merch-store/<name>` with the binary of `cmd/<name>` and, when the service has `cmd/seed`, the separate `merch-store/<name>-seed`. `task images` and CI find the services by their directories under `services/`, so a new service needs no Dockerfile and no CI change, only:

- the layout above, with a `go.mod` that has `replace` directives for `platform` and `contracts`, and a committed `go.sum`;
- a task `images` in its Taskfile, like the one of `catalog`.

An image is built without the workspace (`GOWORK=off`), from the versions in the `go.mod` of the service, while local builds and tests use the workspace, where another module can raise the version of a shared dependency. Keep the versions equal.

The image has no shell and runs as a non-root user (65532). A service listens on a port above 1023 and does not write files.

## Deployment

The generic chart [`deploy/helm/app`](../../deploy/helm/app) deploys every Go service and web app ([ADR 0021](adr/0021-cluster-deployment.md)). A new service adds only its values, in `deploy/helm/values/<name>/`, like those of `catalog`:

- `common.yaml`: what is the same in every environment: the image repository, the port, the probe type, the names of the Secrets, the variables that do not change;
- `<environment>.yaml`, now only `kind.yaml`: the image tag, the URLs and the other variables of the environment, and the demo seed, which is enabled for Kind only.

The values and their defaults are described in [`values.yaml`](../../deploy/helm/app/values.yaml) of the chart. The rules it relies on:

- The release has the name of the service, and so has its Kubernetes Service, which Envoy addresses by name. `port` is the one in the [port registry](../../deploy/compose/README.md#ports), and `GRPC_PORT` in `env` is the same number.
- A variable that holds a secret goes into a Secret named after the service, with the variable names as keys. The values only name it in `secrets`. The seed gets the Secrets and not `env`.
- The chart sets `SHUTDOWN_TIMEOUT` from `shutdown.timeoutSeconds` and derives the termination grace period from it.

For the local Kind cluster ([`deploy/kind/`](../../deploy/kind)), add the Secret of the service to `secrets.yaml` and a line `app <name>` to `deploy.sh`, after the components it needs. A service with a database also needs the steps in the header of [`10-service-databases.sh`](../../deploy/postgres/init/10-service-databases.sh); they end with recreating the cluster, because the script runs only on an empty volume. `task kind:deploy` replaces the image tags of `kind.yaml` with ones made from the content of the images.

`task helm:check` and the CI job `charts` find the values by their directories, so a new service needs no change there.

## Layers

- Dependencies point inward: `adapters → usecase → domain`; `app` may import everything.
- `domain` imports no other package of the service and no infrastructure library.
- Of the service's packages, `usecase` imports only `domain`; it imports no adapter and no infrastructure library. Adapters convert between their transport types (proto, SQL rows, messages) and `usecase`/`domain` types; transport types do not cross into `usecase`.

## Use cases

- One use case is one `XxxQuery` or `XxxCommand` struct and one `XxxHandler` with `Handle(ctx, …)`, in one file.
- A query handler returns `(R, error)`. A command handler returns only `error`.
- A command handler does not generate IDs: a command that creates an entity takes its ID. Whether the API client sends it or the inbound adapter generates it is decided per API.
- Adapters call handlers directly. No mediator, bus or generic handler interface.

## Reads and writes

- A command loads aggregates through the write repository, lets the aggregate decide and saves it. It does not call query handlers and does not use read models.
- A query reads through a read port that returns read models (`XxxView`) declared in `usecase`. It does not load aggregates.
- In an adapter, the read port and the write repository are separate types in separate files (`product_reader.go`, `product_repository.go`) and do not share mapping code.

## Ports

- An interface is declared by its consumer, never in the adapter that implements it.
- A port used by several use cases is declared once, in the innermost package they share: the write repository of an aggregate in `domain`, a read port in `usecase`.
- A narrow interface next to one use case is only for a dependency no other use case needs.
- To change what a shared port returns for one use case, add a method; do not change an existing one.

## Growth

When `usecase` becomes hard to navigate, split it into `usecase/query` and `usecase/command`. Ports move with their consumers. Do not split into a package per use case.

## Adapters

- An adapter goes under `adapters/in/` if it calls use cases, and under `adapters/out/` if use cases call it through a port. Inside, adapters are grouped by technology, or by external system for clients.
- The inbound gRPC adapter has a folder per proto package version (`in/grpc/v1`); a new version gets a new folder next to it and calls the same use cases. Outbound adapters, consumers and use cases have no version folders.
- The package in `in/grpc/v<N>` is named after its folder (`v1`); `app` imports it as `grpcv<N>`.
- Packages with the same name in `in/` and `out/` (`kafka`) are imported with aliases in `app`.
- Integration tests of an adapter sit in `tests/` under the adapter's path below `adapters/` (`tests/out/postgres`).

## Validation

- A use case does not trust its caller. It checks the input it uses before acting on it, and the domain keeps its invariants in aggregates and value objects. Whichever adapter calls it, invalid input does not get past the use case.
- A use case returns an error as soon as it finds a problem; it does not try to collect every problem first. Some checks need the database or another service, and gathering all of them would make the use case more complex with no gain for the business logic. Cheap checks done together, such as the format of several fields, may be reported in one error.
- An inbound adapter checks the format of a request (required fields, length, range, pattern) before calling the use case. A form is the typical case: the client gets all field errors at once, as `InvalidArgument` with `google.rpc.BadRequest` field violations, and the use case is not called. These checks are for the client; the use case does not rely on them.
- An endpoint whose client gains nothing from adapter checks has none and relies on the use case. `ListProducts` is one: the page size comes from the client's code, and the marketplace turns the page number of its URL into a valid one before the call.

## Errors

- `usecase` declares sentinel errors (`ErrNotFound`, `ErrInvalidArgument`, …); `domain` declares domain errors. Wrap them with `%w`.
- Each inbound gRPC version folder maps them to gRPC status codes in one function. Any other error becomes `Internal`, and its text is not sent to the client.
- Errors are logged once, by the logging interceptor of `platform/grpcx`; adapters and use cases do not log them. An `Internal` error keeps its cause for that log: its `Error()` returns the cause and its `GRPCStatus()` the fixed status sent to the client.

## Wiring

- `app` builds the service from plain constructors. No DI container or framework, no `panic`.
- `New` builds the shared resources first (logger, tracing, database pool), then the components. A dependency only one component uses is built inside that component's function.
- Each runnable component (gRPC server, consumer, worker) is built by its own function, so it can later run in a process of its own. A shared resource gets its own function only when building it takes several steps (database pool: connect, ping); otherwise it is built inline in `New`.
- Builders are plain functions that take their dependencies as arguments, not methods of `App`, so the compiler checks the order of the wiring.
- A resource or component registers its shutdown step in `platform/closer` right after it is created.
- One process runs all components of the service: `Run` runs them concurrently, and when one fails, the others are stopped.
