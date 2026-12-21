import { render, screen } from "@testing-library/react";
import { expect, it } from "vitest";

import LoginErrorPage from "./page";

it("explains the failure and offers to log in again", () => {
  render(<LoginErrorPage />);

  expect(
    screen.getByRole("heading", { level: 1, name: "Login failed" }),
  ).toBeInTheDocument();
  expect(screen.getByRole("link", { name: "Log in again" })).toHaveAttribute(
    "href",
    "/api/auth/login",
  );
});
