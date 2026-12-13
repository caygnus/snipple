// Package auth turns a bearer token into a user: app session tokens for the REST API,
// MCP OAuth tokens for /mcp, and nothing else is accepted by either.
package auth

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/caygnus/snipple/server/internal/config"
	"github.com/caygnus/snipple/server/internal/db"
	ierr "github.com/caygnus/snipple/server/internal/errors"
	"github.com/caygnus/snipple/server/pkg/authjwt"
)

// Kind says which tokens an entry point accepts.
type Kind int

const (
	// KindApp is a session token of the app, extension or web client: it has no client_id claim.
	KindApp Kind = iota
	// KindMCP is an OAuth access token given to an AI client: it has one.
	KindMCP
)

// ClientIDClaim is the OAuth client claim; the S1 spike confirms its name.
const ClientIDClaim = "client_id"

// foreignKeyViolation is Postgres' SQLSTATE for a missing referenced row.
const foreignKeyViolation = "23503"

// Verifier checks bearer tokens and makes sure the user has an app.users row.
type Verifier struct {
	jwt       *authjwt.Verifier
	pool      *pgxpool.Pool
	logger    *zap.Logger
	publicURL string
}

// seen is the users this process already ensured; Forget drops one (account deletion).
var seen sync.Map //nolint:gochecknoglobals // one API process, one cache; deleteMe calls Forget

// JWTConfig is the block's config for the Supabase project.
func JWTConfig(cfg *config.Configuration) authjwt.Config {
	base := cfg.Supabase.URL + "/auth/v1"

	return authjwt.Config{
		Issuer: base, JWKSURL: base + "/.well-known/jwks.json", Audiences: []string{"authenticated"}, Refresh: 15 * time.Minute,
	}
}

// NewVerifier builds the verifier; its JWKS refresh stops with the app.
func NewVerifier(lc fx.Lifecycle, cfg *config.Configuration, pool *pgxpool.Pool, logger *zap.Logger) (*Verifier, error) {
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

	return &Verifier{jwt: jwt, pool: pool, logger: logger, publicURL: cfg.Server.PublicURL}, nil
}

// Verify returns the user a bearer token belongs to, creating their app.users row on first sight.
// Any failure is a classified error: unauthorized, or account_deleted for a user that is gone.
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

// ensureUser inserts app.users once per user per process; a missing auth.users row means the account was deleted.
func (v *Verifier) ensureUser(ctx context.Context, userID uuid.UUID, email string) error {
	if _, ok := seen.Load(userID); ok {
		return nil
	}

	err := db.WithUser(ctx, v.pool, userID, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, "insert into app.users (id, email) values ($1, $2) on conflict (id) do nothing", userID, email)

		return err //nolint:wrapcheck // classified by the caller
	})
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == foreignKeyViolation {
			return ierr.Wrap(err, ierr.CodeAccountDeleted, "account deleted")
		}

		return err //nolint:wrapcheck // an unclassified database error is a generic 500
	}

	seen.Store(userID, struct{}{})

	return nil
}

// Forget drops a user from the per-process cache, so their next request checks the account again.
func Forget(userID uuid.UUID) { seen.Delete(userID) }

type (
	userKey   struct{}
	clientKey struct{}
)

// WithUserID returns ctx carrying the user id (tests and workers).
func WithUserID(ctx context.Context, id uuid.UUID) context.Context {
	return context.WithValue(ctx, userKey{}, id)
}

// UserID is the authenticated user; it panics outside the auth middleware, which is a wiring bug.
func UserID(ctx context.Context) uuid.UUID {
	id, ok := ctx.Value(userKey{}).(uuid.UUID)
	if !ok {
		panic("auth.UserID called outside the auth middleware") //nolint:forbidigo // a wiring bug, as documented
	}

	return id
}

// ClientID is the OAuth client of an MCP token, or "".
func ClientID(ctx context.Context) string {
	id, _ := ctx.Value(clientKey{}).(string)

	return id
}
