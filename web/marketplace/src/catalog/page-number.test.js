import { describe, expect, it } from "vitest";

import { pageHref, parsePageNumber } from "./page-number";

describe("parsePageNumber", () => {
  it.each([
    ["missing", undefined, 1],
    ["empty", "", 1],
    ["first page", "1", 1],
    ["later page", "12", 12],
    ["zero", "0", 1],
    ["negative", "-1", 1],
    ["fractional", "2.5", 1],
    ["exponential", "2e3", 1],
    ["non-numeric", "abc", 1],
    ["partly numeric", "2abc", 1],
    ["repeated", ["2", "3"], 2],
    ["repeated, first value invalid", ["abc", "3"], 1],
    ["largest accepted", "2147483647", 2147483647],
    ["too large for the API", "2147483648", 2147483647],
    ["too large for a number", "9".repeat(400), 2147483647],
  ])("reads a parameter: %s", (_, value, expected) => {
    expect(parsePageNumber(value)).toBe(expected);
  });
});

describe("pageHref", () => {
  it.each([
    [1, "/"],
    [2, "/?page=2"],
  ])("links to page %i as %s", (pageNumber, href) => {
    expect(pageHref(pageNumber)).toBe(href);
  });
});
