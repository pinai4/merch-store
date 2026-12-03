---
paths:
  - "**/*.go"
  - "**/go.mod"
---

# Go

Project rules that the linters in `.golangci.yml` do not enforce.

- **Go version.** Use language and library features up to Go 1.27. `modernize` reports outdated idioms.
- **Generics.** Prefer concrete types. Use generics only when the caller chooses the type and the alternative is type assertions or duplicated code (e.g. `config.Load[T]`). No speculative generic helpers. `any` only at real boundaries (encoding, reflection-based libraries).
- **Dependencies.** Add a new third-party module only when the issue names it, or after asking the user.
- **Errors.** Wrap with context: `fmt.Errorf("load config: %w", err)`. Messages are lowercase, without "failed to". Combine several errors with `errors.Join`.
- **Context and state.** `context.Context` is the first parameter and is never stored in a struct. No package-level state and no `init()`; pass dependencies explicitly.
- **Docs.** The package comment lives in `doc.go`. Every exported identifier has a doc comment.
- **Tests.** Test levels are defined in [§12 of the architecture](../../docs/architecture/README.md#12-development-process). The test file is named after the source file (`load.go` → `load_test.go`). Use `require` for preconditions and `assert` for checks. Use `t.Context()` instead of `context.Background()`. Table-driven tests start at three cases. An integration test goes to `<module>/tests/<package>/` and starts with `//go:build integration`.
- **Generated code.** Do not edit `shared/gen/` by hand; regenerate it with `task shared:proto:gen`.
- **Modules and checks.** Add a new module to `go.work`. After a dependency change, run `go mod tidy` in that module. Check with `task lint` and `task test`, and with `task test:integration` after a change to integration tests or the code they cover; for one module, `task test MODULES=<dir>`.
