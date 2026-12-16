package authjwttest

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/lestrrat-go/jwx/v3/jwa"
	"github.com/lestrrat-go/jwx/v3/jwk"
	"github.com/lestrrat-go/jwx/v3/jwt"

	"github.com/omkar273/snipple/server/pkg/authjwt"
)

const keyID = "k1"

type Signer struct {
	key    jwk.Key
	issuer string
}

func NewSigner(t *testing.T, issuer string) Signer {
	t.Helper()

	raw, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("authjwttest: generate key: %v", err)
	}

	key, err := jwk.Import(raw)
	if err != nil {
		t.Fatalf("authjwttest: import key: %v", err)
	}

	if err := key.Set(jwk.KeyIDKey, keyID); err != nil {
		t.Fatalf("authjwttest: key id: %v", err)
	}

	if err := key.Set(jwk.AlgorithmKey, jwa.ES256()); err != nil {
		t.Fatalf("authjwttest: key alg: %v", err)
	}

	return Signer{key: key, issuer: issuer}
}

func (s Signer) Verifier(t *testing.T, audiences ...string) *authjwt.Verifier {
	t.Helper()

	pub, err := s.key.PublicKey()
	if err != nil {
		t.Fatalf("authjwttest: public key: %v", err)
	}

	set := jwk.NewSet()
	if err := set.AddKey(pub); err != nil {
		t.Fatalf("authjwttest: key set: %v", err)
	}

	body, err := json.Marshal(set)
	if err != nil {
		t.Fatalf("authjwttest: marshal key set: %v", err)
	}

	jwks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(body) }))
	t.Cleanup(jwks.Close)

	v, err := authjwt.New(t.Context(), authjwt.Config{Issuer: s.issuer, JWKSURL: jwks.URL, Audiences: audiences, Refresh: time.Hour})
	if err != nil {
		t.Fatalf("authjwttest: verifier: %v", err)
	}

	if err := v.Ready(t.Context()); err != nil {
		t.Fatalf("authjwttest: ready: %v", err)
	}

	return v
}

func (s Signer) Sign(t *testing.T, claims map[string]string, exp time.Time) string {
	t.Helper()

	tok := jwt.New()
	if err := tok.Set(jwt.IssuerKey, s.issuer); err != nil {
		t.Fatalf("authjwttest: issuer: %v", err)
	}

	if err := tok.Set(jwt.ExpirationKey, exp); err != nil {
		t.Fatalf("authjwttest: expiry: %v", err)
	}

	for k, v := range claims {
		if err := tok.Set(k, v); err != nil {
			t.Fatalf("authjwttest: claim %s: %v", k, err)
		}
	}

	signed, err := jwt.Sign(tok, jwt.WithKey(jwa.ES256(), s.key))
	if err != nil {
		t.Fatalf("authjwttest: sign: %v", err)
	}

	return string(signed)
}
