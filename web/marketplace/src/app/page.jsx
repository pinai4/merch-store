import { Suspense } from "react";

import { listProducts } from "@/catalog/list-products";
import { parsePageToken } from "@/catalog/page-token";
import { ProductList } from "@/components/product-list";

import Loading from "./loading";

/**
 * Home page: the products of the catalog, one page at a time. The heading is
 * sent at once and the products follow when the catalog answers.
 *
 * @param {{ searchParams: Promise<{ pageToken?: string | string[] }> }} props
 */
export default async function HomePage({ searchParams }) {
  const pageToken = parsePageToken((await searchParams).pageToken);

  return (
    <main className="flex flex-col gap-6">
      <h1 className="text-3xl font-bold tracking-tight">Products</h1>
      {/* The key shows the fallback again when the page of products changes. */}
      <Suspense key={pageToken} fallback={<Loading />}>
        <Products pageToken={pageToken} />
      </Suspense>
    </main>
  );
}

/** @param {{ pageToken?: string }} props */
async function Products({ pageToken }) {
  return (
    <ProductList page={await listProducts(pageToken)} pageToken={pageToken} />
  );
}
