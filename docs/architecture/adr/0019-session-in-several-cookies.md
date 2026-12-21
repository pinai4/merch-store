# 0019. The web session keeps the ID token and may span several cookies

Status: accepted. Amends [0017](0017-frontend-stack.md).

## Context

ADR 0017 keeps the session of a web app in one encrypted httpOnly cookie. Browsers drop a cookie over 4096 bytes, so the `id_token` was left out to make the session fit.

That limit shaped the logout. Without `id_token_hint` Keycloak cannot tell that the logout request comes from the user's own application, so it asks for confirmation. A user who closes that page is logged out of the shop but not of Keycloak, and the next "Log in" lets them in without a password.

One cookie also leaves little room: the access and refresh tokens of the `merch` realm fill most of it, and a few more roles or claims would break the login.

## Decision

- The session holds the `id_token` next to the access and refresh tokens. The logout sends it to the end-session endpoint as `id_token_hint`, and Keycloak ends its session without a confirmation page.
- The session is encrypted as one JWE. `sessionStore` cuts the result into numbered cookies (`merch_session.0`, `merch_session.1`, …), each under 4096 bytes with its attributes. There are at most three; a larger session is an error.
- `sessionStore` stays the only module that knows about the cookies. It removes the parts left over from a longer session. Parts that are missing or do not belong together fail the authentication of the JWE and count as no session.

## Alternatives

- **One cookie without the `id_token` (0017).** Less code, but the confirmation page stays, and so does the risk of outgrowing the cookie.
- **Logout from the server with the refresh token.** Keycloak ends the session on a `POST` with the refresh token and the client credentials, so no `id_token` is needed. It is an extension of Keycloak, not part of OpenID Connect, and it does not solve the size of the session.
- **The `id_token` in a cookie of its own**, limited to the logout path. Standard, but the session would live in two independent values, and the first one could still outgrow its cookie.
- **Session in Redis.** No size limit, and sessions can be revoked. Still the evolution path of 0017: it replaces only `sessionStore`, and the logout does not change.

## Consequences

- The logout follows OpenID Connect RP-Initiated Logout and ends both sessions in one step.
- Every request to the web app carries more cookie data. The limit of three keeps it below the 16 KB of request headers that Node.js accepts by default.
- The `id_token`, which carries the user's name and email, is part of the logout URL. Access logs outside local development must not record the `id_token_hint` parameter.
- `next dev` sends the values that Server Components await to the browser as debug information for React DevTools, the decrypted session with its tokens included. Next.js has no setting that turns this off, only one that changes the channel. A production build sends nothing of it, so the rule that tokens never reach browser JavaScript holds for production builds, and `next dev` is used only with the local stack.
