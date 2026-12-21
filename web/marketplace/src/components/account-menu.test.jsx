import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { AccountMenu } from "./account-menu";

describe("AccountMenu", () => {
  it("offers a guest to log in", () => {
    render(<AccountMenu />);

    expect(screen.getByRole("link", { name: "Log in" })).toHaveAttribute(
      "href",
      "/api/auth/login",
    );
    expect(screen.queryByRole("button", { name: "Log out" })).toBeNull();
  });

  it("shows a logged-in user their name and a logout form", () => {
    render(<AccountMenu userName="Dev Customer" />);

    expect(screen.getByText("Dev Customer")).toBeInTheDocument();
    expect(screen.queryByRole("link", { name: "Log in" })).toBeNull();
    const form = screen
      .getByRole("button", { name: "Log out" })
      .closest("form");
    expect(form).toHaveAttribute("action", "/api/auth/logout");
    expect(form).toHaveAttribute("method", "post");
  });
});
