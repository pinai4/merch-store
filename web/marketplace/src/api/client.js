import "server-only";
import { createApiClient } from "@merch-store/api-client";

import { getEnv } from "@/config/env";

/** @type {ReturnType<typeof createApiClient> | undefined} */
let client;

/**
 * Returns the client of the external API behind Envoy, created on the first
 * call. Requests carry no access token, so only public routes can be called.
 */
export function getApiClient() {
  client ??= createApiClient({ baseUrl: getEnv().API_URL });
  return client;
}
