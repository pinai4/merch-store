import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { createCookieJar } from "@/auth/cookie-jar.fixture";

import { fetchProductPage } from "./list-products";

// A guest: the client asks the session for a token and finds none.
vi.mock("next/headers", () => ({ cookies: async () => createCookieJar() }));

// One mock for the whole file: the API client is created once and keeps the
// fetch it found then.
/** @type {import("vitest").Mock<(request: Request) => Promise<Response>>} */
const fetchMock = vi.fn();

/** @type {import("vitest").MockInstance<typeof console.error>} */
let logMock;

beforeEach(() => {
  fetchMock.mockReset();
  vi.stubGlobal("fetch", fetchMock);
  logMock = vi.spyOn(console, "error").mockImplementation(() => {});
});

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

/** @returns {URL} The URL of the only request sent. */
function sentUrl() {
  expect(fetchMock).toHaveBeenCalledOnce();
  return new URL(fetchMock.mock.calls[0][0].url);
}

describe("fetchProductPage", () => {
  it("reads the first page through the API host without a token", async () => {
    const products = [{ id: "1", title: "Gopher Mug" }];
    fetchMock.mockResolvedValue(
      Response.json({ products, nextPageToken: "next" }),
    );

    await expect(fetchProductPage(undefined)).resolves.toEqual({
      status: "ok",
      products,
      nextPageToken: "next",
    });

    const url = sentUrl();
    expect(url.origin).toBe("http://api.merch.localhost:8080");
    expect(url.pathname).toBe("/v1/products");
    expect(url.searchParams.get("pageSize")).toBe("12");
    expect(url.searchParams.has("pageToken")).toBe(false);
    expect(fetchMock.mock.calls[0][0].headers.has("Authorization")).toBe(false);
  });

  it("sends the page token unchanged", async () => {
    fetchMock.mockResolvedValue(Response.json({}));

    await fetchProductPage("a+b/c=&d");

    expect(sentUrl().searchParams.get("pageToken")).toBe("a+b/c=&d");
  });

  it.each([{}, { products: [], nextPageToken: "" }])(
    "returns an empty last page for %j",
    async (body) => {
      fetchMock.mockResolvedValue(Response.json(body));

      await expect(fetchProductPage(undefined)).resolves.toEqual({
        status: "ok",
        products: [],
        nextPageToken: undefined,
      });
    },
  );

  it("reports a rejected page token", async () => {
    fetchMock.mockResolvedValue(Response.json({ code: 3 }, { status: 400 }));

    await expect(fetchProductPage("bad")).resolves.toEqual({
      status: "invalid-page-token",
    });
  });

  it("reports the catalog as unavailable on the plain-text 503 of Envoy", async () => {
    fetchMock.mockResolvedValue(
      new Response("upstream connect error", { status: 503 }),
    );

    await expect(fetchProductPage("token")).resolves.toEqual({
      status: "unavailable",
    });
    expect(logMock).toHaveBeenCalledOnce();
  });

  it("reports the catalog as unavailable when Envoy cannot be reached", async () => {
    fetchMock.mockRejectedValue(new TypeError("fetch failed"));

    await expect(fetchProductPage(undefined)).resolves.toEqual({
      status: "unavailable",
    });
    expect(logMock).toHaveBeenCalledOnce();
  });
});
