// Package auth checks the Keycloak access tokens of incoming gRPC calls and
// the role that each method requires. Envoy checks tokens at the edge; every
// service checks them again with this package (docs/architecture/README.md
// §5.4, ADR 0008).
//
// The service embeds [Config] with the AUTH_ prefix, so the variables are
// AUTH_ISSUER_URL, AUTH_AUDIENCE, AUTH_JWKS_URL and
// AUTH_JWKS_REFRESH_INTERVAL in every service. It keeps a [Policy] with a
// rule for every method it serves, passes [UnaryInterceptor] to grpcx and
// checks the policy against the registered services before serving:
//
//	var policy = auth.Policy{
//		"/merch.catalog.v1.CatalogService/ListProducts":   auth.Public(),
//		"/merch.catalog.v1.CatalogAdminService/AddProduct": auth.Role("admin"),
//	}
//
// A method that serves guests and users has the rule [OptionalRole]:
//
//	"/merch.cart.v1.CartService/GetCart": auth.OptionalRole("customer"),
//
// The service wires the policy at startup:
//
//	func main() {
//		// ... config, logger, closer, otel
//		verifier, err := auth.NewVerifier(ctx, cfg.Auth, log)
//		// ...
//		srv := grpcx.NewServer(cfg.GRPC, log, grpcx.WithUnaryInterceptors(auth.UnaryInterceptor(verifier, policy)))
//		catalogv1.RegisterCatalogServiceServer(srv.GRPC(), handler)
//		if err := policy.Check(srv.GRPC().GetServiceInfo()); err != nil {
//			// stop: a method has no rule
//		}
//		// ... srv.Serve
//	}
//
// A handler of a protected method reads the caller with [FromContext].
// In a method with [OptionalRole], FromContext returns false for a guest.
//
// # Tokens
//
// A token is accepted when it is signed with RS256 by a key of the realm's
// JWK Set, its iss is [Config.IssuerURL], its aud contains
// [Config.Audience], it has not expired and it has a sub claim. The roles
// are the realm roles of the realm_access.roles claim; client roles are
// not read. There is no clock skew allowance.
//
// The JWK Set is cached. It is fetched at startup, every
// [Config.JWKSRefreshInterval] and, at most once in five minutes, when a
// token names a key id that is not in the cache, so a key that Keycloak
// rotates in is picked up at once. Each fetch replaces the cache, so a key
// removed from the set is no longer accepted.
//
// # Errors
//
// A missing, malformed or rejected token fails with Unauthenticated; a
// valid token without the required role and a method without a rule fail
// with PermissionDenied. With [OptionalRole] only a call without an
// authorization header passes without a token; a header that is present is
// checked in the same way, so a rejected token is never treated as a guest.
//
// Only unary calls are checked. Streaming calls, such as health Watch and
// reflection, are not intercepted, so [Policy.Check] accepts only
// [Public] for a streaming method; health and reflection are public by
// default.
package auth
