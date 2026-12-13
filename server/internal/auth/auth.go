package auth

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/config"
	domain "github.com/omkar273/snipple/server/internal/domain/auth"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	"github.com/omkar273/snipple/server/pkg/authjwt"
)

type Kind int

const (
	KindApp Kind = iota
	KindMCP
)

const ClientIDClaim = "client_id"

type Verifier struct {
	jwt       *authjwt.Verifier
	users     domain.Repository
	seen      sync.Map
	logger    *zap.Logger
	publicURL string
}

func JWTConfig(cfg *config.Configuration) authjwt.Config {
	base := cfg.Supabase.URL + "/auth/v1"

	return authjwt.Config{
		Issuer: base, JWKSURL: base + "/.well-known/jwks.json", Audiences: []string{"authenticated"}, Refresh: 15 * time.Minute,
	}
}

func NewVerifier(lc fx.Lifecycle, cfg *config.Configuration, users domain.Repository, logger *zap.Logger) (*Verifier, error) {
	ctx, cancel := context.WithCancel(context.Background()) //nolint:forbidigo // the cache outlives start-up and stops with the app
	lc.Append(fx.Hook{OnStop: func(context.Context) error {
		cancel()

		return nil
	}})

	jwt, err := authjwt.New(ctx, JWTConfig(cfg))
	if err != nil {
		cancel()

		return nil, err //nolint:wrapcheck // authjwt names the failing step
	}

	return &Verifier{jwt: jwt, users: users, logger: logger, publicURL: cfg.Server.PublicURL}, nil
}

func (v *Verifier) Verify(ctx context.Context, bearer string, kind Kind) (uuid.UUID, error) {
	id, _, err := v.verify(ctx, bearer, kind)

	return id, err
}

func (v *Verifier) verify(ctx context.Context, bearer string, kind Kind) (uuid.UUID, string, error) {
	claims, err := v.jwt.Verify(ctx, bearer)
	if err != nil {
		return uuid.Nil, "", ierr.Wrap(err, ierr.CodeUnauthorized, "unauthorized")
	}

	userID, err := uuid.Parse(claims.Subject)
	if err != nil || claims.Role != "authenticated" {
		return uuid.Nil, "", ierr.New(ierr.CodeUnauthorized, "unauthorized")
	}

	if (kind == KindMCP) != (claims.ClientID != "") {
		return uuid.Nil, "", ierr.New(ierr.CodeUnauthorized, "unauthorized")
	}

	if err := v.ensureUser(ctx, userID, claims.Email); err != nil {
		return uuid.Nil, "", err
	}

	return userID, claims.ClientID, nil
}

func (v *Verifier) ensureUser(ctx context.Context, userID uuid.UUID, email string) error {
	if _, ok := v.seen.Load(userID); ok {
		return nil
	}

	if _, err := v.users.EnsureUser(ctx, domain.User{ID: userID, Email: email}); err != nil {
		return err //nolint:wrapcheck // the repository classifies its errors
	}

	v.seen.Store(userID, struct{}{})

	return nil
}

func (v *Verifier) Forget(userID uuid.UUID) { v.seen.Delete(userID) }

type (
	userKey   struct{}
	clientKey struct{}
)

func WithUserID(ctx context.Context, id uuid.UUID) context.Context {
	return context.WithValue(ctx, userKey{}, id)
}

func UserID(ctx context.Context) uuid.UUID {
	id, ok := ctx.Value(userKey{}).(uuid.UUID)
	if !ok {
		panic("auth.UserID called outside the auth middleware") //nolint:forbidigo // a wiring bug, as documented
	}

	return id
}

func ClientID(ctx context.Context) string {
	id, _ := ctx.Value(clientKey{}).(string)

	return id
}
