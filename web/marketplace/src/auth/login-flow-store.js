import "server-only";
import { cookies } from "next/headers";
import { z } from "zod";

import { cookieAttributes, decrypt, encrypt } from "./encrypted-cookie";
import { CALLBACK_PATH } from "./paths";

const NAME = "merch_login";
const PURPOSE = "login";

/** Time to complete the login form of Keycloak, in seconds. */
const LIFETIME = 10 * 60;

const schema = z.object({
  state: z.string(),
  nonce: z.string(),
  codeVerifier: z.string(),
});

/**
 * Values that tie the callback to the login started in this browser.
 *
 * @typedef {z.infer<typeof schema>} LoginFlow
 */

/**
 * Remembers a started login in a short-lived cookie, sent only to the callback.
 *
 * @param {LoginFlow} flow
 */
export async function saveLoginFlow(flow) {
  const expiresAt = Math.floor(Date.now() / 1000) + LIFETIME;
  const store = await cookies();
  store.set(NAME, await encrypt(flow, PURPOSE, expiresAt), {
    ...cookieAttributes(),
    path: CALLBACK_PATH,
    maxAge: LIFETIME,
  });
}

/**
 * Returns the started login and removes its cookie, so it is used once.
 *
 * @returns {Promise<LoginFlow | undefined>}
 */
export async function takeLoginFlow() {
  const store = await cookies();
  const value = store.get(NAME)?.value;
  if (!value) {
    return undefined;
  }
  store.delete({ name: NAME, path: CALLBACK_PATH });
  return schema.safeParse(await decrypt(value, PURPOSE)).data;
}
