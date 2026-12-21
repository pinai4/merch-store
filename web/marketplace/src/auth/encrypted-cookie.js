import "server-only";
import { base64url, EncryptJWT, jwtDecrypt } from "jose";

import { getEnv, isLocalhost } from "@/config/env";

const key = () => base64url.decode(getEnv().SESSION_KEY);

/**
 * Encrypts data into a JWE for a cookie.
 *
 * @param {Record<string, unknown>} data
 * @param {string} purpose What the cookie is for. {@link decrypt} accepts the
 *   value only for the same purpose, so one cookie cannot stand in for another.
 * @param {number} expiresAt Unix time in seconds after which the value is invalid.
 * @returns {Promise<string>}
 */
export function encrypt(data, purpose, expiresAt) {
  return new EncryptJWT({ data })
    .setProtectedHeader({ alg: "dir", enc: "A256GCM" })
    .setAudience(purpose)
    .setExpirationTime(expiresAt)
    .encrypt(key());
}

/**
 * Decrypts a value made by {@link encrypt}.
 *
 * @param {string} value
 * @param {string} purpose
 * @returns {Promise<unknown>} The data, or `undefined` when the value was
 *   changed, has expired, or was made with another key or for another purpose.
 */
export async function decrypt(value, purpose) {
  try {
    const { payload } = await jwtDecrypt(value, key(), {
      audience: purpose,
      requiredClaims: ["exp"],
      keyManagementAlgorithms: ["dir"],
      contentEncryptionAlgorithms: ["A256GCM"],
    });
    return payload.data;
  } catch {
    return undefined;
  }
}

/**
 * Attributes of every auth cookie: unreadable for browser JavaScript, and sent
 * over HTTPS only, except on localhost.
 */
export function cookieAttributes() {
  return {
    httpOnly: true,
    sameSite: /** @type {const} */ ("lax"),
    secure: !isLocalhost(getEnv().APP_URL),
  };
}
