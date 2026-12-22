import Link from "next/link";

import { Button } from "@merch-store/ui/components/button";

import { pageHref } from "@/catalog/page-number";

import { Pager } from "./pager";
import { ProductCard } from "./product-card";

/**
 * One page of the product listing with the pager, or the message for an empty
 * or failed listing or a page that does not exist.
 *
 * @param {{
 *   page: import("@/catalog/list-products").ProductPage,
 *   pageNumber: number,
 * }} props `pageNumber` is the number `page` was requested with.
 */
export function ProductList({ page, pageNumber }) {
  if (page.status === "unavailable") {
    return (
      <div className="flex flex-col items-start gap-4">
        <p>Products are unavailable right now. Please try again later.</p>
        <Button asChild>
          {/* Not a Link: a full page load always asks the catalog again. */}
          <a href={pageHref(pageNumber)}>Try again</a>
        </Button>
      </div>
    );
  }
  if (page.pageCount === 0) {
    return <p>There are no products to show.</p>;
  }
  if (page.products.length === 0) {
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
    <div className="flex flex-col gap-6">
      <ul className="grid w-full grid-cols-2 gap-4 md:grid-cols-3 lg:grid-cols-4">
        {page.products.map((product) => (
          <li key={product.id}>
            <ProductCard product={product} />
          </li>
        ))}
      </ul>
      <Pager pageNumber={pageNumber} pageCount={page.pageCount} />
    </div>
  );
}
