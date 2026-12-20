import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { SiteHeader } from "./site-header";

describe("SiteHeader", () => {
  it("links the store name to the home page", () => {
    render(<SiteHeader />);

    expect(screen.getByRole("link", { name: "Merch Store" })).toHaveAttribute(
      "href",
      "/",
    );
  });

  it("shows the account area it is given", () => {
    render(<SiteHeader account={<button type="button">Log in</button>} />);

    expect(
      screen
        .getByRole("banner")
        .contains(screen.getByRole("button", { name: "Log in" })),
    ).toBe(true);
  });
});
