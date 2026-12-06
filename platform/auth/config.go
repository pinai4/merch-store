package auth

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// Config is the authentication section of a service's configuration. The
// service embeds it with envPrefix:"AUTH_".
type Config struct {
	// IssuerURL is the issuer of the accepted tokens: the URL of the
	// Keycloak realm without a trailing slash, such as
	// http://localhost:8080/realms/merch. The iss claim must be equal to it.
	IssuerURL string `env:"ISSUER_URL,required"`
	// Audience must be one of the values of the aud claim.
	Audience string `env:"AUDIENCE,required"`
	// JWKSURL is the URL of the JWK Set with the signing keys. Empty means
	// the Keycloak endpoint of IssuerURL, see [Config.JWKSEndpoint]. Set it
	// when the service reaches Keycloak at another address than the one in
	// the tokens, as inside a cluster.
	JWKSURL string `env:"JWKS_URL"`
	// JWKSRefreshInterval is how often the JWK Set is fetched again. A token
	// signed with a key that is not in the cached set also triggers a fetch.
	JWKSRefreshInterval time.Duration `env:"JWKS_REFRESH_INTERVAL" envDefault:"1h"`
}

// Validate reports URLs that are not absolute http or https URLs, an
// issuer URL that ends with a slash, an empty audience and a refresh
// interval that is not positive. config.Load calls it after parsing
// and adds the section prefix to the messages.
func (c Config) Validate() error {
	var errs []error
	if err := checkURL(c.IssuerURL); err != nil {
		errs = append(errs, fmt.Errorf("ISSUER_URL: %w", err))
	} else if strings.HasSuffix(c.IssuerURL, "/") {
		// The iss claim is compared as a string, and Keycloak's has no
		// trailing slash.
		errs = append(errs, fmt.Errorf("ISSUER_URL: must not end with /, got %q", c.IssuerURL))
	}
	if c.Audience == "" {
		errs = append(errs, errors.New("AUDIENCE: must not be empty"))
	}
	if c.JWKSURL != "" {
		if err := checkURL(c.JWKSURL); err != nil {
			errs = append(errs, fmt.Errorf("JWKS_URL: %w", err))
		}
	}
	if c.JWKSRefreshInterval <= 0 {
		errs = append(errs, fmt.Errorf("JWKS_REFRESH_INTERVAL: must be positive, got %s", c.JWKSRefreshInterval))
	}
	return errors.Join(errs...)
}

// JWKSEndpoint returns [Config.JWKSURL] or, when it is empty, the JWK Set
// endpoint of the Keycloak realm at [Config.IssuerURL].
func (c Config) JWKSEndpoint() string {
	if c.JWKSURL != "" {
		return c.JWKSURL
	}
	return c.IssuerURL + "/protocol/openid-connect/certs"
}

func checkURL(s string) error {
	u, err := url.Parse(s)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("must be an absolute http or https URL, got %q", s)
	}
	return nil
}
