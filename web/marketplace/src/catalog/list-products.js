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
 * Result of {@link listProducts}. `pageCount` is the number of pages of the
 * whole listing; a page after the last one has no products.
 *
 * @typedef {{ status: "ok", products: Product[], pageCount: number }
 *   | { status: "unavailable" }} ProductPage
 */

/**
 * Reads one page of products from the catalog. A failed request is a result,
 * not an exception, so the page can show it; the cause goes to the server log.
 *
 * @param {number} pageNumber Number of the page, starting at 1.
 * @returns {Promise<ProductPage>}
 */
export async function fetchProductPage(pageNumber) {
  try {
    const { data, error, response } = await getApiClient().GET("/v1/products", {
      params: { query: { pageSize: PAGE_SIZE, page: pageNumber } },
      signal: AbortSignal.timeout(TIMEOUT_MS),
    });
    if (response.ok) {
      return {
        status: "ok",
        products: data?.products ?? [],
        pageCount: Math.ceil((data?.totalSize ?? 0) / PAGE_SIZE),
      };
    }
    console.error(`ListProducts failed: HTTP ${response.status}`, error);
  } catch (error) {
    console.error("ListProducts failed:", error);
  }
  return { status: "unavailable" };
}

/** {@link fetchProductPage}, sent once per page render for the same page number. */
export const listProducts = cache(fetchProductPage);
