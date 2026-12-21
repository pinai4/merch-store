import "server-only";
import * as client from "openid-client";

import { getEnv } from "@/config/env";

import { CALLBACK_PATH } from "./paths";

/** @typedef {import("./login-flow-store").LoginFlow} LoginFlow */
/** @typedef {import("./session-store").Session} Session */

/** @type {Promise<client.Configuration> | undefined} */
let configuration;

/**
 * Reads the discovery document of the realm on the first call and keeps it. A
 * failure is not kept, so the next login tries again.
 */
function getConfiguration() {
  configuration ??= discover().catch((error) => {
    configuration = undefined;
    throw error;
  });
  return configuration;
}

function discover() {
  const { AUTH_ISSUER_URL, AUTH_CLIENT_ID, AUTH_CLIENT_SECRET } = getEnv();
  const issuer = new URL(AUTH_ISSUER_URL);
  return client.discovery(
    issuer,
    AUTH_CLIENT_ID,
    AUTH_CLIENT_SECRET,
    undefined,
    // The env config allows an http issuer only on localhost.
    issuer.protocol === "http:"
      ? { execute: [client.allowInsecureRequests] }
      : undefined,
  );
}

/**
 * Prepares a login: the Keycloak URL to send the browser to, and the values to
 * check when it comes back.
 *
 * @returns {Promise<{ url: URL, flow: LoginFlow }>}
 */
export async function startLogin() {
  const config = await getConfiguration();
  const flow = {
    state: client.randomState(),
    nonce: client.randomNonce(),
    codeVerifier: client.randomPKCECodeVerifier(),
  };
  const url = client.buildAuthorizationUrl(config, {
    redirect_uri: new URL(CALLBACK_PATH, getEnv().APP_URL).href,
    scope: "openid profile",
    state: flow.state,
    nonce: flow.nonce,
    code_challenge: await client.calculatePKCECodeChallenge(flow.codeVerifier),
    code_challenge_method: "S256",
  });
  return { url, flow };
}

/**
 * Exchanges the authorization code of the callback for the tokens.
 *
 * @param {string} search Query string of the callback request.
 * @param {LoginFlow} flow Values returned by {@link startLogin} for this login.
 * @returns {Promise<Session>}
 * @throws {Error} When Keycloak reports an error or a check fails.
 */
export async function finishLogin(search, flow) {
  const config = await getConfiguration();
  // The request reaches Next.js through Envoy, so its own URL may have another
  // origin than the registered redirect URI, which Keycloak compares.
  const currentUrl = new URL(CALLBACK_PATH, getEnv().APP_URL);
  currentUrl.search = search;

  const tokens = await client.authorizationCodeGrant(config, currentUrl, {
    expectedState: flow.state,
    expectedNonce: flow.nonce,
    pkceCodeVerifier: flow.codeVerifier,
    idTokenExpected: true,
  });
  const claims = tokens.claims();
  const { access_token, refresh_token, id_token, expires_in } = tokens;
  // Keycloak extension: the lifetime of the refresh token.
  const refreshExpiresIn = tokens.refresh_expires_in;
  if (
    !claims ||
    !refresh_token ||
    !id_token ||
    expires_in === undefined ||
    typeof refreshExpiresIn !== "number"
  ) {
    throw new Error("The token response is incomplete");
  }

  const now = Math.floor(Date.now() / 1000);
  return {
    accessToken: access_token,
    refreshToken: refresh_token,
    idToken: id_token,
    accessTokenExpiresAt: now + expires_in,
    refreshTokenExpiresAt: now + refreshExpiresIn,
    user: { sub: claims.sub, name: displayName(claims) },
  };
}

/** @param {client.IDToken} claims */
function displayName(claims) {
  for (const name of [claims.name, claims.preferred_username]) {
    if (typeof name === "string" && name.trim()) {
      return name;
    }
  }
  return claims.sub;
}

/**
 * Builds the Keycloak URL that ends the Keycloak session and returns the
 * browser to the home page.
 *
 * @param {string | undefined} idToken Tells Keycloak whose session to end;
 *   without it Keycloak asks the user to confirm.
 * @returns {Promise<URL>}
 */
export async function buildLogoutUrl(idToken) {
  const config = await getConfiguration();
  return client.buildEndSessionUrl(config, {
    post_logout_redirect_uri: new URL("/", getEnv().APP_URL).href,
    ...(idToken ? { id_token_hint: idToken } : {}),
  });
}

/**
 * Logs a failed login or logout: the message and the codes that name the
 * reason, such as `invalid_client` of Keycloak or `ECONNREFUSED` of the
 * network. The rest of an openid-client error stays out of the log, because
 * its `cause` may carry tokens and request parameters.
 *
 * @param {string} message
 * @param {unknown} error
 */
export function logAuthError(message, error) {
  if (!(error instanceof Error)) {
    console.error(`${message}: unknown error`);
    return;
  }
  const codes = [
    stringField(error, "code"),
    stringField(error, "error"),
    stringField(error.cause, "code"),
  ].filter(Boolean);
  const details = codes.length > 0 ? ` (${codes.join(", ")})` : "";
  console.error(`${message}: ${error.message}${details}`);
}

/**
 * @param {unknown} value
 * @param {string} name
 * @returns {string | undefined} The field, when `value` is an object that has it as a string.
 */
function stringField(value, name) {
  if (typeof value !== "object" || value === null) {
    return undefined;
  }
  const field = /** @type {Record<string, unknown>} */ (value)[name];
  return typeof field === "string" ? field : undefined;
}
