package auth_test

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"log/slog"
	"math/big"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pinai4/merch-store/platform/auth"
)

const (
	testRealmPath = "/realms/merch"
	testAudience  = "catalog"
	testSubject   = "user-1"
)

// testIssuer plays Keycloak: it serves a JWK Set over HTTP and signs tokens
// with keys generated in the test.
type testIssuer struct {
	srv     *httptest.Server
	fetches atomic.Int32

	mu        sync.Mutex
	keys      map[string]*rsa.PrivateKey // every key by id, published or not
	published []string                   // ids of the keys in the JWK Set
	failing   bool                       // the endpoint answers 503
}

// newTestIssuer starts an issuer that publishes the key "k1".
func newTestIssuer(t *testing.T) *testIssuer {
	t.Helper()
	iss := &testIssuer{keys: map[string]*rsa.PrivateKey{}}
	iss.publish(t, "k1")

	mux := http.NewServeMux()
	mux.HandleFunc("GET "+testRealmPath+"/protocol/openid-connect/certs", iss.serveJWKS)
	iss.srv = httptest.NewServer(mux)
	t.Cleanup(iss.srv.Close)
	return iss
}

// publish replaces the JWK Set with the keys kids, generating the missing
// ones.
func (iss *testIssuer) publish(t *testing.T, kids ...string) {
	t.Helper()
	iss.mu.Lock()
	defer iss.mu.Unlock()
	for _, kid := range kids {
		if _, ok := iss.keys[kid]; !ok {
			key, err := rsa.GenerateKey(rand.Reader, 2048)
			require.NoError(t, err)
			iss.keys[kid] = key
		}
	}
	iss.published = kids
}

func (iss *testIssuer) setFailing(failing bool) {
	iss.mu.Lock()
	defer iss.mu.Unlock()
	iss.failing = failing
}

