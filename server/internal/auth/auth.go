package auth

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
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

func NewVerifier(cfg *config.Configuration, jwt *authjwt.Verifier, users domain.Repository, logger *zap.Logger) *Verifier {
	return &Verifier{jwt: jwt, users: users, logger: logger, publicURL: cfg.Server.PublicURL}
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
		return err
	}

	v.seen.Store(userID, struct{}{})

	return nil
}

func (v *Verifier) Forget(userID uuid.UUID) { v.seen.Delete(userID) }

type clientKey struct{}

func ClientID(ctx context.Context) string {
	id, _ := ctx.Value(clientKey{}).(string)

	return id
}
