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
  it("reads a page by its number through the API host", async () => {
    const products = [{ id: "1", title: "Gopher Mug" }];
    fetchMock.mockResolvedValue(Response.json({ products, totalSize: 15 }));

    await expect(fetchProductPage(2)).resolves.toEqual({
      status: "ok",
      products,
      pageCount: 2,
    });

    const url = sentUrl();
    expect(url.origin).toBe("http://api.merch.localhost:8080");
    expect(url.pathname).toBe("/v1/products");
    expect(Object.fromEntries(url.searchParams)).toEqual({
      pageSize: "12",
      page: "2",
    });
    expect(fetchMock.mock.calls[0][0].headers.has("Authorization")).toBe(false);
  });

  it.each([
    [1, 1],
    [12, 1],
    [13, 2],
    [24, 2],
    [25, 3],
  ])("counts the pages of %i products as %i", async (totalSize, pageCount) => {
    fetchMock.mockResolvedValue(Response.json({ totalSize }));

    await expect(fetchProductPage(1)).resolves.toMatchObject({ pageCount });
  });

  it.each([{}, { products: [], totalSize: 0 }])(
    "returns no products and no pages for %j",
    async (body) => {
      fetchMock.mockResolvedValue(Response.json(body));

      await expect(fetchProductPage(1)).resolves.toEqual({
        status: "ok",
        products: [],
        pageCount: 0,
      });
    },
  );

  it("reports the catalog as unavailable on the plain-text 503 of Envoy", async () => {
    fetchMock.mockResolvedValue(
      new Response("upstream connect error", { status: 503 }),
    );

    await expect(fetchProductPage(2)).resolves.toEqual({
      status: "unavailable",
    });
    expect(logMock).toHaveBeenCalledOnce();
  });

  it("reports the catalog as unavailable when Envoy cannot be reached", async () => {
    fetchMock.mockRejectedValue(new TypeError("fetch failed"));

    await expect(fetchProductPage(1)).resolves.toEqual({
      status: "unavailable",
    });
    expect(logMock).toHaveBeenCalledOnce();
  });
});
