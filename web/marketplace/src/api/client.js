import "server-only";
import { createApiClient } from "@merch-store/api-client";

import { getAccessToken } from "@/auth/session";
import { getEnv } from "@/config/env";

/** @type {ReturnType<typeof createApiClient> | undefined} */
let client;

/**
 * Returns the client of the external API behind Envoy, created on the first
 * call. Requests for a logged-in user carry the access token of the session;
 * requests for a guest carry none, so they reach only the public routes.
 */
export function getApiClient() {
  client ??= createApiClient({ baseUrl: getEnv().API_URL, getAccessToken });
  return client;
}
