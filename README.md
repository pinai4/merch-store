# Merch Store

An online merchandise shop built as a set of Go microservices with a Next.js frontend. A pet project that follows the structure and process of a team-developed product.

**Status:** design complete, phase 1 (walking skeleton) in progress.

## Stack

Go · gRPC · Kafka · PostgreSQL · Redis · Keycloak · Envoy · Next.js · Stripe · Kubernetes (Kind, Helm)

## Getting started

Prerequisites:

- **Go**, any recent release. The exact toolchain is pinned by the `toolchain` directive in [`go.work`](go.work); with the default `GOTOOLCHAIN=auto`, Go downloads it on first use.
- **[Task](https://taskfile.dev) v3**, at least the version pinned in [`.tool-versions`](.tool-versions):
  `go install github.com/go-task/task/v3/cmd/task@v<version>`
- `curl`, used to download pinned binaries.
- **Docker**, for integration tests (testcontainers) and for unit tests with the race detector. A C compiler is not needed: `-race` needs cgo, so `task test:race:docker` runs the tests in the `golang` image.

Then, from the repository root:

```sh
task tools             # install pinned binaries into .bin/ and check the environment
task check             # run locally what CI checks (needs Docker and deploy/compose/.env); one module: task check MODULES=platform
task shared:proto:gen  # regenerate code from the proto contracts in shared/
task --list            # all available tasks
```

`task check` runs these tasks in order and stops at the first failure; each of them can also run on its own:

```sh
task lint              # golangci-lint in every Go module
task lint:actions      # actionlint on the GitHub Actions workflows
task compose:envoy:validate  # envoy --mode validate on the gateway configuration (needs deploy/compose/.env)
task test:race:docker  # unit tests with the race detector, in Docker
task test:integration  # integration tests in every Go module (needs Docker), never cached
```

`task test` runs unit tests without the race detector, and `task test:race` runs them with it on the host, if a C compiler is installed. Unit tests in CI use `task test:race`. The module and build caches of `task test:race:docker` stay in the Docker volume `merch-store-go`; `docker volume rm merch-store-go` clears them.

Other tools are not installed globally: `golangci-lint` and `actionlint` live in the gitignored `.bin/` at the version from `.tool-versions`, and Go tools run with `go tool` at the versions from `tools/go.mod`. After a version changes in `.tool-versions`, run `task tools` again.

### Local stack

The infrastructure of the local loop runs in docker-compose; Go services and web apps run from the host. Setup, tasks and the port registry: [`deploy/compose/README.md`](deploy/compose/README.md).

```sh
cp deploy/compose/.env.example deploy/compose/.env   # once
task compose:up        # start and wait until healthy; compose:down stops, compose:reset recreates the databases
```

### Editor setup

Integration tests carry the build tag `integration` ([§12](docs/architecture/README.md#12-development-process)). Without the tag the editor's Go tooling ignores these files: no completion, no diagnostics. Enable it once in your editor; the settings are not committed.

- **VS Code** (Go extension), in user or workspace settings:

  ```json
  "gopls": { "build.buildFlags": ["-tags=integration"] }
  ```

- **GoLand / IntelliJ IDEA**: Settings → Go → Build Tags → Custom tags: `integration`.

`golangci-lint` already builds with the tag (`.golangci.yml`).

## Documentation

- [Architecture](docs/architecture/README.md)
- [Architecture decisions](docs/architecture/adr/README.md)
- [Local compose stack](deploy/compose/README.md)
- [Issue tracker conventions](docs/process/issue-tracker.md)
- [Working with AI agents](docs/agents/README.md)
