import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { ProductCard } from "./product-card";

describe("ProductCard", () => {
  it("shows the title and the lowest variant price", () => {
    render(
      <ProductCard
        product={{
          id: "1",
          title: "Gopher Mug",
          variants: [{ priceCents: "1600" }, { priceCents: "1450" }],
        }}
      />,
    );

    expect(
      screen.getByRole("heading", { level: 2, name: "Gopher Mug" }),
    ).toBeInTheDocument();
    expect(screen.getByText("from $14.50")).toBeInTheDocument();
  });

  it("shows no price for a product without variants", () => {
    render(<ProductCard product={{ id: "1", title: "Gopher Mug" }} />);

    expect(screen.queryByText(/from/)).not.toBeInTheDocument();
  });
});
