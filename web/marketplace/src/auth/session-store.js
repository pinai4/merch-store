import "server-only";
import { z } from "zod";

import { cookieAttributes, decrypt, encrypt } from "./encrypted-cookie";

// The only module that reads and writes the session cookies (ADR 0017, 0019).
// The encrypted session is cut into numbered cookies, because a browser drops
// a cookie over 4096 bytes. The encryption authenticates the whole value, so a
// missing, foreign or outdated part makes the session unreadable, never wrong.

const NAME = "merch_session";
const PURPOSE = "session";

/** Characters per cookie; the rest of the 4096 bytes is for name and attributes. */
const PART_SIZE = 3800;

/**
 * Limit on the number of cookies. They are sent with every request, and Node.js
 * accepts 16 KB of request headers by default.
 */
const MAX_PARTS = 3;

const schema = z.object({
  accessToken: z.string(),
  refreshToken: z.string(),
  idToken: z.string(),
  /** Unix time in seconds. */
  accessTokenExpiresAt: z.number(),
  /** Unix time in seconds; the session ends with the refresh token. */
  refreshTokenExpiresAt: z.number(),
  user: z.object({ sub: z.string(), name: z.string() }),
});

/**
 * Session of a logged-in user. It holds tokens: do not pass it to a client
 * component.
 *
 * @typedef {z.infer<typeof schema>} Session
 */

/**
 * Cookies that carry the session between the browser and the server:
 * `await cookies()` of next/headers in Server Components and route handlers,
 * `request.cookies` and `response.cookies` in the proxy.
 *
 * @typedef {object} SessionCookies
 * @property {(name: string) => { value: string } | undefined} get
 * @property {(name: string, value: string, options?: object) => unknown} set
 * @property {(name: string) => unknown} delete
 */

/** @param {number} index */
const partName = (index) => `${NAME}.${index}`;

/**
 * Reads the session from the cookies of the request.
 *
 * @param {Pick<SessionCookies, "get">} cookies
 * @returns {Promise<Session | undefined>} `undefined` when there is no valid session.
 */
export async function readSession(cookies) {
  let value = "";
  for (let index = 0; index < MAX_PARTS; index++) {
    const part = cookies.get(partName(index))?.value;
    if (!part) {
      break;
    }
    value += part;
  }
  if (!value) {
    return undefined;
  }
  return schema.safeParse(await decrypt(value, PURPOSE)).data;
}

/**
 * Writes the session to the cookies of the response. Server Components cannot
 * set cookies: call it in a route handler, a server function or the proxy.
 *
 * @param {Session} session
 * @param {SessionCookies} cookies
 * @throws {Error} When the session does not fit into the allowed cookies.
 */
export async function writeSession(session, cookies) {
  const value = await encrypt(session, PURPOSE, session.refreshTokenExpiresAt);
  const count = Math.ceil(value.length / PART_SIZE);
  if (count > MAX_PARTS) {
    throw new Error(
      `The session needs ${count} cookies, more than the limit of ${MAX_PARTS}`,
    );
  }
  const expires = new Date(session.refreshTokenExpiresAt * 1000);
  for (let index = 0; index < MAX_PARTS; index++) {
    const part = value.slice(index * PART_SIZE, (index + 1) * PART_SIZE);
    if (part) {
      cookies.set(partName(index), part, { ...cookieAttributes(), expires });
    } else {
      // Left over from a longer session.
      cookies.delete(partName(index));
    }
  }
}

/**
 * Removes the session from the cookies of the response. Server Components
 * cannot set cookies: call it in a route handler, a server function or the
 * proxy.
 *
 * @param {SessionCookies} cookies
 */
export async function clearSession(cookies) {
  for (let index = 0; index < MAX_PARTS; index++) {
    cookies.delete(partName(index));
  }
}
