# Merch Store

An online merchandise shop built as a set of Go microservices with a Next.js frontend. A pet project that follows the structure and process of a team-developed product.

**Status:** design complete, phase 1 (walking skeleton) in progress.

## Stack

Go · gRPC · Kafka · PostgreSQL · Redis · Keycloak · Envoy · Next.js · Stripe · Kubernetes (Kind, Helm)

## Getting started

Prerequisites: Go, [Task](https://taskfile.dev) v3, Docker with the Compose plugin, curl, jq, and for the web apps Node.js and pnpm. The minimum versions, how to install each tool and where every other version is pinned: [`docs/process/dependencies.md`](docs/process/dependencies.md). A C compiler is not needed: `-race` needs cgo, so `task test:race:docker` runs the tests in the `golang` image.

Then, from the repository root:

```sh
task doctor            # check the tools installed on the host; names what is missing
task tools             # run task doctor, then install pinned binaries into .bin/
task check             # run locally what CI checks (needs Docker, deploy/compose/.env, task web:install and task e2e:install:deps); one Go module: task check MODULES=platform
task contracts:proto:gen  # regenerate code from the proto contracts in contracts/
task --list            # all available tasks
```

`task check` runs these tasks in order and stops at the first failure; each of them can also run on its own:

```sh
task lint              # golangci-lint in every Go module
task lint:actions      # actionlint on the GitHub Actions workflows
task compose:envoy:validate  # envoy --mode validate on the gateway configuration (needs deploy/compose/.env)
task helm:check        # lint, render and validate the Helm charts (downloads the Kubernetes schemas)
task test:race:docker  # unit tests with the race detector, in Docker
task test:integration  # integration tests in every Go module (needs Docker), never cached
task images            # container images of the Go services and their seeds (needs Docker)
task web:lint          # ESLint and the Prettier check on the web workspace
task web:typecheck     # type check of the web workspace with tsc and each jsconfig.json
task web:test          # unit tests of the web workspace with Vitest
task web:build         # build of the web apps
task web:image         # container image of the marketplace (needs Docker)
task e2e:lint          # ESLint, the Prettier check and the type check of the end-to-end tests
```

`task test` runs unit tests without the race detector, and `task test:race` runs them with it on the host, if a C compiler is installed. Unit tests in CI use `task test:race`. The module and build caches of `task test:race:docker` stay in the Docker volume `merch-store-go`; `docker volume rm merch-store-go` clears them.

Other tools are not installed globally: `golangci-lint`, `actionlint`, `kind`, `kubectl`, `helm` and `kubeconform` live in the gitignored `.bin/` at the version from `.tool-versions`, and Go tools run with `go tool` at the versions from `tools/go.mod`. After a version changes in `.tool-versions`, run `task tools` again.

### Local stack

The infrastructure of the local loop runs in docker-compose; Go services and web apps run from the host. Setup, tasks and the port registry: [`deploy/compose/README.md`](deploy/compose/README.md).

```sh
cp deploy/compose/.env.example deploy/compose/.env   # once
task compose:up        # start and wait until healthy; compose:down stops and keeps the data, compose:reset deletes the data and recreates the databases
```

A Go service runs from the host with the variables of its `.env`, created from the committed example:

```sh
cp services/catalog/.env.example services/catalog/.env   # once
task catalog:seed      # create the tables and load the demo products; again after compose:reset
task catalog:run       # gRPC on :50051; Ctrl-C stops it gracefully
```

The marketplace runs from the host the same way, with the Node.js version of `web/.nvmrc` (`fnm use` or `nvm use` in `web/`):

```sh
cp web/marketplace/.env.example web/marketplace/.env.local   # once
task web:install       # install the dependencies of the web workspace
task web:dev           # dev server on :3000, open http://merch.localhost:8080
```

`task web:lint`, `task web:typecheck`, `task web:test` and `task web:build` check the web workspace.

Optional: [playwright-cli](docs/process/dependencies.md#optional-tools), a command-line browser for checking the running marketplace, also used by coding agents. Its browser is downloaded once; nothing else needs it:

```sh
task web:browser:install   # download its Chromium into ~/.cache/ms-playwright
task web:browser:show      # watch the running browser sessions live
```

### Local cluster

The whole system, with the services and web apps in containers, runs in a local Kind cluster at the same URLs. It needs host port 8080, so stop the compose stack first. Setup, logs and applying changes: [`deploy/kind/README.md`](deploy/kind/README.md).

```sh
task kind:up           # create the cluster
task kind:deploy       # build the images and deploy everything; again after a change
task kind:down         # delete the cluster and its data
```

### End-to-end tests

A Playwright scenario runs in a browser against the system in the Kind cluster. It is not part of `task check`. Watching the run, reading the report and adding steps: [`tests/e2e/README.md`](tests/e2e/README.md).

```sh
task e2e:install       # once: install the dependencies and Chromium
task e2e               # run the scenario against the running cluster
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
- [Local Kind cluster](deploy/kind/README.md)
- [End-to-end tests](tests/e2e/README.md)
- [Developer dependencies](docs/process/dependencies.md)
- [Issue tracker conventions](docs/process/issue-tracker.md)
- [Working with AI agents](docs/agents/README.md)
