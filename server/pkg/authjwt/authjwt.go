// Package authjwt checks JWTs against a JWKS: signature, expiry, issuer and audience.
// It knows nothing about Snipple.
package authjwt

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/lestrrat-go/httprc/v3"
	"github.com/lestrrat-go/jwx/v3/jwk"
	"github.com/lestrrat-go/jwx/v3/jwt"
	"github.com/samber/lo"
)

// ErrInvalid is wrapped by every verification failure.
var ErrInvalid = errors.New("invalid token")

// Config says whose tokens to accept. Refresh is how often the JWKS is fetched again.
type Config struct {
	Issuer    string
	JWKSURL   string
	Audiences []string
	Refresh   time.Duration
}

// Claims is what the block reads from a verified token; Raw has every claim.
type Claims struct {
	Subject  string
	Issuer   string
	Audience []string
	ClientID string
	Role     string
	Email    string
	Expiry   time.Time
	Raw      map[string]json.RawMessage
}

// Verifier checks tokens against a cached JWKS.
type Verifier struct {
	cfg Config
	set jwk.Set
}

// New fetches the JWKS once and keeps it fresh until ctx ends.
func New(ctx context.Context, cfg Config) (*Verifier, error) {
	cache, err := jwk.NewCache(ctx, httprc.NewClient())
	if err != nil {
		return nil, fmt.Errorf("jwks cache: %w", err)
	}

	if err := cache.Register(ctx, cfg.JWKSURL, jwk.WithConstantInterval(cfg.Refresh)); err != nil {
		return nil, fmt.Errorf("register jwks %s: %w", cfg.JWKSURL, err)
	}

	set, err := cache.CachedSet(cfg.JWKSURL)
	if err != nil {
		return nil, fmt.Errorf("cached jwks: %w", err)
	}

	return &Verifier{cfg: cfg, set: set}, nil
}

// Verify returns the claims of token, or an error wrapping ErrInvalid.
func (v *Verifier) Verify(_ context.Context, token string) (Claims, error) {
	parsed, err := jwt.Parse([]byte(token), jwt.WithKeySet(v.set), jwt.WithIssuer(v.cfg.Issuer), jwt.WithValidate(true))
	if err != nil {
		return Claims{}, fmt.Errorf("%w: %w", ErrInvalid, err)
	}

	audience, _ := parsed.Audience()
	if !lo.Some(v.cfg.Audiences, audience) {
		return Claims{}, fmt.Errorf("%w: audience", ErrInvalid)
	}

	encoded, err := json.Marshal(parsed)
	if err != nil {
		return Claims{}, fmt.Errorf("%w: %w", ErrInvalid, err)
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &raw); err != nil {
		return Claims{}, fmt.Errorf("%w: %w", ErrInvalid, err)
	}

	subject, _ := parsed.Subject()
	issuer, _ := parsed.Issuer()
	expiry, _ := parsed.Expiration()

	return Claims{
		Subject: subject, Issuer: issuer, Audience: audience, Expiry: expiry, Raw: raw,
		ClientID: stringClaim(raw, "client_id"), Role: stringClaim(raw, "role"), Email: stringClaim(raw, "email"),
	}, nil
}

func stringClaim(raw map[string]json.RawMessage, name string) string {
	var s string

	_ = json.Unmarshal(raw[name], &s)

	return s
}
