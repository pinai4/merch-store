import "server-only";
import { cache } from "react";

import { getApiClient } from "@/api/client";

/** Divisible by the 2, 3 and 4 columns of the product grid. */
const PAGE_SIZE = 12;

const TIMEOUT_MS = 5000;

/**
 * @typedef {import("@merch-store/api-client/schema").components["schemas"]["Product"]} Product
 */

/**
 * Result of {@link listProducts}. `nextPageToken` is missing on the last page.
 *
 * @typedef {{ status: "ok", products: Product[], nextPageToken?: string }
 *   | { status: "invalid-page-token" }
 *   | { status: "unavailable" }} ProductPage
 */

/**
 * Reads one page of products from the catalog. A failed request is a result,
 * not an exception, so the page can show it; the cause goes to the server log.
 *
 * @param {string | undefined} pageToken Token of a previous page; `undefined` for the first page.
 * @returns {Promise<ProductPage>}
 */
export async function fetchProductPage(pageToken) {
  try {
    const { data, error, response } = await getApiClient().GET("/v1/products", {
      params: { query: { pageSize: PAGE_SIZE, pageToken } },
      signal: AbortSignal.timeout(TIMEOUT_MS),
    });
    if (response.ok) {
      return {
        status: "ok",
        products: data?.products ?? [],
        nextPageToken: data?.nextPageToken || undefined,
      };
    }
    if (response.status === 400 && pageToken !== undefined) {
      return { status: "invalid-page-token" };
    }
    console.error(`ListProducts failed: HTTP ${response.status}`, error);
  } catch (error) {
    console.error("ListProducts failed:", error);
  }
  return { status: "unavailable" };
}

/** {@link fetchProductPage}, sent once per page render for the same token. */
export const listProducts = cache(fetchProductPage);
