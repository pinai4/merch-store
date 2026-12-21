/** Starts the login. Link to it with `<a>`: `<Link>` would prefetch it. */
export const LOGIN_PATH = "/api/auth/login";

/** Redirect URI registered for the client in Keycloak. */
export const CALLBACK_PATH = "/api/auth/callback/keycloak";

/** Ends the session; accepts only POST. */
export const LOGOUT_PATH = "/api/auth/logout";

export const LOGIN_ERROR_PATH = "/login-error";
