// ESLint flat config of the end-to-end tests. The Playwright rules report,
// among others, a fixed sleep and an assertion without `await`; those that
// only warn fail the check too, because it runs with --max-warnings=0.
// Formatting is left to Prettier, so eslint-config-prettier comes last. The
// rules for the comments that switch off the type check are those of ADR 0018.
import js from "@eslint/js";
import prettier from "eslint-config-prettier/flat";
import playwright from "eslint-plugin-playwright";
import tseslint from "typescript-eslint";

const config = [
  {
    ignores: ["playwright-report/", "test-results/"],
  },
  js.configs.recommended,
  {
    files: ["**/*.js"],
    ...playwright.configs["flat/recommended"],
  },
  {
    // By default the rule checks only assertions and steps. The option adds the
    // actions of Playwright, such as click and fill.
    files: ["**/*.js"],
    rules: {
      "playwright/missing-playwright-await": [
        "error",
        { includePageLocatorMethods: true },
      ],
    },
  },
  {
    files: ["**/*.{js,mjs}"],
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
  prettier,
];

export default config;
