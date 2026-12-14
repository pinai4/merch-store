# Go service template

How a Go service is laid out and where code goes. Only what the code does not show and no linter checks is written here; the reasons are in [ADR 0014](adr/0014-go-service-template.md) and, for the wiring, [ADR 0015](adr/0015-service-wiring.md).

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

## Errors

- `usecase` declares sentinel errors (`ErrNotFound`, `ErrInvalidArgument`, …); `domain` declares domain errors. Wrap them with `%w`.
- Each inbound gRPC version folder maps them to gRPC status codes in one function. Any other error becomes `Internal`, and its text is not sent to the client.

## Wiring

- `app` builds the service from plain constructors. No DI container or framework, no `panic`.
- `New` builds the shared resources first (logger, tracing, database pool), then the components. A dependency only one component uses is built inside that component's function.
- Each runnable component (gRPC server, consumer, worker) is built by its own function, so it can later run in a process of its own. A shared resource gets its own function only when building it takes several steps (database pool: connect, ping); otherwise it is built inline in `New`.
- Builders are plain functions that take their dependencies as arguments, not methods of `App`, so the compiler checks the order of the wiring.
- A resource or component registers its shutdown step in `platform/closer` right after it is created.
- One process runs all components of the service: `Run` runs them concurrently, and when one fails, the others are stopped.
