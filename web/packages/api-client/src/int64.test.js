import { describe, expect, it } from "vitest";

import { int64ToNumber } from "./int64.js";

describe("int64ToNumber", () => {
  it("converts an integer string", () => {
    expect(int64ToNumber("1999")).toBe(1999);
    expect(int64ToNumber("-5")).toBe(-5);
    expect(int64ToNumber("0")).toBe(0);
  });

  it("treats a missing field as 0", () => {
    expect(int64ToNumber(undefined)).toBe(0);
  });

  it("accepts the largest safe integer", () => {
    expect(int64ToNumber(String(Number.MAX_SAFE_INTEGER))).toBe(
      Number.MAX_SAFE_INTEGER,
    );
  });

  it("rejects a value beyond the safe integers", () => {
    expect(() => int64ToNumber("9007199254740993")).toThrow(RangeError);
  });

  it.each(["", "12.5", "1e3", " 1", "abc"])("rejects %j", (value) => {
    expect(() => int64ToNumber(value)).toThrow(RangeError);
  });
});
