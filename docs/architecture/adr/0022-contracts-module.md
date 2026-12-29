# 0022. The module of the API contracts is named `contracts`

Status: accepted. Amends [0001](0001-monorepo-with-shared-and-platform-modules.md).

## Context

ADR 0001 has two modules that every service may import: `platform`, the infrastructure libraries, and `shared`, the API contracts with the code generated from them. The name `shared` says who uses the module, not what is in it, and it is equally true of `platform`. It also gives no reason to keep unrelated code out: a common helper or a common model fits a module called `shared`.

## Decision

- **Name.** The module is `contracts`: the folder `contracts/`, the Go module `github.com/pinai4/merch-store/contracts` and the tasks `contracts:proto:*`. ADRs before this one call it `shared`.
- **What belongs in it.** Contracts between services and with external clients, and the artifacts generated from them: proto files of the gRPC APIs and of the Kafka messages, hand-written OpenAPI, the generated Go code, OpenAPI specs and the descriptor set for Envoy.
- **What does not.** A port, the interface a use case declares for what it needs, stays in its service (ADR 0014). Infrastructure code goes to `platform`. Common domain types and helpers have no module; a service keeps its own.
- The dependency rules of ADR 0001 stay: a service imports only `contracts` and `platform`, and `platform` does not import `contracts`.

## Alternatives

- **Keep `shared`.** No change to make, but the name stays unclear, and the change grows with every service that imports the module.
- **`api`.** Short and common in Go repositories, but it reads as the external API, while the module also holds internal gRPC calls and Kafka messages.
- **`proto`.** Names the format, not the purpose, and leaves out OpenAPI.

## Consequences

- Code that is neither a contract nor infrastructure has no obvious place. This is intended: sharing it couples services and needs a decision of its own.
- The proto packages (`merch.<service>.v1`), the REST paths and the wire format do not depend on the folder and do not change.
- Commits from before the rename have the contracts in `shared/`, so `contracts:proto:breaking` looks up the folder in the commit it compares with.
