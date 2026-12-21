import "server-only";
import { z } from "zod";

/**
 * Configuration of the app, read from environment variables.
 *
 * @typedef {object} Env
 * @property {string} APP_URL Public origin of the app, as the browser reaches it.
 * @property {string} API_URL Origin of the external API.
 * @property {string} AUTH_ISSUER_URL Issuer of the Keycloak realm.
 * @property {string} AUTH_CLIENT_ID Client of the app in the realm.
 * @property {string} AUTH_CLIENT_SECRET Secret of the client.
 * @property {string} SESSION_KEY Key that encrypts the auth cookies: 32 bytes, base64url.
 */

/**
 * Whether the URL points to this machine. Browsers treat these hosts as a
 * secure context, so login works on them over plain HTTP.
 *
 * @param {string} url
 * @returns {boolean}
 */
export function isLocalhost(url) {
  const { hostname } = new URL(url);
  return hostname === "localhost" || hostname.endsWith(".localhost");
}

// Tokens and session cookies pass through these URLs.
const httpsOrLocalhost = z
  .url({ protocol: /^https?$/, abort: true })
  .refine((url) => url.startsWith("https:") || isLocalhost(url), {
    message: "must use https outside localhost",
  });

const schema = z.object({
  APP_URL: httpsOrLocalhost,
  API_URL: z.url({ protocol: /^https?$/ }),
  AUTH_ISSUER_URL: httpsOrLocalhost,
  AUTH_CLIENT_ID: z.string().min(1),
  AUTH_CLIENT_SECRET: z.string().min(1),
  // 32 bytes are 43 base64url characters without padding.
  SESSION_KEY: z.string().regex(/^[A-Za-z0-9_-]{43}$/, {
    message: "must be 32 bytes in base64url without padding",
  }),
});

/**
 * Validates the environment and returns the configuration.
 *
 * @param {Record<string, string | undefined>} source Environment variables, usually `process.env`.
 * @returns {Env}
 * @throws {Error} When a variable is missing or invalid; the message names every such variable.
 */
export function parseEnv(source) {
  const result = schema.safeParse(source);
  if (result.success) {
    return Object.freeze(result.data);
  }
  const problems = result.error.issues.map((issue) => {
    const name = issue.path.join(".");
    return source[name] === undefined || source[name] === ""
      ? `${name} is not set`
      : `${name}: ${issue.message}`;
  });
  throw new Error(
    `Invalid environment: ${problems.join("; ")}. See .env.example.`,
  );
}

/** @type {Env | undefined} */
let cached;

/**
 * Returns the configuration of the app, validated on the first call.
 * src/instrumentation.js calls it at startup, so an invalid environment stops
 * the server before it serves a request.
 *
 * @returns {Env}
 */
export function getEnv() {
  cached ??= parseEnv(process.env);
  return cached;
}
