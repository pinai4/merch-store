import { expect, test } from "@playwright/test";

import { HomePage } from "./pages/home-page.js";
import { KeycloakLoginPage } from "./pages/keycloak-login-page.js";

// A dev user of the realm (deploy/keycloak/merch-users-0.json).
const customer = {
  username: "customer",
  password: "customer",
  name: "Dev Customer",
};

// The purchase scenario of docs/architecture/README.md §13. Every phase adds
// its steps to this test.
test("a customer buys a product", async ({ page }) => {
  const home = new HomePage(page);
  const login = new KeycloakLoginPage(page);

  await test.step("a guest sees products", async () => {
    await home.open();
    await expect(home.logInLink).toBeVisible();
    await expect(home.products.first()).toBeVisible();
  });

  await test.step("the guest logs in", async () => {
    await home.logInLink.click();
    await login.logIn(customer.username, customer.password);
  });

  // The catalog is public, so only this step proves that the login worked.
  await test.step("the header shows the customer", async () => {
    await expect(home.userName(customer.name)).toBeVisible();
    await expect(home.logOutButton).toBeVisible();
  });

  await test.step("the customer sees products with a title and a price", async () => {
    await expect(home.productsWithPrice.first()).toBeVisible();
  });
});
