# Developer dependencies

What a developer needs on the machine, and where the repository pins every other version. Each version is pinned in one place; this document names the place and the way to update it.

## Installed by hand

The only tools a developer installs. `task doctor` checks them and reports every problem in one run; `task tools` runs it first.

| Tool | Minimum | Used by | Checked by `task doctor` |
|---|---|---|---|
| Go | 1.21, any later release | every Go task; installs Task and actionlint | present, loads `go.work` |
| [Task](https://taskfile.dev) | 3.x, the version of `task` in [`.tool-versions`](../../.tool-versions) | every task | version |
| Docker, with a running daemon | — | `test:race:docker`, integration tests (testcontainers), every `compose:` task | present, daemon reachable |
| Docker Compose plugin (`docker compose`) | 2.17 (`--wait-timeout` of `compose:up`) | every `compose:` task | version |
| curl | 7.76 (`--fail-with-body` of `compose:token`) | `tools:install:golangci-lint`, `compose:token` | present |
| jq | 1.6 (`walk` of `compose:keycloak:export`) | `compose:keycloak:export` | present |
| Git | — | the repository; `shared:proto:breaking` reads `.git` | no |

- **Go:** <https://go.dev/doc/install>. Any release from 1.21 on works: with the default `GOTOOLCHAIN=auto`, Go downloads the toolchain pinned in `go.work` on first use. With `GOTOOLCHAIN=local` the installed Go must be at least that version.
- **Task:** `go install github.com/go-task/task/v3/cmd/task@v<version>`, with the version from `.tool-versions`.
- **Docker** and **Docker Compose:** <https://docs.docker.com/get-started/get-docker/>. Docker Desktop includes the Compose plugin.
- **curl**, **jq**, **Git:** the package manager of the system.

The tasks also use the usual POSIX tools (`sh`, `awk`, `sed`, `sort`, `head`, `mktemp`, `basename`, `id`), which every Linux and macOS system has. Optional: a C compiler, only for `task test:race` on the host (`task test:race:docker` does without it).

The minimum versions of Docker Compose and Task are the ones `task doctor` checks; the Compose minimum is the `COMPOSE_MIN_VERSION` variable of the `doctor` task in [`Taskfile.yml`](../../Taskfile.yml). When a task starts to depend on a newer version of a host tool, raise the minimum in this table and, for Task or Compose, in the check.

## Pinned in the repository

Everything else is installed by the tasks or by Go at the version pinned in the repository.

| Dependency | Pinned in | Installed by | How to update |
|---|---|---|---|
| Go toolchain | `toolchain` directive in [`go.work`](../../go.work) | Go itself (`GOTOOLCHAIN=auto`); CI with `actions/setup-go` from `go.work` | Change the directive, for example `go work edit -toolchain=go1.27.5`. The `go` directives of `go.work` and the `go.mod` files are the minimum language version; raise them only when the code needs it. |
| Go tools: buf, protoc-gen-go, protoc-gen-go-grpc, protoc-gen-openapiv2 | `tool` directives and `require` of [`tools/go.mod`](../../tools/go.mod) | `go tool <name>` on first use; `task tools` downloads them | `go -C tools get <module>@<version>`, then `go -C tools mod tidy`, then `task shared:proto:gen` and commit the regenerated files. |
| Binary tools: golangci-lint, actionlint | [`.tool-versions`](../../.tool-versions) | `task tools` into the gitignored `.bin/`; CI with `task tools:install:<name>` | Change the version, run `task tools`, then `task lint` or `task lint:actions`. |
| Task | `.tool-versions` (minimum) | by hand, see above; CI with `go install` from `.tool-versions` | Change the version and install it. |
| Go module dependencies | `go.mod` and `go.sum` of each module (`platform`, `shared`) | Go | `go -C <module> get <dependency>@<version>`, then `go -C <module> mod tidy`. |
| buf dependencies (googleapis) | [`shared/buf.lock`](../../shared/buf.lock) | buf | `task shared:proto:deps`, then `task shared:proto:gen`. |
| Docker images of the local stack: Postgres, Keycloak, Envoy | `image:` in [`deploy/compose/compose.yaml`](../../deploy/compose/compose.yaml) | Docker, on `task compose:up` | Change the tag, then `task compose:up` (Postgres: also the test image, see below; a new major version needs `task compose:reset`). |
| Postgres image of the integration tests | `pgtest.Image` in [`platform/testcontainers/pgtest/pgtest.go`](../../platform/testcontainers/pgtest/pgtest.go) | testcontainers | Together with the compose image, see below. |
| `golang` image of `test:race:docker` | the `toolchain` directive in `go.work` | Docker | Follows the Go toolchain. |
| Ryuk image of testcontainers | the `testcontainers-go` version in `platform/go.mod` | testcontainers | Follows `testcontainers-go`. |
| GitHub Actions | commit SHA in `uses:`, with the version in a comment, in [`.github/workflows/`](../../.github/workflows/) | GitHub | Replace the SHA and the comment with those of the new release tag, then let `actionlint` and CI run. |

### The Postgres image

The integration tests run against the same Postgres as the local stack. The tag is pinned in two places, because the stack and the tests read it in different ways: `image:` of the `postgres` service in `compose.yaml`, and `pgtest.Image` in Go, the only copy in Go code. Both carry a comment that points to the other.

**Rule:** change the two together, in the same pull request.

Nothing checks this automatically: the tag changes rarely and by hand, and if the two drift apart the tests only run on another Postgres version than the stack. A check in `task check` and CI would cost more than it saves.

## Versions pinned below the latest

A version pinned on purpose below the latest release gets a comment with the reason next to the pin, for example a `#` comment in `.tool-versions` or `compose.yaml`, or `//` in `go.mod`. Without such a comment, a pin is expected to be updated to the latest release.

## Updates

Everything is updated by hand, with the commands in the table above. Automated updates are tracked in [#80](https://github.com/pinai4/merch-store/issues/80); when they land, this section lists what they cover.
