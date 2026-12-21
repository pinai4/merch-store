import { cookies } from "next/headers";
import { NextResponse } from "next/server";

import { takeLoginFlow } from "@/auth/login-flow-store";
import { finishLogin, logAuthError } from "@/auth/oidc";
import { LOGIN_ERROR_PATH } from "@/auth/paths";
import { writeSession } from "@/auth/session-store";
import { getEnv } from "@/config/env";

/**
 * Completes the login when Keycloak sends the browser back.
 *
 * @param {Request} request
 */
export async function GET(request) {
  const { APP_URL } = getEnv();
  try {
    const flow = await takeLoginFlow();
    if (!flow) {
      throw new Error("no login was started in this browser, or it expired");
    }
    const session = await finishLogin(new URL(request.url).search, flow);
    await writeSession(session, await cookies());
    return NextResponse.redirect(new URL("/", APP_URL), 303);
  } catch (error) {
    logAuthError("Login failed", error);
    return NextResponse.redirect(new URL(LOGIN_ERROR_PATH, APP_URL), 303);
  }
}
