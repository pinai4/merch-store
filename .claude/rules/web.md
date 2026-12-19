---
paths:
  - "web/**/*.js"
  - "web/**/*.jsx"
  - "web/**/*.mjs"
  - "web/**/package.json"
---

# Web

Project rules for the web workspace that ESLint and Prettier do not enforce. The stack and the reasons are in ADR 0017.

- **Next.js version.** The installed Next.js is newer than your training data. Before using a Next.js API or file convention, read its guide in `web/marketplace/node_modules/next/dist/docs/`.
- **JavaScript, ready for TypeScript.** Components in `.jsx`, other code in `.js`, configuration in `.mjs`; ESM only; no PropTypes. JSDoc types on module boundaries: exported functions of `web/packages/*`, the env config, the API client wrapper. The editor checks the types with `checkJs` (`jsconfig.json`); fix a type error it reports like a lint error. Import app code through the `@/` alias (`src/`).
- **Server first.** Components are Server Components; add `"use client"` only to the leaf component that needs the browser. A module that reads configuration, secrets or tokens starts with `import "server-only"`.
- **Configuration.** Read environment variables only through `getEnv()` of `@/config/env`, never `process.env` elsewhere. A new variable goes into the zod schema, its JSDoc typedef and `.env.example` in the same change.
- **Dependencies.** Add a package only when the issue names it, or after asking the user. Add it with `pnpm --filter <package> add` in `web/` and commit `pnpm-lock.yaml`. Prefer tools with native TypeScript support.
- **Tests.** Vitest and React Testing Library, next to the source: `page.jsx` → `page.test.jsx`. Query by role, label or text, not by test id. Keep the logic of async Server Components in plain functions and test those.
- **Checks.** `task web:lint`, `task web:test` and `task web:build`.
