# @merch-store/ui

Shared UI package of the web apps: Tailwind CSS v4, the theme tokens and the [shadcn/ui](https://ui.shadcn.com) components (style `new-york`, built on Radix UI) in JavaScript. The components are copied in by the shadcn CLI and are owned and edited as our code (ADR 0017).

## Contents

| Path                        | What                                                                                                                                        |
| --------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------- |
| `src/styles/globals.css`    | Tailwind, theme tokens as CSS variables, base styles. Exported as `@merch-store/ui/globals.css`; an app imports it once in its root layout. |
| `src/components/<name>.jsx` | One file per component. Exported as `@merch-store/ui/components/<name>`.                                                                    |
| `components.json`           | shadcn CLI configuration of the package.                                                                                                    |

Class names are merged with `cn` from the [`cn`](https://github.com/shadcn-ui/cn) package, which the CLI writes into the components.

## Use a component

Import each component by its path; there is no barrel file, so a page bundles only the components it imports:

```jsx
import { Button } from "@merch-store/ui/components/button";
import { Card, CardContent } from "@merch-store/ui/components/card";
```

## Add a component

Run the CLI from the app, in `web/marketplace`. It reads the app's `components.json`, writes the component into this package and adds its npm dependencies here:

```sh
cd web/marketplace
pnpm exec shadcn add <component>
```

`pnpm exec` runs the CLI version pinned in `web/pnpm-lock.yaml`, not `@latest`. After it:

1. Run `task web:fmt`: the CLI writes code without the Prettier style.
2. Add a JSDoc type for the props of each exported component. In JavaScript mode the CLI strips the TypeScript types, and `checkJs` then reports the inferred ones as errors (a string where a variant is expected, `className` required). Use the element's props, and the `cva` variants where the component has them:

   ```js
   /** @param {React.ComponentProps<"div">} props */
   function Card({ className, ...props }) {
   ```

   See `src/components/button.jsx` for a component with variants and `asChild`.

3. Review the new file and the added dependencies, then `task web:lint`, `task web:test` and `task web:build`.

The CLI writes `.jsx`, because `components.json` sets `"tsx": false`. A component is updated by running `add` again with `--overwrite`; review the diff, because it replaces our edits.

A new app adds its own `components.json` (copy the marketplace one) and a `@source` line for its sources in `src/styles/globals.css`.
