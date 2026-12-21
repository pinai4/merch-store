// @vitest-environment node
import { generateKeyPair, SignJWT } from "jose";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { createCookieJar } from "@/auth/cookie-jar.fixture";
import { readSession, writeSession } from "@/auth/session-store";

import { GET as callback } from "./callback/keycloak/route";
import { GET as login } from "./login/route";
import { POST as logout } from "./logout/route";

// The three routes together, with openid-client talking to a fake Keycloak.

const app = "http://merch.localhost:8080";
const issuer = "http://auth.merch.localhost:8080/realms/merch";
const endpoint = `${issuer}/protocol/openid-connect`;

let store = createCookieJar();
vi.mock("next/headers", () => ({ cookies: async () => store }));

const { privateKey } = await generateKeyPair("RS256");

/** Claims of the next ID token, on top of the valid ones. */
/** @type {Record<string, unknown>} */
let idTokenClaims;
/** @type {URLSearchParams | undefined} */
let tokenRequest;
/** @type {import("vitest").Mock<(input: string | URL, init?: RequestInit) => Promise<Response>>} */
let fetchMock;

beforeEach(() => {
  store = createCookieJar();
  idTokenClaims = {};
  tokenRequest = undefined;
  fetchMock = vi.fn(async (input, init) => {
    const url = String(input);
    if (url === `${issuer}/.well-known/openid-configuration`) {
      return Response.json({
        issuer,
        authorization_endpoint: `${endpoint}/auth`,
        token_endpoint: `${endpoint}/token`,
        end_session_endpoint: `${endpoint}/logout`,
        authorization_response_iss_parameter_supported: true,
      });
    }
    if (url === `${endpoint}/token`) {
      tokenRequest = new URLSearchParams(String(init?.body));
      return Response.json({
        access_token: "access",
        token_type: "Bearer",
        expires_in: 300,
        refresh_token: "refresh",
        refresh_expires_in: 1800,
        id_token: await new SignJWT({ name: "Dev Customer", ...idTokenClaims })
          .setProtectedHeader({ alg: "RS256" })
          .setIssuer(issuer)
          .setAudience("marketplace")
          .setSubject("user-1")
          .setIssuedAt()
          .setExpirationTime("5m")
          .sign(privateKey),
      });
    }
    throw new Error(`Unexpected request to ${url}`);
  });
  vi.stubGlobal("fetch", fetchMock);
  vi.spyOn(console, "error").mockImplementation(() => {});
});

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

/** @param {Response} response */
function location(response) {
  expect(response.status).toBe(303);
  return new URL(response.headers.get("location") ?? "");
}

/**
 * Request of the browser coming back from Keycloak. Its origin is the one of
 * the Next.js server, not the public one.
 *
 * @param {Record<string, string>} params
 */
const callbackRequest = (params) =>
  new Request(
    `http://localhost:3000/api/auth/callback/keycloak?${new URLSearchParams(params)}`,
  );

/** Starts a login; Keycloak will answer it with the nonce of the request. */
async function startLogin() {
  const { searchParams } = location(await login());
  idTokenClaims.nonce = searchParams.get("nonce");
  return {
    code: "code-1",
    state: searchParams.get("state") ?? "",
    iss: issuer,
  };
}

const logoutRequest = (/** @type {Record<string, string>} */ headers) =>
  new Request(`${app}/api/auth/logout`, { method: "POST", headers });

describe("login", () => {
  it("sends the browser to Keycloak with PKCE, state and nonce", async () => {
    const url = location(await login());

    expect(url.origin + url.pathname).toBe(`${endpoint}/auth`);
    expect(Object.fromEntries(url.searchParams)).toEqual({
      client_id: "marketplace",
      response_type: "code",
      redirect_uri: `${app}/api/auth/callback/keycloak`,
      scope: "openid profile",
      state: expect.stringMatching(/.{43}/),
      nonce: expect.stringMatching(/.{43}/),
      code_challenge: expect.stringMatching(/.{43}/),
      code_challenge_method: "S256",
    });
    expect(store.jar.get("merch_login")?.options).toEqual({
      httpOnly: true,
      sameSite: "lax",
      secure: false,
      path: "/api/auth/callback/keycloak",
      maxAge: 600,
    });
  });

  it("shows the error page while Keycloak is down and recovers after it", async () => {
    vi.resetModules();
    const { GET: freshLogin } = await import("./login/route");
    fetchMock.mockRejectedValueOnce(new Error("connection refused"));

    expect(location(await freshLogin()).href).toBe(`${app}/login-error`);
    expect(location(await freshLogin()).pathname).toMatch(/\/auth$/);
  });
});

