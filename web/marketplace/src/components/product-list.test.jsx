import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { ProductList } from "./product-list";

const products = [
  { id: "1", title: "Gopher Mug", variants: [{ priceCents: "1450" }] },
  { id: "2", title: "Gopher Pen", variants: [{ priceCents: "350" }] },
];

describe("ProductList", () => {
  it("shows a card per product and the pager", () => {
    render(
      <ProductList
        page={{ status: "ok", products, pageCount: 3 }}
        pageNumber={2}
      />,
    );

    expect(screen.getAllByRole("listitem")).toHaveLength(2);
    expect(screen.getByText("Page 2 of 3")).toBeInTheDocument();
  });

  it("shows no pager when there is only one page", () => {
    render(
      <ProductList
        page={{ status: "ok", products, pageCount: 1 }}
        pageNumber={1}
      />,
    );

    expect(screen.getAllByRole("listitem")).toHaveLength(2);
    expect(screen.queryByRole("navigation")).not.toBeInTheDocument();
  });

  it.each([1, 99])("shows the empty catalog on page %i", (pageNumber) => {
    render(
      <ProductList
        page={{ status: "ok", products: [], pageCount: 0 }}
        pageNumber={pageNumber}
      />,
    );

    expect(
      screen.getByText("There are no products to show."),
    ).toBeInTheDocument();
    expect(screen.queryByRole("list")).not.toBeInTheDocument();
    expect(screen.queryByRole("link")).not.toBeInTheDocument();
  });

  it("links to the first page from a page after the last one", () => {
    render(
      <ProductList
        page={{ status: "ok", products: [], pageCount: 2 }}
        pageNumber={99}
      />,
    );

    expect(
      screen.getByText("This page of products does not exist."),
    ).toBeInTheDocument();
    expect(
      screen.getByRole("link", { name: "Go to the first page" }),
    ).toHaveAttribute("href", "/");
    expect(screen.queryByRole("navigation")).not.toBeInTheDocument();
  });

  it.each([
    [1, "/"],
    [2, "/?page=2"],
  ])(
    "offers to load page %i again when the catalog is unavailable",
    (pageNumber, href) => {
      render(
        <ProductList
          page={{ status: "unavailable" }}
          pageNumber={pageNumber}
        />,
      );

      expect(screen.getByText(/Products are unavailable/)).toBeInTheDocument();
      expect(screen.getByRole("link", { name: "Try again" })).toHaveAttribute(
        "href",
        href,
      );
    },
  );
});
