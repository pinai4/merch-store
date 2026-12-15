# 0014. Go service template

Status: accepted. Amended by [0015](0015-service-wiring.md) and [0016](0016-input-validation.md).

## Context

Every Go service follows the hexagonal layout of [§8.2](../README.md#82-service-layout): `domain`, `usecase`, `adapters`, `app`. The layout names the folders but not what goes into them: how a use case is shaped, how reads differ from writes, where interfaces are declared, how errors reach the client and how the service is assembled. `catalog` is the first service and the next services copy it, so these conventions are decided before it is written. The rules themselves are kept in [service-template.md](../service-template.md); this record gives the reasons and the options that were rejected.

## Decision

- **Layers.** `domain` is the domain layer, `usecase` the application layer (use cases and the ports they declare), `adapters` the adapters, `app` the composition root. Dependencies point inward: `adapters → usecase → domain`. Adapters are split by direction first: `adapters/in/<tech>` for inbound (driving) adapters such as the gRPC server and Kafka consumers, `adapters/out/<tech or system>` for outbound (driven) adapters such as Postgres, Redis, Kafka producers and clients of other services or third parties.
- **One handler per use case.** A use case is a `XxxQuery` or `XxxCommand` struct and a `XxxHandler`. A query handler returns `(R, error)`; a command handler returns only `error` (command-query separation). A command handler does not generate IDs: the ID of a new entity is passed in the command. Whether the API client sends it or the inbound adapter generates it is decided per API. Adapters call handlers directly; there is no mediator or bus.
- **CQRS at the application level, one database.** Commands change state through domain aggregates and the write repository. Queries read through read ports that return read models (`ProductView`) and never load aggregates. A command does not call query handlers and does not base decisions on read models. In an adapter the read port and the write repository are separate types that do not share mapping code.
- **Interfaces are declared by the consumer**, never in the adapter that implements them. A port used by several use cases is declared once, in the innermost package they share: the write repository of an aggregate in `domain`, a read port in `usecase`. A narrow interface next to one use case is only for a dependency no other use case needs. A port is changed as a shared contract: a use case that needs a different shape adds a method.
- **Growth.** A `usecase` package that grows is split into `usecase/query` and `usecase/command`; ports move with their consumers.
- **Errors.** `usecase` declares sentinel errors (`ErrNotFound`, `ErrInvalidArgument`), `domain` declares domain errors. Each inbound gRPC version folder maps them to gRPC status codes in one function; any other error becomes `Internal` without details.
- **Wiring.** `app` calls plain constructors; there is no DI container or framework, and wiring returns errors instead of panicking. Each resource and each runnable component is built by its own function, which registers its shutdown step in `platform/closer`.
- **Process.** One process per service runs all its components: gRPC server, consumers, workers.
- **API versions.** The inbound gRPC adapter has a folder per version of the service's proto package (`adapters/in/grpc/v1` for `merch.<service>.v1`), so two versions can be served side by side while clients migrate; all services of that proto package are implemented there. Outbound adapters, Kafka consumers and use cases have no version folders: an outbound adapter implements a port and moves to a new version of the remote contract inside, and a new behaviour is a new use case.

## Alternatives

- **Flat `handler/service/repository` layout.** Common in Go, but nothing keeps business rules out of handlers and repositories, and the dependency direction cannot be checked by package.
- **Adapters grouped by technology only** (`adapters/grpc`, `adapters/kafka`, `adapters/clients`). gRPC and Kafka work in both directions, so the technology does not tell whether an adapter is inbound or outbound, and a catch-all folder for outbound clients mixes two ways of grouping.
- **Inbound adapters outside `adapters/`** (`ports/` for inbound, `adapters/` for outbound). The same split under other names; `in/` and `out/` under one folder keep both directions visible as adapters.
- **Version folders everywhere** (outbound clients, consumers, use cases). Their consumers depend on a port, not on the version of a remote contract, so a version folder there adds a path segment without letting two versions coexist.
- **A service struct per aggregate** with a method per use case. The most common Go style; every method shares the dependencies of all the others, and a service with many commands grows into one large type. A handler per use case depends on what it uses and is tested alone.
- **Mediator or command bus.** Adds indirection that hides dependencies from the compiler; cross-cutting concerns (logging, tracing, recovery) are already covered by `platform/grpcx` interceptors.
- **DI framework** (`wire`, `fx`). `fx` resolves the graph by reflection at runtime; `wire` adds code generation. The graph of one service is small enough to write by hand, and the compiler checks it.
- **Reading through aggregates.** Loading a rich aggregate to return a list hydrates invariants nobody checks and ties the response shape to the write model.
- **Full CQRS with a separate read store** built by projections from events. Pays off when reads and writes differ strongly in load or shape; no service needs it, and it brings eventual consistency between writing and reading.
- **A package per use case** with its own narrow interfaces. A method used by many use cases ends up declared in many packages, and changing it for one use case is a change to all of them.

## Consequences

- Every use case is a type of its own; services with many use cases have many small files.
- Commands cannot return data; when the response needs the created entity, it is read back by the ID passed in the command.
- Read models and write models are written separately even where they look alike.
- Adding a component means adding a builder function in `app`. Running components in separate processes later reuses the same functions.
- The dependency direction between layers can be checked by package rules (`depguard`); the other rules are checked in review.
