import "server-only";
import createClient from "openapi-fetch";

/**
 * @typedef {import("./schema").paths} Paths
 * @typedef {import("openapi-fetch").Client<Paths>} ApiClient
 */

/**
 * Options of {@link createApiClient}.
 *
 * @typedef {object} ApiClientOptions
 * @property {string} baseUrl Origin of the external API, from the app configuration (`API_URL`).
 * @property {() => Promise<string | undefined>} [getAccessToken]
 *   Returns the access token of the current user, or `undefined` for a guest.
 *   It is called before every request; without it, requests carry no token.
 */

/**
 * Creates a client of the external API, typed from the OpenAPI spec. It runs
 * only on the Next.js server: the access token must not reach the browser.
 *
 * @param {ApiClientOptions} options
 * @returns {ApiClient}
 */
export function createApiClient({ baseUrl, getAccessToken }) {
  const client = createClient({ baseUrl });
  if (getAccessToken) {
    client.use({
      async onRequest({ request }) {
        const token = await getAccessToken();
        if (token) {
          request.headers.set("Authorization", `Bearer ${token}`);
        }
        return request;
      },
    });
  }
  return client;
}
