import Link from "next/link";

import { Button } from "@merch-store/ui/components/button";

import { ProductCard } from "./product-card";

/**
 * Path of the home page that shows the page of products with the token.
 *
 * @param {string | undefined} pageToken `undefined` for the first page.
 * @returns {string}
 */
function pageHref(pageToken) {
  return pageToken === undefined
    ? "/"
    : `/?${new URLSearchParams({ pageToken })}`;
}

/**
 * One page of the product listing with the link to the next page, or the
 * message for an empty or failed listing.
 *
 * @param {{
 *   page: import("@/catalog/list-products").ProductPage,
 *   pageToken?: string,
 * }} props `pageToken` is the token `page` was requested with.
 */
export function ProductList({ page, pageToken }) {
  if (page.status === "unavailable") {
    return (
      <div className="flex flex-col items-start gap-4">
        <p>Products are unavailable right now. Please try again later.</p>
        <Button asChild>
          {/* Not a Link: a full page load always asks the catalog again. */}
          <a href={pageHref(pageToken)}>Try again</a>
        </Button>
      </div>
    );
  }
  if (page.status === "invalid-page-token") {
    return (
      <div className="flex flex-col items-start gap-4">
        <p>This page of products does not exist.</p>
        <Button asChild>
          <Link href="/">Go to the first page</Link>
        </Button>
      </div>
    );
  }
  return (
    <div className="flex flex-col items-start gap-6">
      {page.products.length === 0 ? (
        <p>There are no products to show.</p>
      ) : (
        <ul className="grid w-full grid-cols-2 gap-4 md:grid-cols-3 lg:grid-cols-4">
          {page.products.map((product) => (
            <li key={product.id}>
              <ProductCard product={product} />
            </li>
          ))}
        </ul>
      )}
      {page.nextPageToken === undefined ? null : (
        <Button asChild variant="outline">
          <Link href={pageHref(page.nextPageToken)}>Next page</Link>
        </Button>
      )}
    </div>
  );
}
