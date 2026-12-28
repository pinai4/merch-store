/** Home page of the marketplace: the header and the list of products. */
export class HomePage {
  /** @param {import("@playwright/test").Page} page */
  constructor(page) {
    this.page = page;

    const header = page.getByRole("banner");
    this.logInLink = header.getByRole("link", { name: "Log in" });
    this.logOutButton = header.getByRole("button", { name: "Log out" });

    /** Cards of the products: list items with a title. */
    this.products = page
      .getByRole("main")
      .getByRole("listitem")
      .filter({ has: page.getByRole("heading", { level: 2, name: /\S/ }) });
    /** Cards that also show a price, for example "from $14.50". */
    this.productsWithPrice = this.products.filter({
      hasText: /from \$\d[\d,]*\.\d{2}/,
    });
  }

  async open() {
    await this.page.goto("/");
  }

  /**
   * The name of the logged-in user in the header.
   *
   * @param {string} name
   */
  userName(name) {
    return this.page.getByRole("banner").getByText(name, { exact: true });
  }
}
