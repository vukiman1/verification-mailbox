package access

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
)

const (
	testAudience = "mailbox-audience"
	testKeyID    = "test-key"
)

func TestVerifyAcceptsOnlyTokensIssuedForThisApplication(t *testing.T) {
	t.Parallel()

	trustedKey := newKey(t)
	issuer := newIssuer(t, trustedKey)
	valid := jwt.Claims{Issuer: issuer, Audience: jwt.Audience{testAudience}, Expiry: jwt.NewNumericDate(time.Now().Add(time.Hour))}
	otherAudience, otherIssuer, expired := valid, valid, valid
	otherAudience.Audience = jwt.Audience{"another-application"}
	otherIssuer.Issuer = "https://attacker.example.com"
	expired.Expiry = jwt.NewNumericDate(time.Now().Add(-time.Hour))

	cases := map[string]struct {
		token    string
		accepted bool
	}{
		"valid token":         {sign(t, trustedKey, valid), true},
		"another application": {sign(t, trustedKey, otherAudience), false},
		"another issuer":      {sign(t, trustedKey, otherIssuer), false},
		"expired":             {sign(t, trustedKey, expired), false},
		"untrusted key":       {sign(t, newKey(t), valid), false},
		"not a token":         {"garbage", false},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			err := NewVerifier(context.Background(), issuer, testAudience).Verify(context.Background(), testCase.token)
			if (err == nil) != testCase.accepted {
				t.Fatalf("expected accepted=%t, got error %v", testCase.accepted, err)
			}
		})
	}
}

func newKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}

	return key
}

func newIssuer(t *testing.T, key *rsa.PrivateKey) string {
	t.Helper()

	keySet := jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: key.Public(), KeyID: testKeyID, Algorithm: string(jose.RS256), Use: "sig"}}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+certificatesPath, func(response http.ResponseWriter, _ *http.Request) {
		response.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(response).Encode(keySet)
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	return server.URL
}

func sign(t *testing.T, key *rsa.PrivateKey, claims jwt.Claims) string {
	t.Helper()

	options := (&jose.SignerOptions{}).WithHeader("kid", testKeyID)
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: key}, options)
	if err != nil {
		t.Fatalf("create signer: %v", err)
	}
	token, err := jwt.Signed(signer).Claims(claims).Serialize()
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}

	return token
}
