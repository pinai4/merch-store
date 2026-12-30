# 0023. Guest and user carts

Status: accepted. Amends [0008](0008-authentication-model.md).

## Context

ADR 0008 gives guests an anonymous session id and a cart in Redis, and merges the guest cart into the user's cart at checkout, where a login is required. It does not say how the API tells a guest from a user, where the id comes from or what the merge does when both carts have items. Merging only at checkout also means that a guest who logs in earlier no longer sees the items they have just added.

The cart is the first API that serves both guests and users. Until now a method is either public, and its token is not read, or it requires a token.

## Decision

- **One resource.** `/v1/cart` serves guests and users with the same methods. With an access token the cart belongs to the user, identified by the `sub` claim; without one it belongs to the guest whose id is in the `Guest-Id` header. When a request has both, the user's cart is used, and only the merge reads the header. A request with neither is an invalid argument.
- **Guest id.** A random UUID created by the Next.js server and kept in an httpOnly cookie; the server sends it to the API as `Guest-Id`. It replaces the anonymous session id of ADR 0008. Whoever knows the id can use the cart, so it is handled as a secret: it does not appear in URLs or logs.
- **Optional token.** On the cart methods other than the merge, a missing token means a guest. A token that is present must be valid: an invalid or expired one is an error (401) and never turns the request into one of a guest. Envoy and the service both apply this rule, as they do for required tokens. The merge requires a token.
- **Merge at every login.** After each login the Next.js server asks `cart` to merge the guest cart into the user's cart. This replaces the merge at checkout of ADR 0008. Checkout still requires a login, so a guest who starts a checkout gets the same merge, and the merged cart is shown before the order is placed.
- **Limits.** A cart holds at most 50 different SKUs and at most 99 units of each. Adding or setting more is an error and leaves the cart unchanged.
- **Merge rules.**
  - The quantities of a SKU that is in both carts are added up, to at most 99.
  - All SKUs of the user's cart stay. Those of the guest are added in their order while there is room.
  - What exceeds the limits is dropped without an error.
  - The guest cart is deleted in the same atomic operation, so a repeated merge changes nothing. A missing or expired guest cart is not an error.

Everything else in ADR 0008 is unchanged.

## Alternatives

- **Separate methods or paths for guests** (`/v1/guest-carts/{id}`). Each route would have a fixed token rule, and Envoy would need no optional token. But every cart method would exist twice with the same behaviour, the client would choose between them on every call, and the id would be in the URL and so in access logs.
- **Treating an invalid token as no token.** The request would succeed, but a user whose token has expired would silently read and change another cart. An error shows the client that the token has to be refreshed.
- **Merging only at checkout.** Fewer merges, but the items seem lost after a login, and the cart changes just before the order.
- **The larger quantity instead of the sum, or the newer cart instead of a merge.** Neither counts an item twice when it was meant once, but both drop items without telling the user. An extra unit is visible in the cart and easy to correct.
- **Failing the merge when a limit is exceeded.** Nothing would be dropped silently, but the user would have to repair two carts right after a login.
- **An anonymous user in Keycloak for every guest.** Every request would have a token and there would be one kind of owner, but every visitor with a cart would become an account to create and clean up.

## Consequences

- `platform/auth` and Envoy get a third kind of access rule next to public and required: an optional token.
- The cart API cannot tell a guest id created by the marketplace from any other UUID. A client can create carts under ids of its own; the limits and the expiry of guest carts ([0024](0024-carts-in-redis.md)) bound the size and the lifetime of each one, not their number.
- A guest who loses the cookie loses the cart.
- A login can raise quantities, for example when the user added the same item as a guest and before in the account. The cart page and the checkout show the result.
- A merge is a separate call after the login, so it can fail while the login succeeds. The guest cart is then still there, and the merge can be repeated safely.
