# 0018. The JavaScript type check runs in `task check` and CI

Status: accepted. Amends [0017](0017-frontend-stack.md).

## Context

ADR 0017 keeps the web apps in JavaScript with JSDoc types on module boundaries and `checkJs` in `jsconfig.json`, and uses `checkJs` in the editor only, not in CI. A type error is then underlined in the editor but passes every check: ESLint does not check types, and Next.js type-checks a build only when the app has a `tsconfig.json`, which the project does not have.

The generated API client (`@merch-store/api-client`) makes the types matter beyond the module boundaries: the path of a request, its parameters and the fields of its response are typed by `schema.d.ts`. A call to a path that is not in the spec, a wrong parameter or an `int64` field used as a number reaches `main` unnoticed and fails only at runtime.

TypeScript has escape hatches that switch the check off for a line, a file or a value. A check that anyone can switch off silently is weak, so their use needs rules.

## Decision

- **The type check is a required check.** `task web:typecheck` runs `tsc --noEmit -p <dir>/jsconfig.json` for every `jsconfig.json` of the web workspace; `task check` and the CI `web` job run it. The options stay those of 0017: `checkJs` and `strict`, with `noImplicitAny: false`, so code without JSDoc is not an error.
- **TypeScript is a devDependency of the workspace root**, so the check does not depend on the copy that `@merch-store/api-client` needs for `openapi-typescript`. The major is 6, the one bundled with VS Code, so the editor and the check report the same errors.
- **Escape hatches.**
  - `// @ts-expect-error` is allowed with a description that gives the reason, on the same line. It fails the check when the line has no error any more, so it cannot outlive its reason.
  - `// @ts-ignore` and `// @ts-nocheck` are not used. `// @ts-check` is allowed but redundant.
  - `any`, written as `{any}` or `{*}` in JSDoc, is not used; a value of unknown type is `{unknown}` and is narrowed before use.
- **Enforcement.** ESLint enforces the comment rules with `@typescript-eslint/ban-ts-comment` on the JavaScript files (`ts-expect-error: allow-with-description`, `ts-ignore` and `ts-nocheck` banned), so a violation fails `task web:lint`. No installed ESLint plugin checks the types in JSDoc, so review enforces the rule on `any`.
- **Tests are checked like the other code.** A test that passes a value of the wrong type on purpose, for example to test runtime validation, marks the line with `// @ts-expect-error` and the reason.

## Alternatives

- **Editor only (0017).** Free, but a type error passes CI, and the generated types of the API client protect only those who look at the editor.
- **Exclude the tests from the check.** Tests are where wrong types are passed on purpose, but they also call the module boundaries the most; `@ts-expect-error` keeps the deliberate cases visible and checked.
- **TypeScript 5.** The version that `openapi-typescript` needs, but the editor would check with 6 and report different errors. **TypeScript 7** (the native compiler) is the latest release, but `typescript-eslint` does not support it yet and VS Code does not bundle it.
- **`eslint-plugin-jsdoc` to ban `any`.** It would enforce the last rule with lint, at the cost of one more dependency for one rule. It is the next step if review lets `any` through.

## Consequences

- A type error fails `task check` and CI; `task web:typecheck` reports it with the location, like the editor.
- A new app or package with a `jsconfig.json` is checked without changing the task.
- The root TypeScript is pinned to 6 below the latest release while `typescript-eslint` does not support 7 (docs/process/dependencies.md, "Versions pinned below the latest").
- **Revisit** when the escape hatches keep growing: more `@ts-expect-error` lines, or `any` found in review. That is the signal to add JSDoc where it is missing, to enforce `any` with a lint rule, or to move to TypeScript (0017).
