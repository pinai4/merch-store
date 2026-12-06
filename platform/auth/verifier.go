package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/golang-jwt/jwt/v5"
)

const (
	// jwksTimeout limits one fetch of the JWK Set.
	jwksTimeout = 10 * time.Second
	// unknownKeyWaitMax limits how long a verification waits for the rate
	// limiter of the fetch on an unknown key id. A wait that would be longer
	// fails at once, so a token with an unknown key id does not hold a call.
	unknownKeyWaitMax = 10 * time.Second
)

// Identity is the authenticated caller of a request.
type Identity struct {
	// Subject is the sub claim: the Keycloak user id, or the id of the
	// service account of a client-credentials token.
	Subject string
	// Roles are the realm roles of the realm_access.roles claim.
	Roles []string
}

// Verifier checks Keycloak access tokens against the signing keys of the
// realm. Create it with [NewVerifier].
type Verifier struct {
	keys   keyfunc.Keyfunc
	parser *jwt.Parser
	log    *slog.Logger
}

// NewVerifier fetches the JWK Set from [Config.JWKSEndpoint] and returns a
// verifier that keeps it up to date until ctx is done.
//
// It does not fail when the JWK Set cannot be fetched: it logs the error to
// log and returns, so a service can start before Keycloak. Until the keys
// arrive, every token is rejected. The set is fetched again every
// [Config.JWKSRefreshInterval] and when a token names a key id that is not
// in the cached set, at most once in five minutes.
func NewVerifier(ctx context.Context, cfg Config, log *slog.Logger) (*Verifier, error) {
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("auth: invalid Config: %w", err)
	}
	keys, err := keyfunc.NewDefaultOverrideCtx(ctx, []string{cfg.JWKSEndpoint()}, keyfunc.Override{
		HTTPTimeout:      jwksTimeout,
		RateLimitWaitMax: unknownKeyWaitMax,
		RefreshInterval:  cfg.JWKSRefreshInterval,
		RefreshErrorHandlerFunc: func(u string) func(context.Context, error) {
			return func(ctx context.Context, err error) {
				log.ErrorContext(ctx, "fetch jwks", "url", u, "err", err)
			}
		},
	})
	if err != nil {
		return nil, fmt.Errorf("auth: jwks: %w", err)
	}
	parser := jwt.NewParser(
		jwt.WithValidMethods([]string{jwt.SigningMethodRS256.Alg()}),
		jwt.WithIssuer(cfg.IssuerURL),
		jwt.WithAudience(cfg.Audience),
		jwt.WithExpirationRequired(),
	)
	return &Verifier{keys: keys, parser: parser, log: log}, nil
}

// keycloakClaims are the claims of a Keycloak access token that Verify reads.
type keycloakClaims struct {
	jwt.RegisteredClaims
	RealmAccess struct {
		Roles []string `json:"roles"`
	} `json:"realm_access"`
}

// Verify checks the signature of token, its issuer, audience and expiry,
// and returns the caller it identifies. The signature must be RS256 with a
// key of the JWK Set; the exp and sub claims are required. ctx limits the
// fetch of the JWK Set that a token with an unknown key id triggers.
func (v *Verifier) Verify(ctx context.Context, token string) (Identity, error) {
	var claims keycloakClaims
	if _, err := v.parser.ParseWithClaims(token, &claims, v.keys.KeyfuncCtx(ctx)); err != nil {
		return Identity{}, fmt.Errorf("auth: verify token: %w", err)
	}
	if claims.Subject == "" {
		return Identity{}, errors.New("auth: verify token: no sub claim")
	}
	return Identity{Subject: claims.Subject, Roles: claims.RealmAccess.Roles}, nil
}
