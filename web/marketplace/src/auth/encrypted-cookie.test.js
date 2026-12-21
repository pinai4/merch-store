// @vitest-environment node
import { afterEach, expect, it, vi } from "vitest";

afterEach(() => {
  vi.unstubAllEnvs();
  vi.resetModules();
});

it.each([
  ["http://localhost:3000", false],
  ["http://merch.localhost:8080", false],
  ["https://shop.example.com", true],
])("for %s sets Secure to %s", async (url, secure) => {
  vi.stubEnv("APP_URL", url);
  vi.resetModules();
  const { cookieAttributes } = await import("./encrypted-cookie");

  expect(cookieAttributes()).toEqual({
    httpOnly: true,
    sameSite: "lax",
    secure,
  });
});
