import { NextResponse } from "next/server";

import { saveLoginFlow } from "@/auth/login-flow-store";
import { logAuthError, startLogin } from "@/auth/oidc";
import { LOGIN_ERROR_PATH } from "@/auth/paths";
import { getEnv } from "@/config/env";

// Every login has its own state, nonce and PKCE verifier.
export const dynamic = "force-dynamic";

/** Sends the browser to the login page of Keycloak. */
export async function GET() {
  try {
    const { url, flow } = await startLogin();
    await saveLoginFlow(flow);
    return NextResponse.redirect(url, 303);
  } catch (error) {
    logAuthError("Login could not start", error);
    return NextResponse.redirect(
      new URL(LOGIN_ERROR_PATH, getEnv().APP_URL),
      303,
    );
  }
}
