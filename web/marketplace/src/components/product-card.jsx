import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@merch-store/ui/components/card";

import { formatCents, lowestPriceCents } from "@/catalog/price";

/**
 * Card of a product in the listing: an image placeholder, the title and the
 * lowest price of its variants.
 *
 * @param {{ product: import("@/catalog/list-products").Product }} props
 */
export function ProductCard({ product }) {
  const priceCents = lowestPriceCents(product.variants);

  return (
    <Card className="h-full gap-4 overflow-hidden pt-0">
      <div aria-hidden="true" className="aspect-square bg-muted" />
      <CardHeader>
        <CardTitle>
          <h2>{product.title}</h2>
        </CardTitle>
      </CardHeader>
      {priceCents === undefined ? null : (
        <CardContent>
          <p>from {formatCents(priceCents)}</p>
        </CardContent>
      )}
    </Card>
  );
}
