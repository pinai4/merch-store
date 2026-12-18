import { describe, expect, it } from "vitest";

import { parseEnv } from "./env";

const valid = {
  APP_URL: "http://merch.localhost:8080",
  API_URL: "http://api.merch.localhost:8080",
};

describe("parseEnv", () => {
  it("returns the configuration when every variable is valid", () => {
    expect(parseEnv({ ...valid, UNRELATED: "x" })).toEqual(valid);
  });

  it("names every missing variable", () => {
    expect(() => parseEnv({})).toThrow(
      "Invalid environment: APP_URL is not set; API_URL is not set.",
    );
  });

  it("treats an empty variable as missing", () => {
    expect(() => parseEnv({ ...valid, API_URL: "" })).toThrow(
      "API_URL is not set",
    );
  });

  it("names a variable that is not an http or https URL", () => {
    expect(() => parseEnv({ ...valid, APP_URL: "ftp://example.com" })).toThrow(
      /APP_URL: /,
    );
  });
});
