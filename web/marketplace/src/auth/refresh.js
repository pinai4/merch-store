import "server-only";

import { isRefusedByKeycloak, logAuthError, refreshTokens } from "./oidc";

/** @typedef {import("./session-store").Session} Session */

/**
 * Seconds before its expiry at which the access token is refreshed, so that it
 * does not expire while a page is rendered and calls the API.
 */
export const REFRESH_MARGIN = 30;

/**
 * Result of {@link ensureFreshSession}:
 * - `fresh`: the access token is valid long enough; nothing to save.
 * - `refreshed`: new tokens; save the session.
 * - `refused`: Keycloak refused the refresh token, for example because the
 *   Keycloak session ended; remove the session.
 * - `unavailable`: Keycloak could not be asked; keep the session as it is and
 *   try again with the next request.
 *
 * @typedef {{ status: "fresh", session: Session }
 *   | { status: "refreshed", session: Session }
 *   | { status: "refused" }
 *   | { status: "unavailable", session: Session }} FreshSession
 */

/**
 * Refreshes that are running, by refresh token. Requests of one browser often
 * come together, for example a page and its prefetches; they share one call to
 * Keycloak. Only within this process (ADR 0017).
 *
 * @type {Map<string, Promise<FreshSession>>}
 */
const running = new Map();

/**
 * Refreshes the access token of the session when it expires within
 * {@link REFRESH_MARGIN}.
 *
 * @param {Session} session
 * @returns {Promise<FreshSession>}
 */
export function ensureFreshSession(session) {
  const now = Math.floor(Date.now() / 1000);
  if (session.accessTokenExpiresAt - now > REFRESH_MARGIN) {
    return Promise.resolve({ status: "fresh", session });
  }
  let refresh = running.get(session.refreshToken);
  if (!refresh) {
    refresh = refreshOnce(session).finally(() => {
      running.delete(session.refreshToken);
    });
    running.set(session.refreshToken, refresh);
  }
  return refresh;
}

/**
 * @param {Session} session
 * @returns {Promise<FreshSession>}
 */
async function refreshOnce(session) {
  try {
    return { status: "refreshed", session: await refreshTokens(session) };
  } catch (error) {
    if (isRefusedByKeycloak(error)) {
      logAuthError("The session ended: Keycloak refused the refresh", error);
      return { status: "refused" };
    }
    logAuthError("The access token could not be refreshed", error);
    return { status: "unavailable", session };
  }
}
