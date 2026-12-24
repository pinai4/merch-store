import { NextResponse } from "next/server";

import { ensureFreshSession } from "@/auth/refresh";
import { clearSession, readSession, writeSession } from "@/auth/session-store";

/**
 * Refreshes the access token of the session before the request is handled.
 * Server Components cannot set cookies, so it is done here: the session saved
 * with the response reaches the browser and the render of this same request.
 *
 * @param {import("next/server").NextRequest} request
 */
export async function proxy(request) {
  const response = NextResponse.next();
  const session = await readSession(request.cookies);
  if (!session) {
    return response;
  }
  const result = await ensureFreshSession(session);
  if (result.status === "refreshed") {
    await writeSession(result.session, response.cookies);
  } else if (result.status === "refused") {
    await clearSession(response.cookies);
  }
  return response;
}

export const config = {
  matcher: [
    // Not the static files, not the auth routes, which handle the session
    // cookies themselves, and not the health endpoint, which must not depend
    // on Keycloak.
    "/((?!api/auth/|api/health$|_next/static/|_next/image|favicon\\.ico$).*)",
  ],
};