func (iss *testIssuer) serveJWKS(w http.ResponseWriter, _ *http.Request) {
	iss.fetches.Add(1)
	iss.mu.Lock()
	defer iss.mu.Unlock()
	if iss.failing {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	type jwk struct {
		Kty string `json:"kty"`
		Kid string `json:"kid"`
		Use string `json:"use"`
		Alg string `json:"alg"`
		N   string `json:"n"`
		E   string `json:"e"`
	}
	set := struct {
		Keys []jwk `json:"keys"`
	}{Keys: []jwk{}}
	for _, kid := range iss.published {
		pub := iss.keys[kid].PublicKey
		set.Keys = append(set.Keys, jwk{
			Kty: "RSA", Kid: kid, Use: "sig", Alg: "RS256",
			N: base64.RawURLEncoding.EncodeToString(pub.N.Bytes()),
			E: base64.RawURLEncoding.EncodeToString(big.NewInt(int64(pub.E)).Bytes()),
		})
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(set)
}

func (iss *testIssuer) issuerURL() string {
	return iss.srv.URL + testRealmPath
}

func (iss *testIssuer) config() auth.Config {
	return auth.Config{
		IssuerURL:           iss.issuerURL(),
		Audience:            testAudience,
		JWKSRefreshInterval: time.Hour,
	}
}

// claims returns the claims of a valid access token for testSubject with
// roles.
func (iss *testIssuer) claims(roles ...string) jwt.MapClaims {
	now := time.Now()
	return jwt.MapClaims{
		"iss":          iss.issuerURL(),
		"aud":          []string{testAudience, "account"},
		"sub":          testSubject,
		"iat":          now.Unix(),
		"exp":          now.Add(5 * time.Minute).Unix(),
		"realm_access": map[string]any{"roles": roles},
	}
}

// sign signs claims with RS256 and the key kid, which need not be published.
func (iss *testIssuer) sign(t *testing.T, kid string, claims jwt.MapClaims) string {
	t.Helper()
	iss.mu.Lock()
	key, ok := iss.keys[kid]
	iss.mu.Unlock()
	if !ok {
		var err error
		key, err = rsa.GenerateKey(rand.Reader, 2048)
		require.NoError(t, err)
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	tok.Header["kid"] = kid
	s, err := tok.SignedString(key)
	require.NoError(t, err)
	return s
}

func newVerifier(t *testing.T, cfg auth.Config) *auth.Verifier {
	t.Helper()
	v, err := auth.NewVerifier(t.Context(), cfg, slog.New(slog.DiscardHandler))
	require.NoError(t, err)
	return v
}

func TestVerify(t *testing.T) {
	iss := newTestIssuer(t)
	v := newVerifier(t, iss.config())

	// otherKey signs with a key that has the published id "k1" but is not
	// the published key.
	otherKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	tests := []struct {
		name  string
		token func() string
	}{
		{"expired", func() string {
			c := iss.claims("customer")
			c["exp"] = time.Now().Add(-time.Minute).Unix()
			return iss.sign(t, "k1", c)
		}},
		{"without exp", func() string {
			c := iss.claims("customer")
			delete(c, "exp")
			return iss.sign(t, "k1", c)
		}},
		{"wrong issuer", func() string {
			c := iss.claims("customer")
			c["iss"] = "http://other.example/realms/merch"
			return iss.sign(t, "k1", c)
		}},
		{"wrong audience", func() string {
			c := iss.claims("customer")
			c["aud"] = "orders"
			return iss.sign(t, "k1", c)
		}},
		{"without sub", func() string {
			c := iss.claims("customer")
			delete(c, "sub")
			return iss.sign(t, "k1", c)
		}},
		{"signed by another key with a known kid", func() string {
			tok := jwt.NewWithClaims(jwt.SigningMethodRS256, iss.claims("customer"))
			tok.Header["kid"] = "k1"
			s, err := tok.SignedString(otherKey)
			require.NoError(t, err)
			return s
		}},
		{"alg none", func() string {
			tok := jwt.NewWithClaims(jwt.SigningMethodNone, iss.claims("customer"))
			tok.Header["kid"] = "k1"
			s, err := tok.SignedString(jwt.UnsafeAllowNoneSignatureType)
			require.NoError(t, err)
			return s
		}},
		{"malformed", func() string { return "not-a-jwt" }},
	}
	for _, tt := range tests {
		t.Run(tt.name+" is rejected", func(t *testing.T) {
			_, err := v.Verify(t.Context(), tt.token())
			assert.Error(t, err)
		})
	}

	t.Run("valid token", func(t *testing.T) {
		id, err := v.Verify(t.Context(), iss.sign(t, "k1", iss.claims("customer", "admin")))
		require.NoError(t, err)
		assert.Equal(t, auth.Identity{Subject: testSubject, Roles: []string{"customer", "admin"}}, id)
	})
}

func TestVerifyKeyRotation(t *testing.T) {
	iss := newTestIssuer(t)
	v := newVerifier(t, iss.config())
	require.Equal(t, int32(1), iss.fetches.Load(), "the JWK Set is fetched at startup")

	iss.publish(t, "k2")

	_, err := v.Verify(t.Context(), iss.sign(t, "k2", iss.claims("customer")))
	require.NoError(t, err, "an unknown kid makes the verifier fetch the rotated set")
	assert.Equal(t, int32(2), iss.fetches.Load())

	_, err = v.Verify(t.Context(), iss.sign(t, "k1", iss.claims("customer")))
	require.Error(t, err, "a key removed from the set is no longer accepted")

	begin := time.Now()
	_, err = v.Verify(t.Context(), iss.sign(t, "k3", iss.claims("customer")))
	require.Error(t, err, "a kid that is in no set is rejected")
	assert.Equal(t, int32(2), iss.fetches.Load(), "fetches on an unknown kid are rate limited")
	assert.Less(t, time.Since(begin), time.Second, "a rate-limited fetch does not hold the call")
}

func TestVerifyRefreshInterval(t *testing.T) {
	iss := newTestIssuer(t)
	cfg := iss.config()
	cfg.JWKSRefreshInterval = 50 * time.Millisecond
	v := newVerifier(t, cfg)

	// Use up the fetch on an unknown kid, so only the interval can bring k2.
	_, err := v.Verify(t.Context(), iss.sign(t, "unknown", iss.claims("customer")))
	require.Error(t, err)

	iss.publish(t, "k2")
	token := iss.sign(t, "k2", iss.claims("customer"))
	assert.Eventually(t, func() bool {
		_, err := v.Verify(t.Context(), token)
		return err == nil
	}, 5*time.Second, 20*time.Millisecond)
}

func TestNewVerifierWithoutJWKS(t *testing.T) {
	iss := newTestIssuer(t)
	iss.setFailing(true)
	cfg := iss.config()
	cfg.JWKSRefreshInterval = 50 * time.Millisecond

	v := newVerifier(t, cfg) // does not fail: Keycloak may start later

	token := iss.sign(t, "k1", iss.claims("customer"))
	_, err := v.Verify(t.Context(), token)
	require.Error(t, err, "no keys, no valid tokens")

	iss.setFailing(false)
	assert.Eventually(t, func() bool {
		_, err := v.Verify(t.Context(), token)
		return err == nil
	}, 5*time.Second, 20*time.Millisecond, "the keys arrive with the next refresh")
}
