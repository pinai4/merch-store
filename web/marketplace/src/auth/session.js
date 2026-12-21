import "server-only";
import { cookies } from "next/headers";
import { cache } from "react";

import { readSession } from "./session-store";

/**
 * Returns the session of the current user, or `undefined` for a guest. For
 * Server Components and route handlers; the cookies are decrypted once per
 * page render.
 *
 * The proxy (src/proxy.js) refreshes the access token before the render. A
 * session whose access token has expired all the same, because Keycloak could
 * not be reached, counts as a guest for this request; the next request tries
 * the refresh again.
 *
 * @returns {Promise<import("./session-store").Session | undefined>}
 */
export const getSession = cache(async () => {
  const session = await readSession(await cookies());
  const now = Math.floor(Date.now() / 1000);
  return session && session.accessTokenExpiresAt > now ? session : undefined;
});

/**
 * Returns the access token of the current user for calls to the API, or
 * `undefined` for a guest.
 *
 * @returns {Promise<string | undefined>}
 */
export async function getAccessToken() {
  return (await getSession())?.accessToken;
}
