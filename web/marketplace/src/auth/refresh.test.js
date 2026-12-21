// @vitest-environment node
import { generateKeyPair, SignJWT } from "jose";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { ensureFreshSession, REFRESH_MARGIN } from "./refresh";

// ensureFreshSession with openid-client talking to a fake Keycloak.

const issuer = "http://auth.merch.localhost:8080/realms/merch";
const endpoint = `${issuer}/protocol/openid-connect`;

const { privateKey } = await generateKeyPair("RS256");

/** @type {URLSearchParams[]} */
let tokenRequests;
/** @type {() => Promise<Response>} */
let tokenResponse;

beforeEach(() => {
  tokenRequests = [];
  tokenResponse = async () =>
    Response.json({
      access_token: "access-2",
      token_type: "Bearer",
      expires_in: 300,
      refresh_token: "refresh-2",
      refresh_expires_in: 1800,
    });
  vi.stubGlobal(
    "fetch",
    vi.fn(
      async (
        /** @type {string | URL} */ input,
        /** @type {RequestInit} */ init,
      ) => {
        const url = String(input);
        if (url === `${issuer}/.well-known/openid-configuration`) {
          return Response.json({
            issuer,
            authorization_endpoint: `${endpoint}/auth`,
            token_endpoint: `${endpoint}/token`,
          });
        }
        if (url === `${endpoint}/token`) {
          tokenRequests.push(new URLSearchParams(String(init?.body)));
          return tokenResponse();
        }
        throw new Error(`Unexpected request to ${url}`);
      },
    ),
  );
  vi.spyOn(console, "error").mockImplementation(() => {});
});

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

const now = () => Math.floor(Date.now() / 1000);

/** @param {number} accessTokenExpiresIn Seconds until the access token expires. */
const session = (accessTokenExpiresIn) => ({
  accessToken: "access-1",
  refreshToken: "refresh-1",
  idToken: "id-1",
  accessTokenExpiresAt: now() + accessTokenExpiresIn,
  refreshTokenExpiresAt: now() + 1800,
  user: { sub: "user-1", name: "Dev Customer" },
});

/** @returns {string} */
const logged = () => vi.mocked(console.error).mock.calls.flat().join("\n");

describe("ensureFreshSession", () => {
  it("keeps a token that is valid for longer than the margin", async () => {
    const fresh = session(REFRESH_MARGIN + 5);

    expect(await ensureFreshSession(fresh)).toEqual({
      status: "fresh",
      session: fresh,
    });
    expect(tokenRequests).toHaveLength(0);
  });

  it.each([
    ["expires within the margin", REFRESH_MARGIN - 5],
    ["has expired", -5],
  ])("refreshes a token that %s", async (_, expiresIn) => {
    const result = await ensureFreshSession(session(expiresIn));

    expect(tokenRequests).toHaveLength(1);
    expect(tokenRequests[0].get("grant_type")).toBe("refresh_token");
    expect(tokenRequests[0].get("refresh_token")).toBe("refresh-1");
    expect(result).toEqual({
      status: "refreshed",
      session: {
        accessToken: "access-2",
        refreshToken: "refresh-2",
        idToken: "id-1",
        accessTokenExpiresAt: expect.closeTo(now() + 300, 1),
        refreshTokenExpiresAt: expect.closeTo(now() + 1800, 1),
        user: { sub: "user-1", name: "Dev Customer" },
      },
    });
  });

  it("takes the new ID token and name, and keeps the refresh token when Keycloak sends none", async () => {
    const idToken = await new SignJWT({ name: "Renamed Customer" })
      .setProtectedHeader({ alg: "RS256" })
      .setIssuer(issuer)
      .setAudience("marketplace")
      .setSubject("user-1")
      .setIssuedAt()
      .setExpirationTime("5m")
      .sign(privateKey);
    tokenResponse = async () =>
      Response.json({
        access_token: "access-2",
        token_type: "Bearer",
        expires_in: 300,
        refresh_expires_in: 1800,
        id_token: idToken,
      });

    const result = await ensureFreshSession(session(0));

    expect(result).toMatchObject({
      status: "refreshed",
      session: {
        refreshToken: "refresh-1",
        idToken,
        user: { sub: "user-1", name: "Renamed Customer" },
      },
    });
  });

  it("sends one request for concurrent refreshes of one session", async () => {
    const expiring = session(0);
    const results = await Promise.all([
      ensureFreshSession(expiring),
      ensureFreshSession(expiring),
      ensureFreshSession({ ...expiring }),
    ]);

    expect(tokenRequests).toHaveLength(1);
    expect(new Set(results.map((result) => result.status))).toEqual(
      new Set(["refreshed"]),
    );
    expect(results[1]).toBe(results[0]);
  });

  it("asks again once the previous refresh has finished", async () => {
    await ensureFreshSession(session(0));
    await ensureFreshSession(session(0));

    expect(tokenRequests).toHaveLength(2);
  });

  it("reports a refresh token that Keycloak refuses", async () => {
    tokenResponse = async () =>
      Response.json(
        { error: "invalid_grant", error_description: "Session not active" },
        { status: 400 },
      );

    expect(await ensureFreshSession(session(0))).toEqual({
      status: "refused",
    });
    expect(logged()).toContain("invalid_grant");
    expect(logged()).not.toContain("refresh-1");
  });

  it.each([
    ["is unreachable", () => Promise.reject(new TypeError("fetch failed"))],
    [
      "fails on its side",
      async () => Response.json({ error: "server_error" }, { status: 503 }),
    ],
  ])("keeps the session when Keycloak %s", async (_, response) => {
    tokenResponse = response;
    const expiring = session(0);

    expect(await ensureFreshSession(expiring)).toEqual({
      status: "unavailable",
      session: expiring,
    });
  });
});
