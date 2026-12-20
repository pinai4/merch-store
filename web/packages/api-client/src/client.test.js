import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { createApiClient } from "./client.js";

const baseUrl = "http://api.test";

/** @type {import("vitest").Mock<(request: Request) => Promise<Response>>} */
let fetchMock;

beforeEach(() => {
  fetchMock = vi.fn(async () => Response.json({ products: [] }));
  vi.stubGlobal("fetch", fetchMock);
});

afterEach(() => {
  vi.unstubAllGlobals();
});

/** @returns {Request} The request passed to the mocked fetch. */
function sentRequest() {
  expect(fetchMock).toHaveBeenCalledOnce();
  return fetchMock.mock.calls[0][0];
}

describe("createApiClient", () => {
  it("sends the access token when a token function is given", async () => {
    const client = createApiClient({
      baseUrl,
      getAccessToken: async () => "token-123",
    });

    const { data } = await client.GET("/v1/products");

    expect(data).toEqual({ products: [] });
    const request = sentRequest();
    expect(request.url).toBe(`${baseUrl}/v1/products`);
    expect(request.headers.get("Authorization")).toBe("Bearer token-123");
  });

  it("sends no Authorization header without a token function", async () => {
    const client = createApiClient({ baseUrl });

    await client.GET("/v1/products");

    expect(sentRequest().headers.has("Authorization")).toBe(false);
  });

  it("sends no Authorization header when the token function returns none", async () => {
    const client = createApiClient({
      baseUrl,
      getAccessToken: async () => undefined,
    });

    await client.GET("/v1/products");

    expect(sentRequest().headers.has("Authorization")).toBe(false);
  });

  it("asks for the token on every request", async () => {
    const getAccessToken = vi
      .fn()
      .mockResolvedValueOnce("first")
      .mockResolvedValueOnce("second");
    const client = createApiClient({ baseUrl, getAccessToken });

    await client.GET("/v1/products");
    await client.GET("/v1/products/{id}", {
      params: { path: { id: "prd_1" } },
    });

    const [first, second] = fetchMock.mock.calls.map(([request]) => request);
    expect(first.headers.get("Authorization")).toBe("Bearer first");
    expect(second.headers.get("Authorization")).toBe("Bearer second");
    expect(second.url).toBe(`${baseUrl}/v1/products/prd_1`);
  });
});
