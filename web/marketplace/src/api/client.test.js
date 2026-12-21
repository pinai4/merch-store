// @vitest-environment node
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { createCookieJar } from "@/auth/cookie-jar.fixture";
import { writeSession } from "@/auth/session-store";

import { getApiClient } from "./client";

let store = createCookieJar();
vi.mock("next/headers", () => ({ cookies: async () => store }));

/** @type {Request[]} */
let requests;

beforeEach(() => {
  store = createCookieJar();
  requests = [];
  vi.stubGlobal(
    "fetch",
    vi.fn(async (/** @type {Request} */ request) => {
      requests.push(request);
      return Response.json({ products: [] });
    }),
  );
});

afterEach(() => {
  vi.unstubAllGlobals();
});

const now = () => Math.floor(Date.now() / 1000);

/** @param {number} accessTokenExpiresIn */
const session = (accessTokenExpiresIn) => ({
  accessToken: "access-1",
  refreshToken: "refresh",
  idToken: "id",
  accessTokenExpiresAt: now() + accessTokenExpiresIn,
  refreshTokenExpiresAt: now() + 1800,
  user: { sub: "user-1", name: "Dev Customer" },
});

const authorization = async () => {
  await getApiClient().GET("/v1/products", {});
  return requests[0].headers.get("authorization");
};

describe("API client", () => {
  it("sends the access token of a logged-in user", async () => {
    await writeSession(session(300), store);

    expect(await authorization()).toBe("Bearer access-1");
  });

  it("sends no token for a guest", async () => {
    expect(await authorization()).toBeNull();
  });

  it("sends no token that has expired", async () => {
    await writeSession(session(-1), store);

    expect(await authorization()).toBeNull();
  });
});
