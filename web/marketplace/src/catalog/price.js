import { int64ToNumber } from "@merch-store/api-client";

/**
 * @typedef {import("@merch-store/api-client/schema").components["schemas"]["Variant"]} Variant
 */

const usd = new Intl.NumberFormat("en-US", {
  style: "currency",
  currency: "USD",
});

/**
 * Formats an amount in US cents, for example `1450` as `$14.50`.
 *
 * @param {number} cents
 * @returns {string}
 */
export function formatCents(cents) {
  return usd.format(cents / 100);
}

/**
 * Returns the lowest price of the variants in US cents, or `undefined` when
 * there are none.
 *
 * @param {Variant[] | undefined} variants
 * @returns {number | undefined}
 */
export function lowestPriceCents(variants) {
  if (!variants?.length) {
    return undefined;
  }
  return Math.min(
    ...variants.map((variant) => int64ToNumber(variant.priceCents)),
  );
}
