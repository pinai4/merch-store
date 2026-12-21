import { cookies } from "next/headers";
import { NextResponse } from "next/server";

import { buildLogoutUrl, logAuthError } from "@/auth/oidc";
import { clearSession, readSession } from "@/auth/session-store";
import { getEnv } from "@/config/env";

/**
 * Ends the session of the app, then sends the browser to Keycloak to end the
 * session there. Only a form of the app itself may do it, so that another site
 * cannot log the user out.
 *
 * @param {Request} request
 */
export async function POST(request) {
  const { APP_URL } = getEnv();
  if (request.headers.get("origin") !== new URL(APP_URL).origin) {
    return new NextResponse("Forbidden", { status: 403 });
  }

  const store = await cookies();
  const session = await readSession(store);
  await clearSession(store);
  try {
    return NextResponse.redirect(await buildLogoutUrl(session?.idToken), 303);
  } catch (error) {
    logAuthError("The Keycloak session could not be ended", error);
    return NextResponse.redirect(new URL("/", APP_URL), 303);
  }
}
