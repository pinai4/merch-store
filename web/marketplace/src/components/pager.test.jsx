import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { Pager } from "./pager";

/** @returns {[string | null, string | null][]} Text and target of every link. */
function links() {
  return screen
    .queryAllByRole("link")
    .map((link) => [link.textContent, link.getAttribute("href")]);
}

describe("Pager", () => {
  it("links only to the next page on the first page", () => {
    render(<Pager pageNumber={1} pageCount={8} />);

    expect(screen.getByText("Page 1 of 8")).toBeInTheDocument();
    expect(links()).toEqual([["Next", "/?page=2"]]);
  });

  it("links to both neighbours on a middle page", () => {
    render(<Pager pageNumber={3} pageCount={8} />);

    expect(screen.getByText("Page 3 of 8")).toBeInTheDocument();
    expect(links()).toEqual([
      ["Previous", "/?page=2"],
      ["Next", "/?page=4"],
    ]);
  });

  it("links only to the previous page on the last page", () => {
    render(<Pager pageNumber={8} pageCount={8} />);

    expect(screen.getByText("Page 8 of 8")).toBeInTheDocument();
    expect(links()).toEqual([["Previous", "/?page=7"]]);
  });

  it("leads from the second page to the home page", () => {
    render(<Pager pageNumber={2} pageCount={2} />);

    expect(links()).toEqual([["Previous", "/"]]);
  });

  it("renders nothing when there is only one page", () => {
    const { container } = render(<Pager pageNumber={1} pageCount={1} />);

    expect(container).toBeEmptyDOMElement();
  });
});
