import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { ProductList } from "./product-list";

const products = [
  { id: "1", title: "Gopher Mug", variants: [{ priceCents: "1450" }] },
  { id: "2", title: "Gopher Pen", variants: [{ priceCents: "350" }] },
];

describe("ProductList", () => {
  it("shows a card per product and links to the next page", () => {
    render(
      <ProductList
        page={{ status: "ok", products, nextPageToken: "a+b/c=" }}
      />,
    );

    expect(screen.getAllByRole("listitem")).toHaveLength(2);
    expect(screen.getByRole("link", { name: "Next page" })).toHaveAttribute(
      "href",
      "/?pageToken=a%2Bb%2Fc%3D",
    );
  });

  it("shows no link on the last page", () => {
    render(<ProductList page={{ status: "ok", products }} />);

    expect(screen.queryByRole("link")).not.toBeInTheDocument();
  });

  it("shows the empty state", () => {
    render(<ProductList page={{ status: "ok", products: [] }} />);

    expect(
      screen.getByText("There are no products to show."),
    ).toBeInTheDocument();
    expect(screen.queryByRole("list")).not.toBeInTheDocument();
  });

  it.each([
    [undefined, "/"],
    ["abc", "/?pageToken=abc"],
  ])(
    "offers to load the same page again when the catalog is unavailable (token %s)",
    (pageToken, href) => {
      render(
        <ProductList page={{ status: "unavailable" }} pageToken={pageToken} />,
      );

      expect(screen.getByText(/Products are unavailable/)).toBeInTheDocument();
      expect(screen.getByRole("link", { name: "Try again" })).toHaveAttribute(
        "href",
        href,
      );
    },
  );

  it("links to the first page when the page token is invalid", () => {
    render(
      <ProductList page={{ status: "invalid-page-token" }} pageToken="bad" />,
    );

    expect(
      screen.getByRole("link", { name: "Go to the first page" }),
    ).toHaveAttribute("href", "/");
  });
});
