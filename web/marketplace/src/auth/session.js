import "server-only";
import { cache } from "react";

import { readSession } from "./session-store";

/**
 * Returns the session of the current user, or `undefined` for a guest. For
 * Server Components and route handlers; the cookies are decrypted once per
 * page render.
 */
export const getSession = cache(readSession);
