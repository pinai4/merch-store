# Developer dependencies

What a developer needs on the machine, and where the repository pins every other version. Each version is pinned in one place; this document names the place and the way to update it.

## Installed by hand

The only tools a developer installs. `task doctor` checks them and reports every problem in one run; `task tools` runs it first.

| Tool | Minimum | Used by | Checked by `task doctor` |
|---|---|---|---|
| Go | 1.21, any later release | every Go task; installs Task and actionlint | present, loads `go.work` |
| [Task](https://taskfile.dev) | 3.x, the version of `task` in [`.tool-versions`](../../.tool-versions) | every task | version |
| Docker, with a running daemon | 23.0 (BuildKit by default, for `images`, `web:image` and `kind:deploy`) | `test:race:docker`, integration tests (testcontainers), `images`, `web:image`, every `compose:` and `kind:` task | present, daemon reachable |
| Docker Compose plugin (`docker compose`) | 2.17 (`--wait-timeout` of `compose:up`) | every `compose:` task | version |
| curl | 7.76 (`--fail-with-body` of `compose:token`) | `tools:install`, `compose:token`, `kind:up`, `e2e` | present |
| jq | 1.6 (`walk` of `compose:keycloak:export`) | `compose:keycloak:export`, `kind:up` | present |
| Git | — | the repository; `contracts:proto:breaking` reads `.git` | no |
| Node.js | the major version of [`web/.nvmrc`](../../web/.nvmrc) | every `web:` and `e2e:` task | present; the `web:` and `e2e:` tasks check the major version |
| pnpm | 10.0, the first release that switches to the version of `packageManager` by default | every `web:` and `e2e:` task | present |

- **Go:** <https://go.dev/doc/install>. Any release from 1.21 on works: with the default `GOTOOLCHAIN=auto`, Go downloads the toolchain pinned in `go.work` on first use. With `GOTOOLCHAIN=local` the installed Go must be at least that version.
- **Task:** `go install github.com/go-task/task/v3/cmd/task@v<version>`, with the version from `.tool-versions`.
- **Docker** and **Docker Compose:** <https://docs.docker.com/get-started/get-docker/>. Docker Desktop includes the Compose plugin.
- **curl**, **jq**, **Git:** the package manager of the system.
- **Node.js:** with a version manager that reads `.nvmrc`, such as [fnm](https://github.com/Schniz/fnm) or [nvm](https://github.com/nvm-sh/nvm): `fnm use` or `nvm use` in `web/`.
- **pnpm:** <https://pnpm.io/installation>. pnpm switches to the version pinned in `packageManager` by itself, so the installed release only starts it.

The tasks also use the usual POSIX tools (`sh`, `awk`, `sed`, `sort`, `head`, `mktemp`, `basename`, `id`), `bash`, `tar` and `sha256sum` or `shasum`, which every Linux and macOS system has. Optional: a C compiler, only for `task test:race` on the host (`task test:race:docker` does without it).

The minimum versions of Docker Compose and Task are the ones `task doctor` checks; the Compose minimum is the `COMPOSE_MIN_VERSION` variable of the `doctor` task in [`Taskfile.yml`](../../Taskfile.yml). When a task starts to depend on a newer version of a host tool, raise the minimum in this table and, for Task or Compose, in the check.

## Optional tools

Not needed by any check: `task check`, the `web:` lint, test and build tasks and CI run without them.

- **playwright-cli** (`@playwright/cli`), a command-line browser for checking the web apps by hand or by a coding agent: render, styles, navigation, the Keycloak login. It is a devDependency of the web workspace, installed by `task web:install` and run with `pnpm exec playwright-cli` from `web/`, or `pnpm -C web exec playwright-cli` from the repository root; how an agent uses it is in [`.claude/rules/web.md`](../../.claude/rules/web.md). Its browser is downloaded once with `task web:browser:install`: the Chromium build that the pinned `playwright-core` expects, into `~/.cache/ms-playwright/` (about 700 MB: the full browser for `--headed` and the dashboard, a headless shell for the rest), outside the repository and without root. After an update of the package, run the task again. `task web:browser:show` opens a live view of the running browser sessions. The configuration, [`web/.playwright/cli.config.json`](../../web/.playwright/cli.config.json), selects the browser and limits it to the hosts of the local stack; it is read from the current directory, so the tool runs from `web/`. pnpm does not link the agent skill the package ships: `permissions` in `web/pnpm-workspace.yaml` denies it.

## Pinned in the repository

Everything else is installed by the tasks or by Go at the version pinned in the repository.

| Dependency | Pinned in | Installed by | How to update |
|---|---|---|---|
| Go toolchain | `toolchain` directive in [`go.work`](../../go.work) | Go itself (`GOTOOLCHAIN=auto`); CI with `actions/setup-go` from `go.work` | Change the directive, for example `go work edit -toolchain=go1.27.5`. The `go` directives of `go.work` and the `go.mod` files are the minimum language version; raise them only when the code needs it. |
| Go tools: buf, protoc-gen-go, protoc-gen-go-grpc, protoc-gen-openapiv2; kin-openapi, the library of the repository's own `openapi2to3` (`tools/cmd/`) | `tool` directives and `require` of [`tools/go.mod`](../../tools/go.mod) | `go tool <name>` on first use; `task tools` downloads them | `go -C tools get <module>@<version>`, then `go -C tools mod tidy`, then `task contracts:proto:gen` and commit the regenerated files. Dependabot opens a pull request only for a known vulnerability, see [Updates](#updates); a bump of a protoc plugin or of kin-openapi fails the generated-code check in CI, so redo it by hand with the commands above. |
| Binary tools: golangci-lint, actionlint | [`.tool-versions`](../../.tool-versions) | `task tools` into the gitignored `.bin/`; CI with `task tools:install:<name>` | Change the version, run `task tools`, then `task lint` or `task lint:actions`. |
| Cluster tools: kind, kubectl, Helm, kubeconform | `.tool-versions` | `task tools` into `.bin/`: the release file, checked against its published SHA-256 | Change the version, run `task tools`, then for Helm and kubeconform `task helm:check`. CI installs all but kubeconform for the end-to-end scenario, and Helm and kubeconform for the chart checks, with `task tools:install:<name>`. kind and kubectl: see [The Kind node image](#the-kind-node-image). |
| Node image of the Kind cluster | `image:` in [`deploy/kind/cluster.yaml`](../../deploy/kind/cluster.yaml), by digest | kind, on `task kind:up` | Together with kind and kubectl, see [The Kind node image](#the-kind-node-image). |
| Task | `.tool-versions` (minimum) | by hand, see above; CI with [`.github/scripts/install-task.sh`](../../.github/scripts/install-task.sh) from `.tool-versions`: the release binary, checked against its published SHA-256 | Change the version and install it. |
| Go module dependencies | `go.mod` and `go.sum` of each module (`platform`, `contracts`, every service under `services/`) | Go | `go -C <module> get <dependency>@<version>`, then `go -C <module> mod tidy`. Dependabot opens a pull request only for a known vulnerability, see [Updates](#updates). |
| buf dependencies (googleapis) | [`contracts/buf.lock`](../../contracts/buf.lock) | buf | `task contracts:proto:deps`, then `task contracts:proto:gen`. |
| Docker images of the local stack: Postgres, Redis, Keycloak, Envoy | `image:` in [`deploy/compose/compose.yaml`](../../deploy/compose/compose.yaml) | Docker, on `task compose:up` | Change the tag, then `task compose:up` (Postgres: also the test image and the chart, see below; a new major version needs `task compose:reset`. Redis: also the test image, see below. Keycloak and Envoy: also the chart, see below). |
| Postgres image of the cluster | `image.tag` in [`deploy/helm/postgres/values.yaml`](../../deploy/helm/postgres/values.yaml) | Kubernetes, when the chart is installed | Together with the compose image, see below. |
| Keycloak image of the cluster | `image.tag` in [`deploy/helm/keycloak/values.yaml`](../../deploy/helm/keycloak/values.yaml) | Kubernetes, when the chart is installed | Together with the compose image, see below. |
| Envoy image of the cluster | `image.tag` in [`deploy/helm/envoy/values.yaml`](../../deploy/helm/envoy/values.yaml) | Kubernetes, when the chart is installed | Together with the compose image, see below. |
| Postgres image of the integration tests | `pgtest.Image` in [`platform/testcontainers/pgtest/pgtest.go`](../../platform/testcontainers/pgtest/pgtest.go) | testcontainers | Together with the compose image, see below. |
| Redis image of the integration tests | `redistest.Image` in [`platform/testcontainers/redistest/redistest.go`](../../platform/testcontainers/redistest/redistest.go) | testcontainers | Together with the compose image, see below. |
| `golang` image of `test:race:docker` and of the build stage of the service images | the `toolchain` directive in `go.work` | Docker | Follows the Go toolchain. |
| Base image of the Go services: distroless static | `FROM` in [`deploy/docker/go-service.Dockerfile`](../../deploy/docker/go-service.Dockerfile), by digest, because the tag moves | Docker, on `task images` | Take the index digest that `docker buildx imagetools inspect gcr.io/distroless/static-debian13:nonroot` prints first, replace the one in `FROM`, then `task images`. |
| `node` image (`slim`) of the marketplace: its build stage and its base image | `web/.nvmrc`; the variant in `FROM` of [`deploy/docker/marketplace.Dockerfile`](../../deploy/docker/marketplace.Dockerfile). By tag, because it names an exact version | Docker, on `task web:image` | Follows Node.js. |
| Ryuk image of testcontainers | the `testcontainers-go` version in `platform/go.mod` | testcontainers | Follows `testcontainers-go`. |
| Node.js | [`web/.nvmrc`](../../web/.nvmrc) | by hand, see above; CI with `actions/setup-node` from `web/.nvmrc` | Change the version, switch to it (`fnm use` or `nvm use`), then `task web:install`, `task web:lint`, `task web:typecheck`, `task web:test`, `task web:build`, `task web:image`, `task e2e:lint`. On a new major, move `@types/node` to the same major, see [Versions pinned below the latest](#versions-pinned-below-the-latest). |
| pnpm | `packageManager` in [`web/package.json`](../../web/package.json) and, with the same version, in [`tests/e2e/package.json`](../../tests/e2e/package.json); the `e2e:` tasks fail when the two differ | pnpm itself, on the first command in `web/` or `tests/e2e/`; CI with `pnpm/action-setup` from `packageManager`; the marketplace image with `npm install` from `packageManager` | Change the version in both files, then `task web:install`, `task web:image`, `task e2e:install:deps` and `task e2e:lint`. |
| npm packages of the web workspace | `package.json` of the workspace root and of each app or package under `web/`; exact versions in [`web/pnpm-lock.yaml`](../../web/pnpm-lock.yaml) | `task web:install` (`pnpm install --frozen-lockfile`) | In `web/`: `pnpm up --latest -r` or `pnpm --filter <package> add <dependency>@<version>`, then the `web:` checks. Peer ranges that a release of a package does not yet list are allowed in `overrides` of `web/pnpm-workspace.yaml`, with the reason; remove an entry when the package lists the version. Dependabot opens a pull request only for a known vulnerability, see [Updates](#updates). |
| npm packages of the end-to-end tests, Playwright among them | [`tests/e2e/package.json`](../../tests/e2e/package.json); exact versions in [`tests/e2e/pnpm-lock.yaml`](../../tests/e2e/pnpm-lock.yaml) | `task e2e:install:deps` (`pnpm install --frozen-lockfile`) | In `tests/e2e/`: `pnpm up --latest`, then `task e2e:install`, `task e2e:lint` and `task e2e`. Dependabot opens a pull request only for a known vulnerability, see [Updates](#updates). |
| Chromium of the end-to-end tests | the version of `@playwright/test`; each release needs its own build | `task e2e:install:browser`, into `~/.cache/ms-playwright/`; CI with the same task, only the headless shell and its system libraries | Follows `@playwright/test`. playwright-cli of the web workspace has its own Playwright version, so both builds can be in this directory. |
| GitHub Actions | commit SHA in `uses:`, with the version in a comment, in [`.github/workflows/`](../../.github/workflows/) | GitHub | Dependabot, once a month, see [Updates](#updates). By hand: replace the SHA and the comment with those of the new release tag, then let `actionlint` and CI run. |

### The Postgres image

The integration tests and the cluster run the same Postgres as the local stack. The tag is pinned in three places, because each reads it in a different way: `image:` of the `postgres` service in `compose.yaml`, `pgtest.Image` in Go, the only copy in Go code, and `image.tag` in the values of the Postgres chart. Each carries a comment that points to the others.

**Rule:** change the three together, in the same pull request. A new major version keeps its data in another directory and does not read the old one, so the Kind cluster is recreated, like the compose stack.

Nothing checks this automatically: the tag changes rarely and by hand, and if they drift apart the tests or the cluster only run on another Postgres version than the stack. A check in `task check` and CI would cost more than it saves.

### The Redis image

The integration tests run the same Redis as the local stack. The tag is pinned in two places, `image:` of the `redis` service in `compose.yaml` and `redistest.Image` in Go, the only copy in Go code; each carries a comment that points to the other.

**Rule:** change the two together, in the same pull request. Nothing checks this automatically, for the same reasons as for Postgres.

### The Keycloak image

The cluster runs the same Keycloak as the local stack. The tag is pinned in two places, `image:` of the `keycloak` service in `compose.yaml` and `image.tag` in the values of the Keycloak chart; each carries a comment that points to the other.

**Rule:** change the two together, in the same pull request. A new version migrates the existing database when it starts. Nothing checks this automatically, for the same reasons as for Postgres.

### The Envoy image

The cluster runs the same Envoy as the local stack, with the same configuration. The tag is pinned in two places, `image:` of the `envoy` service in `compose.yaml` and `image.tag` in the values of the Envoy chart; each carries a comment that points to the other.

**Rule:** change the two together, in the same pull request, and run `task compose:envoy:validate`, which checks the configuration with the compose image. Nothing checks automatically that the tags are equal, for the same reasons as for Postgres.

### The Kind node image

A node image is built for one kind release, and the release notes of kind list its images with their digests. kubectl supports a cluster at most one minor version away from its own; here both have the same minor version.

**Rule:** change the three together, in the same pull request: `kind` in `.tool-versions`, the default image of that release in `cluster.yaml`, and `kubectl` in `.tool-versions`, the latest patch of the minor version of the image. `task helm:check` validates the charts against the Kubernetes version of `kubectl`. Then run `task tools`, `task helm:check`, `task kind:down` and `task kind:up`.

## Versions pinned below the latest

A version pinned on purpose below the latest release gets a comment with the reason next to the pin, for example a `#` comment in `.tool-versions` or `compose.yaml`, or `//` in `go.mod`. Without such a comment, a pin is expected to be updated to the latest release.

`package.json` cannot hold a comment, so its pins are listed here:

- `@types/node` in `web/marketplace/package.json` stays on the major of [`web/.nvmrc`](../../web/.nvmrc), so the editor offers only the Node.js APIs the app runs on. `pnpm up --latest -r` moves it to the newest major; after it, run `pnpm --filter marketplace add -D "@types/node@$(cut -d. -f1 .nvmrc)"` in `web/`.
- `typescript` in `web/package.json` and `tests/e2e/package.json` stays on major 6, the one bundled with VS Code and the newest that `typescript-eslint` supports (its peer range), see ADR 0018. `pnpm up --latest -r` moves it to the newest major; after it, run `pnpm add -w -D typescript@6` in `web/` or `pnpm add -D typescript@6` in `tests/e2e/`. Move it to 7 when `typescript-eslint` supports it.

## Updates

Dependabot, configured in [`.github/dependabot.yml`](../../.github/dependabot.yml), automates two kinds of updates. Everything else is updated by hand, with the commands in the table above.

| Updated by Dependabot | When | Pull request title |
|---|---|---|
| GitHub Actions: every action in `.github/workflows/`, the SHA and its `# vX.Y.Z` comment | Once a month, all actions in one pull request; only releases at least 7 days old. No alerts and no security updates: GitHub raises them only for actions referenced by a version tag, and ours are pinned by SHA, so a vulnerable action is fixed by the monthly update or by hand | `chore(ci): bump the github-actions group …` |
| Go module dependencies of `platform`, `contracts`, `tools` and the services (each listed in `directories` of the `gomod` entry; a new service adds its own) | Only when a dependency has a known vulnerability (Dependabot security updates), one pull request per update | `chore(deps): bump <module> from <old> to <new> in /<dir>` |
| npm packages of the web workspace (`/web`) and of the end-to-end tests (`/tests/e2e`), including the indirect ones, which are only in `pnpm-lock.yaml` | As for Go modules: only for a known vulnerability | `chore(deps): bump <package> from <old> to <new> in /<dir>` |

Stays manual: version updates of Go modules and of npm packages, Node.js, pnpm, the Go toolchain, the tools in `.tool-versions`, the buf dependencies and the Docker images. Dependabot alerts still report a known vulnerability in any Go module or npm dependency of the dependency graph, not in the SHA-pinned actions; the alerts are under Security and quality → Dependabot.

A pull request from Dependabot:

- needs no issue: it is a harmless version bump, see [Work outside the roadmap](issue-tracker.md#work-outside-the-roadmap);
- is reviewed like any other: read the release notes of the updated dependency, wait for the required checks;
- is merged with squash as usual; the title already follows Conventional Commits.

If CI fails because the update needs code changes, close the pull request and make the update by hand, in a task of its own.

## Monitoring

Nothing has to be checked on a schedule: GitHub sends a notification for a new Dependabot alert and for a new Dependabot pull request. No notification means nothing needs attention. The pages below explain a notification, or confirm that all is well.

Alert notifications are a setting of the GitHub account, not of the repository: avatar → Settings → Notifications → Dependabot alerts, "On GitHub" and/or "Email". Pull requests from Dependabot are notified like any other pull request.

| Page | Shows | Healthy | On a problem |
|---|---|---|---|
| Security and quality → Dependabot | Open alerts: a known vulnerability in a Go module or npm dependency, with the affected manifest, the severity and the patched version | 0 open. GitHub dismisses some alerts for development dependencies by itself; they are under the closed ones | An alert links to the Dependabot pull request with the fix. An alert without a pull request says why, for example no patched version yet, or Dependabot could not build the update: update by hand with the commands of [Pinned in the repository](#pinned-in-the-repository), or wait for a patched version. |
| Pull requests, filter `is:pr is:open author:app/dependabot` | Updates that Dependabot proposes | No pull request left open | Green checks: read the release notes and squash merge. Failing `ci`: see [Updates](#updates). |
| Insights → Dependency graph → Dependabot | Whether Dependabot itself works: one row per configured version update; the `github-actions` row is labelled `.github/workflows/ci.yml`; "Recent update jobs" on the row opens its last runs | Recent jobs with a green check; "No PRs affected" means that there was nothing to update | A red job: "view logs", the cause is at the end, for example an error in `.github/dependabot.yml` or a registry that cannot be reached. After a fix, "Check for updates" on the row (shown once "Recent update jobs" is open) runs the check now, without waiting for the schedule. |
| Actions → Dependabot Updates, Dependency Graph | The same Dependabot runs, and the update of the dependency graph after a change to a `go.mod` file. GitHub manages these workflows: they have no file in the repository and cannot be removed | Green runs | Look at them only when one fails; the logs are the same as on the Dependabot page. |

### When Dependabot runs

- **Version updates** (a newer release, no vulnerability) follow `schedule` in `.github/dependabot.yml`. Only `github-actions` has them; for `gomod` and `npm`, `open-pull-requests-limit: 0` turns them off.
- **Alerts and security updates** do not follow `schedule`, and `open-pull-requests-limit` does not limit them. GitHub creates an alert, and a security update pull request when a patched version exists, as soon as it finds a vulnerable version: when the GitHub Advisory Database gets a new advisory, or when a push to `main` brings in a vulnerable version. For `gomod` and `npm`, the configuration only sets the title prefix and the labels of these pull requests.
- **GitHub Actions** get neither: alerts exist only for actions referenced by a version tag, and the actions here are pinned by commit SHA. A vulnerable action is replaced by the next monthly version update, or by hand without waiting for it.
