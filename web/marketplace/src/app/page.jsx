import { Suspense } from "react";

import { listProducts } from "@/catalog/list-products";
import { parsePageNumber } from "@/catalog/page-number";
import { ProductList } from "@/components/product-list";

import Loading from "./loading";

/**
 * Home page: the products of the catalog, one page at a time. The heading is
 * sent at once and the products follow when the catalog answers.
 *
 * @param {{ searchParams: Promise<{ page?: string | string[] }> }} props
 */
export default async function HomePage({ searchParams }) {
  const pageNumber = parsePageNumber((await searchParams).page);

  return (
    <main className="flex flex-col gap-6">
      <h1 className="text-3xl font-bold tracking-tight">Products</h1>
      {/* The key shows the fallback again when the page of products changes. */}
      <Suspense key={pageNumber} fallback={<Loading />}>
        <Products pageNumber={pageNumber} />
      </Suspense>
    </main>
  );
}

/** @param {{ pageNumber: number }} props */
async function Products({ pageNumber }) {
  return (
    <ProductList
      page={await listProducts(pageNumber)}
      pageNumber={pageNumber}
    />
  );
}
