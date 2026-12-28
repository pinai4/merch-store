import { defineConfig, devices } from "@playwright/test";

// The scenarios run against a system that is already deployed (README.md);
// Playwright starts nothing.
export default defineConfig({
  testDir: ".",
  outputDir: "test-results",
  forbidOnly: true,
  // A test that passes only on the second try hides a defect.
  retries: 0,
  reporter: [
    ["list"],
    ["html", { outputFolder: "playwright-report", open: "never" }],
  ],
  use: {
    baseURL: "http://merch.localhost:8080",
    trace: "retain-on-failure",
    screenshot: "only-on-failure",
  },
  projects: [{ name: "chromium", use: { ...devices["Desktop Chrome"] } }],
});
