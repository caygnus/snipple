package public

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/samber/lo"

	domain "github.com/omkar273/snipple/server/internal/domain/public"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	"github.com/omkar273/snipple/server/internal/repository/postgres/public/dbgen"
)

type Repository struct{ queries *dbgen.Queries }

func New(pool *pgxpool.Pool) *Repository { return &Repository{queries: dbgen.New(pool)} }

func (r *Repository) Page(ctx context.Context, slug string) (domain.Page, error) {
	rows, err := r.queries.PublicItems(ctx, pgtype.Text{String: slug, Valid: true})
	if err != nil {
		return domain.Page{}, err //nolint:wrapcheck // an unclassified database error is a generic 500
	}

	if len(rows) == 0 {
		return domain.Page{}, ierr.New(ierr.CodeNotFound, "not found")
	}

	linked := lo.Filter(rows, func(row dbgen.PublicItemsRow, _ int) bool { return row.Url.Valid })

	return domain.Page{
		Name: rows[0].CollectionName,
		Items: lo.Map(linked, func(row dbgen.PublicItemsRow, _ int) domain.Item {
			return domain.Item{Title: row.Title.String, Summary: row.Summary.String, Note: row.Note.String, URL: row.Url.String}
		}),
	}, nil
}