describe("callback", () => {
  it("creates the session and returns to the home page", async () => {
    const params = await startLogin();
    const response = await callback(callbackRequest(params));

    expect(location(response).href).toBe(`${app}/`);
    expect(await readSession(store)).toMatchObject({
      accessToken: "access",
      refreshToken: "refresh",
      user: { sub: "user-1", name: "Dev Customer" },
    });
    expect(tokenRequest?.get("redirect_uri")).toBe(
      `${app}/api/auth/callback/keycloak`,
    );
    expect(tokenRequest?.get("code_verifier")).toMatch(/^.{43}$/);
    expect(store.jar.has("merch_login")).toBe(false);
  });

  it("falls back to the username when the user has no name", async () => {
    const params = await startLogin();
    Object.assign(idTokenClaims, { name: "", preferred_username: "customer" });
    await callback(callbackRequest(params));

    expect((await readSession(store))?.user.name).toBe("customer");
  });

  /** @param {Response} response */
  async function expectNoSession(response) {
    expect(location(response).href).toBe(`${app}/login-error`);
    expect(await readSession(store)).toBeUndefined();
  }

  it("rejects another state without asking for tokens", async () => {
    const params = await startLogin();
    await expectNoSession(
      await callback(callbackRequest({ ...params, state: "foreign" })),
    );
    expect(tokenRequest).toBeUndefined();
  });

  it("rejects an ID token with another nonce", async () => {
    const params = await startLogin();
    idTokenClaims.nonce = "foreign";
    await expectNoSession(await callback(callbackRequest(params)));
  });

  it("rejects a callback without a started login", async () => {
    const params = await startLogin();
    store.delete("merch_login");
    await expectNoSession(await callback(callbackRequest(params)));
    expect(tokenRequest).toBeUndefined();
  });

  it("accepts a started login only once", async () => {
    const params = await startLogin();
    await callback(callbackRequest({ ...params, state: "foreign" }));
    await expectNoSession(await callback(callbackRequest(params)));
  });

  it("shows the error page when Keycloak reports an error", async () => {
    const { state, iss } = await startLogin();
    await expectNoSession(
      await callback(callbackRequest({ error: "access_denied", state, iss })),
    );
  });
});

describe("the log of a failed login", () => {
  /** @returns {string} */
  const logged = () => vi.mocked(console.error).mock.calls.flat().join("\n");

  it("names the OAuth error of the token endpoint, without its other data", async () => {
    const params = await startLogin();
    fetchMock.mockResolvedValueOnce(
      Response.json(
        { error: "invalid_client", error_description: "private detail" },
        { status: 401 },
      ),
    );
    await callback(callbackRequest(params));

    expect(logged()).toContain("invalid_client");
    expect(logged()).not.toContain("private detail");
    expect(logged()).not.toContain("code-1");
  });

  it("names the network error when Keycloak cannot be reached", async () => {
    const params = await startLogin();
    fetchMock.mockRejectedValueOnce(
      new TypeError("fetch failed", {
        cause: Object.assign(new Error("connect"), { code: "ECONNREFUSED" }),
      }),
    );
    await callback(callbackRequest(params));

    expect(logged()).toContain("ECONNREFUSED");
  });
});

describe("logout", () => {
  const now = Math.floor(Date.now() / 1000);
  const session = {
    accessToken: "access",
    refreshToken: "refresh",
    idToken: "id-token",
    accessTokenExpiresAt: now + 300,
    refreshTokenExpiresAt: now + 1800,
    user: { sub: "user-1", name: "Dev Customer" },
  };

  it("removes the session and ends the one of Keycloak", async () => {
    await writeSession(session, store);
    const url = location(await logout(logoutRequest({ origin: app })));

    expect(url.origin + url.pathname).toBe(`${endpoint}/logout`);
    expect(Object.fromEntries(url.searchParams)).toEqual({
      client_id: "marketplace",
      id_token_hint: "id-token",
      post_logout_redirect_uri: `${app}/`,
    });
    expect(await readSession(store)).toBeUndefined();
  });

  it("leaves the confirmation to Keycloak when the session is gone", async () => {
    const url = location(await logout(logoutRequest({ origin: app })));

    expect(url.pathname).toMatch(/\/logout$/);
    expect(url.searchParams.has("id_token_hint")).toBe(false);
  });

  /** @type {Record<string, string>[]} */
  const foreign = [{ origin: "http://evil.example" }, { origin: "null" }, {}];
  it.each(foreign)("refuses a request with the headers %j", async (headers) => {
    await writeSession(session, store);
    const response = await logout(logoutRequest(headers));

    expect(response.status).toBe(403);
    expect(await readSession(store)).toEqual(session);
  });

  it("removes the session even when Keycloak is down", async () => {
    vi.resetModules();
    const { POST: freshLogout } = await import("./logout/route");
    fetchMock.mockRejectedValueOnce(new Error("connection refused"));
    await writeSession(session, store);

    const response = await freshLogout(logoutRequest({ origin: app }));

    expect(location(response).href).toBe(`${app}/`);
    expect(await readSession(store)).toBeUndefined();
  });
});
