import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import HomePage from "./page";

describe("HomePage", () => {
  it("shows the shop name as the main heading", () => {
    render(<HomePage />);

    expect(
      screen.getByRole("heading", { level: 1, name: "Merch Store" }),
    ).toBeInTheDocument();
  });

  it("shows the placeholder card with a link styled as a UI button", () => {
    render(<HomePage />);

    expect(
      screen.getByRole("heading", { level: 2, name: "Coming soon" }),
    ).toBeInTheDocument();
    const link = screen.getByRole("link", { name: "Browse products" });
    expect(link).toHaveAttribute("href", "/");
    expect(link).toHaveAttribute("data-slot", "button");
  });
});
