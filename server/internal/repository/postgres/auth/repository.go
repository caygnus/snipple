package auth

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/omkar273/snipple/server/internal/db"
	domain "github.com/omkar273/snipple/server/internal/domain/auth"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	"github.com/omkar273/snipple/server/internal/repository/postgres/auth/dbgen"
)

const foreignKeyViolation = "23503"

type Repository struct{ pool *pgxpool.Pool }

func New(pool *pgxpool.Pool) *Repository { return &Repository{pool: pool} }

func (r *Repository) EnsureUser(ctx context.Context, user domain.User) (domain.User, error) {
	var stored domain.User

	err := db.WithUser(ctx, r.pool, user.ID, func(tx pgx.Tx) error {
		row, err := dbgen.New(tx).EnsureUser(ctx, dbgen.EnsureUserParams{
			ID: user.ID, Email: pgtype.Text{String: user.Email, Valid: user.Email != ""},
		})
		if err != nil {
			return err //nolint:wrapcheck // classified below
		}

		stored = domain.User{ID: row.ID, Email: row.Email.String}

		return nil
	})
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == foreignKeyViolation {
			return domain.User{}, ierr.Wrap(err, ierr.CodeAccountDeleted, "account deleted")
		}

		return domain.User{}, err //nolint:wrapcheck // an unclassified database error is a generic 500
	}

	return stored, nil
}
