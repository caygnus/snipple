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
	"go.uber.org/fx"
)

var ErrInvalid = errors.New("invalid token")

type Config struct {
	Issuer    string
	JWKSURL   string
	Audiences []string
	Refresh   time.Duration
}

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

type Verifier struct {
	cfg   Config
	cache *jwk.Cache
	set   jwk.Set
}

func New(ctx context.Context, cfg Config) (*Verifier, error) {
	cache, err := jwk.NewCache(ctx, httprc.NewClient())
	if err != nil {
		return nil, fmt.Errorf("jwks cache: %w", err)
	}

	if err := cache.Register(ctx, cfg.JWKSURL, jwk.WithConstantInterval(cfg.Refresh), jwk.WithWaitReady(false)); err != nil {
		return nil, fmt.Errorf("register jwks %s: %w", cfg.JWKSURL, err)
	}

	set, err := cache.CachedSet(cfg.JWKSURL)
	if err != nil {
		return nil, fmt.Errorf("cached jwks: %w", err)
	}

	return &Verifier{cfg: cfg, cache: cache, set: set}, nil
}

func (v *Verifier) Ready(ctx context.Context) error {
	resource, err := v.cache.LookupResource(ctx, v.cfg.JWKSURL)
	if err != nil {
		return fmt.Errorf("lookup jwks: %w", err)
	}

	if err := resource.Ready(ctx); err != nil {
		return fmt.Errorf("fetch jwks %s: %w", v.cfg.JWKSURL, err)
	}

	return nil
}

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

func Module() fx.Option {
	return fx.Provide(func(lc fx.Lifecycle, cfg Config) (*Verifier, error) {
		ctx, cancel := context.WithCancel(context.Background())
		lc.Append(fx.Hook{OnStop: func(context.Context) error {
			cancel()

			return nil
		}})

		return New(ctx, cfg)
	})
}
