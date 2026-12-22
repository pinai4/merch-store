import Link from "next/link";

import { Button } from "@merch-store/ui/components/button";

import { pageHref } from "@/catalog/page-number";

/**
 * Links to the previous and the next page of products around the number of the
 * current one. Renders nothing when there is only one page.
 *
 * @param {{ pageNumber: number, pageCount: number }} props
 */
export function Pager({ pageNumber, pageCount }) {
  if (pageCount <= 1) {
    return null;
  }
  return (
    // The outer columns are equally wide, so the page number stays in the
    // middle when one of the links is missing.
    <nav
      aria-label="Product pages"
      className="grid w-full grid-cols-[1fr_auto_1fr] items-center gap-4"
    >
      {pageNumber > 1 ? (
        <Button
          asChild
          variant="outline"
          className="col-start-1 justify-self-end"
        >
          <Link href={pageHref(pageNumber - 1)}>Previous</Link>
        </Button>
      ) : null}
      <span className="col-start-2 text-sm">
        {`Page ${pageNumber} of ${pageCount}`}
      </span>
      {pageNumber < pageCount ? (
        <Button
          asChild
          variant="outline"
          className="col-start-3 justify-self-start"
        >
          <Link href={pageHref(pageNumber + 1)}>Next</Link>
        </Button>
      ) : null}
    </nav>
  );
}
