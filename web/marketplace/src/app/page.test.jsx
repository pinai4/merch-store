import { render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import HomePage from "./page";

// The async component inside Suspense renders only on the server; here the
// catalog never answers, so the page stays at its fallback.
const { listProducts } = vi.hoisted(() => ({
  listProducts: vi.fn(() => new Promise(() => {})),
}));
vi.mock("@/catalog/list-products", () => ({ listProducts }));

describe("HomePage", () => {
  it("shows the heading while the products load", async () => {
    render(await HomePage({ searchParams: Promise.resolve({}) }));

    expect(
      screen.getByRole("heading", { level: 1, name: "Products" }),
    ).toBeInTheDocument();
    expect(screen.getByRole("status")).toHaveTextContent("Loading…");
  });

  it("requests the page of products named in the URL", async () => {
    render(
      await HomePage({ searchParams: Promise.resolve({ pageToken: "abc" }) }),
    );

    expect(listProducts).toHaveBeenLastCalledWith("abc");
  });
});
