import { describe, expect, it } from "vitest";

import { formatCents, lowestPriceCents } from "./price";

describe("formatCents", () => {
  it.each([
    [0, "$0.00"],
    [5, "$0.05"],
    [350, "$3.50"],
    [1999, "$19.99"],
    [123456789, "$1,234,567.89"],
  ])("formats %i cents as %s", (cents, expected) => {
    expect(formatCents(cents)).toBe(expected);
  });
});

describe("lowestPriceCents", () => {
  it("compares the prices as numbers, not as the strings of the API", () => {
    expect(
      lowestPriceCents([{ priceCents: "1000" }, { priceCents: "999" }]),
    ).toBe(999);
  });

  it("reads a missing price as zero, the proto3 default", () => {
    expect(lowestPriceCents([{ priceCents: "999" }, {}])).toBe(0);
  });

  it.each([[undefined], [[]]])("returns undefined for %j", (variants) => {
    expect(lowestPriceCents(variants)).toBeUndefined();
  });
});
