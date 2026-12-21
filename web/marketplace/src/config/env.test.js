import { describe, expect, it } from "vitest";

import { parseEnv } from "./env";

const valid = {
  APP_URL: "http://merch.localhost:8080",
  API_URL: "http://api.merch.localhost:8080",
  AUTH_ISSUER_URL: "http://auth.merch.localhost:8080/realms/merch",
  AUTH_CLIENT_ID: "marketplace",
  AUTH_CLIENT_SECRET: "secret",
  SESSION_KEY: "A".repeat(43),
};

describe("parseEnv", () => {
  it("returns the configuration when every variable is valid", () => {
    expect(parseEnv({ ...valid, UNRELATED: "x" })).toEqual(valid);
  });

  it("names every missing variable", () => {
    expect(() => parseEnv({})).toThrow(
      "Invalid environment: APP_URL is not set; API_URL is not set; " +
        "AUTH_ISSUER_URL is not set; AUTH_CLIENT_ID is not set; " +
        "AUTH_CLIENT_SECRET is not set; SESSION_KEY is not set.",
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

  it.each(["APP_URL", "AUTH_ISSUER_URL"])(
    "requires https for %s outside localhost",
    (name) => {
      expect(() =>
        parseEnv({ ...valid, [name]: "http://shop.example.com" }),
      ).toThrow(`${name}: must use https outside localhost`);
      expect(() =>
        parseEnv({ ...valid, [name]: "https://shop.example.com" }),
      ).not.toThrow();
    },
  );

  it("does not take a host that only starts with localhost for local", () => {
    expect(() =>
      parseEnv({ ...valid, APP_URL: "http://localhost.example.com" }),
    ).toThrow("APP_URL: must use https outside localhost");
  });

  it("rejects a session key of the wrong length without printing it", () => {
    expect(() => parseEnv({ ...valid, SESSION_KEY: "too-short" })).toThrow(
      "SESSION_KEY: must be 32 bytes in base64url without padding. See",
    );
  });
});
