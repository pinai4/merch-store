/** Login page of Keycloak, where the marketplace sends a guest to log in. */
export class KeycloakLoginPage {
  /** @param {import("@playwright/test").Page} page */
  constructor(page) {
    this.username = page.getByRole("textbox", { name: "Username or email" });
    this.password = page.getByRole("textbox", { name: "Password" });
    this.signInButton = page.getByRole("button", { name: "Sign In" });
  }

  /**
   * @param {string} username
   * @param {string} password
   */
  async logIn(username, password) {
    await this.username.fill(username);
    await this.password.fill(password);
    await this.signInButton.click();
  }
}
