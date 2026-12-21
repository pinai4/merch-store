import { describe, expect, it } from "vitest";

import { parsePageToken } from "./page-token";

describe("parsePageToken", () => {
  it.each([
    ["missing", undefined, undefined],
    ["empty", "", undefined],
    ["single", "abc", "abc"],
    ["repeated", ["abc", "def"], "abc"],
    ["repeated with an empty first value", ["", "def"], undefined],
  ])("reads a %s parameter", (_, value, expected) => {
    expect(parsePageToken(value)).toBe(expected);
  });
});
