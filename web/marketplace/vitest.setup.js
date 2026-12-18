import "@testing-library/jest-dom/vitest";
import { cleanup } from "@testing-library/react";
import { afterEach, vi } from "vitest";

// The server-only package throws outside a React Server Components build;
// tests import server modules directly.
vi.mock("server-only", () => ({}));

afterEach(() => {
  cleanup();
});
