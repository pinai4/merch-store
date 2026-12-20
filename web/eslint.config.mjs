// ESLint flat config of the web workspace (ADR 0017). The core rules of
// eslint:recommended come first, so the configs after them (Next.js,
// jsx-a11y, Prettier) override them where they disagree. Formatting is left
// to Prettier: eslint-config-prettier comes last and turns off the rules that
// would conflict with it. The rules for the comments that switch off the type
// check are those of ADR 0018.
import { createRequire } from "node:module";

import js from "@eslint/js";
import nextVitals from "eslint-config-next/core-web-vitals";
import prettier from "eslint-config-prettier/flat";
import jsxA11y from "eslint-plugin-jsx-a11y";
import tseslint from "typescript-eslint";

// React is a dependency of the apps, not of the workspace root, so
// eslint-plugin-react cannot detect its version from here.
const reactVersion = createRequire(
  new URL("./marketplace/package.json", import.meta.url),
)("react/package.json").version;

const config = [
  {
    ignores: ["**/.next/", "**/out/", "**/coverage/"],
  },
  js.configs.recommended,
  ...nextVitals,
  {
    // eslint-config-next registers jsx-a11y with a few of its rules; the
    // strict set checks the rest.
    files: ["**/*.{js,jsx,mjs}"],
    rules: jsxA11y.flatConfigs.strict.rules,
  },
  {
    // eslint-config-next registers the typescript-eslint plugin for .ts files
    // only. ban-ts-comment reads comments and needs no type information, so it
    // runs with the default JavaScript parser.
    files: ["**/*.{js,jsx,mjs}"],
    plugins: { "@typescript-eslint": tseslint.plugin },
    rules: {
      "@typescript-eslint/ban-ts-comment": [
        "error",
        {
          "ts-expect-error": "allow-with-description",
          "ts-ignore": true,
          "ts-nocheck": true,
          "ts-check": false,
        },
      ],
    },
  },
  {
    settings: {
      react: { version: reactVersion },
      // The Next.js apps of the workspace, for the rules of @next/next.
      next: { rootDir: ["marketplace/"] },
    },
  },
  prettier,
];

export default config;
