# Merch Store

Go microservices monorepo with a Next.js frontend. Design is in docs/architecture/README.md — read it before any change that touches service boundaries, contracts, messaging, or deployment.

## Rules

- Frontend is JavaScript only, kept ready for a later move to TypeScript (ADR 0017). Do not add TypeScript sources or `tsconfig`; the only `.d.ts` files are generated from the OpenAPI spec.
- A service imports only `contracts` and `platform`, never another service. `platform` does not import `contracts`.
- Before writing code in a Go service, read docs/architecture/service-template.md.
- Code, comments, commit messages and docs are in English.
- Docs and comments describe the current state. Steps to move an existing setup to a change (add a variable to `.env`, run a reset once) go into the PR description, not into the docs.
- An architectural change updates docs/architecture/README.md in the same PR. A significant decision gets a new ADR in docs/architecture/adr/; accepted ADRs are not edited, they are superseded.

## Agent skills

### Issue tracker

Issues are tracked in this repo's GitHub Issues (via the `gh` CLI). See `docs/process/issue-tracker.md`.

When working on an issue, follow "Working on a task" in `docs/process/issue-tracker.md`.
