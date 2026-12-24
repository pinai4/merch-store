// @vitest-environment node
import { unstable_doesMiddlewareMatch } from "next/experimental/testing/server";
import { NextRequest } from "next/server";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { createCookieJar } from "@/auth/cookie-jar.fixture";
import { readSession, writeSession } from "@/auth/session-store";

import { config, proxy } from "./proxy";

// The tests of "proxy" give the result of the refresh; the tests of "proxy
// with Keycloak" run the real refresh against a fake token endpoint.

/** @typedef {typeof import("@/auth/refresh").ensureFreshSession} EnsureFreshSession */

const refresh = vi.hoisted(() => ({
  /** @type {EnsureFreshSession | undefined} */
  actual: undefined,
  /** @type {import("vitest").Mock<EnsureFreshSession>} */
  mock: vi.fn(),
}));
vi.mock("@/auth/refresh", async (importOriginal) => {
  /** @type {typeof import("@/auth/refresh")} */
  const actual = await importOriginal();
  refresh.actual = actual.ensureFreshSession;
  return { ...actual, ensureFreshSession: refresh.mock };
});
const ensureFreshSession = refresh.mock;

beforeEach(() => {
  ensureFreshSession.mockReset();
});

const now = () => Math.floor(Date.now() / 1000);

/** @param {string} accessToken */
const session = (accessToken) => ({
  accessToken,
  refreshToken: "refresh",
  idToken: "id",
  accessTokenExpiresAt: now() + 10,
  refreshTokenExpiresAt: now() + 1800,
  user: { sub: "user-1", name: "Dev Customer" },
});

/**
 * A page request of a browser that holds the session.
 *
 * @param {import("@/auth/session-store").Session} [held]
 */
async function pageRequest(held) {
  const jar = createCookieJar();
  if (held) {
    await writeSession(held, jar);
  }
  const cookie = [...jar.jar]
    .map(([name, { value }]) => `${name}=${value}`)
    .join("; ");
  return new NextRequest("http://merch.localhost:8080/", {
    headers: cookie ? { cookie } : {},
  });
}

describe("proxy", () => {
  it("passes a guest through without a refresh", async () => {
    const response = await proxy(await pageRequest());

    expect(ensureFreshSession).not.toHaveBeenCalled();
    expect(response.headers.get("set-cookie")).toBeNull();
  });

  it("leaves a fresh session as it is", async () => {
    const held = session("access-1");
    ensureFreshSession.mockResolvedValue({ status: "fresh", session: held });

    const response = await proxy(await pageRequest(held));

    expect(ensureFreshSession).toHaveBeenCalledWith(held);
    expect(response.headers.get("set-cookie")).toBeNull();
  });

  it("saves the refreshed session with the response", async () => {
    const refreshed = session("access-2");
    ensureFreshSession.mockResolvedValue({
      status: "refreshed",
      session: refreshed,
    });

    const response = await proxy(await pageRequest(session("access-1")));

    expect(await readSession(response.cookies)).toEqual(refreshed);
  });

  it("removes a session that Keycloak refused", async () => {
    ensureFreshSession.mockResolvedValue({ status: "refused" });

    const response = await proxy(await pageRequest(session("access-1")));

    expect(response.headers.get("set-cookie")).toMatch(/^merch_session\.0=;/);
    expect(await readSession(response.cookies)).toBeUndefined();
  });

  it("keeps the session while Keycloak is unavailable", async () => {
    const held = session("access-1");
    ensureFreshSession.mockResolvedValue({
      status: "unavailable",
      session: held,
    });

    const response = await proxy(await pageRequest(held));

    expect(response.headers.get("set-cookie")).toBeNull();
  });
});

describe("proxy matcher", () => {
  /** @param {string} url */
  const matches = (url) =>
    unstable_doesMiddlewareMatch({ config, nextConfig: {}, url });

  it.each(["/", "/login-error", "/api/healthy", "/api/health/details"])(
    "runs for %s",
    (url) => {
      expect(matches(url)).toBe(true);
    },
  );

  it.each(["/api/health", "/api/auth/login", "/_next/static/chunk.js"])(
    "does not run for %s",
    (url) => {
      expect(matches(url)).toBe(false);
    },
  );
});

describe("proxy with Keycloak", () => {
  const issuer = "http://auth.merch.localhost:8080/realms/merch";
  const endpoint = `${issuer}/protocol/openid-connect`;

  /** @type {() => Promise<Response>} */
  let tokenResponse;

  beforeEach(() => {
    ensureFreshSession.mockImplementation((held) => {
      if (!refresh.actual) {
        throw new Error("The real ensureFreshSession was not loaded");
      }
      return refresh.actual(held);
    });
    vi.stubGlobal(
      "fetch",
      vi.fn(async (/** @type {string | URL} */ input) => {
        const url = String(input);
        if (url === `${issuer}/.well-known/openid-configuration`) {
          return Response.json({
            issuer,
            authorization_endpoint: `${endpoint}/auth`,
            token_endpoint: `${endpoint}/token`,
          });
        }
        if (url === `${endpoint}/token`) {
          return tokenResponse();
        }
        throw new Error(`Unexpected request to ${url}`);
      }),
    );
    vi.spyOn(console, "error").mockImplementation(() => {});
  });

  afterEach(() => {
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
  });

  it("saves the tokens of the token endpoint with the response", async () => {
    tokenResponse = async () =>
      Response.json({
        access_token: "access-2",
        token_type: "Bearer",
        expires_in: 300,
        refresh_token: "refresh-2",
        refresh_expires_in: 1800,
      });

    const response = await proxy(await pageRequest(session("access-1")));

    expect(await readSession(response.cookies)).toMatchObject({
      accessToken: "access-2",
      refreshToken: "refresh-2",
      user: { sub: "user-1", name: "Dev Customer" },
    });
  });

  it("removes the session when the token endpoint refuses the refresh token", async () => {
    tokenResponse = async () =>
      Response.json(
        { error: "invalid_grant", error_description: "Session not active" },
        { status: 400 },
      );

    const response = await proxy(await pageRequest(session("access-1")));

    expect(response.headers.get("set-cookie")).toMatch(/^merch_session\.0=;/);
    expect(await readSession(response.cookies)).toBeUndefined();
  });
});
