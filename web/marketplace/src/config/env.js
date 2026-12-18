import "server-only";
import { z } from "zod";

/**
 * Configuration of the app, read from environment variables.
 *
 * @typedef {object} Env
 * @property {string} APP_URL Public origin of the app, as the browser reaches it.
 * @property {string} API_URL Origin of the external API.
 */

const schema = z.object({
  APP_URL: z.url({ protocol: /^https?$/ }),
  API_URL: z.url({ protocol: /^https?$/ }),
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
