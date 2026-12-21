import { fileURLToPath } from "node:url";

import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";

export default defineConfig({
  plugins: [react()],
  resolve: {
    alias: { "@": fileURLToPath(new URL("./src", import.meta.url)) },
  },
  test: {
    environment: "jsdom",
    setupFiles: ["./vitest.setup.js"],
    // Read by getEnv(); no test connects to these hosts.
    env: {
      APP_URL: "http://merch.localhost:8080",
      API_URL: "http://api.merch.localhost:8080",
      AUTH_ISSUER_URL: "http://auth.merch.localhost:8080/realms/merch",
      AUTH_CLIENT_ID: "marketplace",
      AUTH_CLIENT_SECRET: "test-secret",
      SESSION_KEY: "dGVzdC1vbmx5LXNlc3Npb24ta2V5LTMyLWJ5dGVzISE",
    },
  },
});
