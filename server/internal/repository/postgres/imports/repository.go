package imports

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/samber/lo"

	domain "github.com/omkar273/snipple/server/internal/domain/imports"
	"github.com/omkar273/snipple/server/internal/repository/postgres/imports/dbgen"
)

func Insert(ctx context.Context, tx pgx.Tx, id, platform, format, filename, uploadPath string) error {
	err := dbgen.New(tx).InsertImport(ctx, dbgen.InsertImportParams{
		ID: id, Platform: platform, Format: format, Filename: filename, UploadPath: text(uploadPath),
	})

	return err //nolint:wrapcheck // an unclassified database error is a generic 500
}

func CountActive(ctx context.Context, tx pgx.Tx) (int, error) {
	n, err := dbgen.New(tx).CountActiveImports(ctx)

	return int(n), err //nolint:wrapcheck // an unclassified database error is a generic 500
}

func List(ctx context.Context, tx pgx.Tx, id string) ([]domain.Import, error) {
	q := dbgen.New(tx)

	rows, err := q.ListImports(ctx, text(id))
	if err != nil {
		return nil, err //nolint:wrapcheck // an unclassified database error is a generic 500
	}

	counts, err := q.ImportCounts(ctx, lo.Map(rows, func(r dbgen.ListImportsRow, _ int) string { return r.ID }))
	if err != nil {
		return nil, err //nolint:wrapcheck // an unclassified database error is a generic 500
	}

	byID := lo.SliceToMap(counts, func(c dbgen.ImportCountsRow) (string, dbgen.ImportCountsRow) { return c.ImportID, c })

	return lo.Map(rows, func(r dbgen.ListImportsRow, _ int) domain.Import {
		c := byID[r.ID]
		out := domain.Import{
			ID: r.ID, Platform: r.Platform, Format: r.Format, Filename: r.Filename, Status: r.Status, Error: r.Error.String,
			CreatedAt: r.CreatedAt.Time, Total: int(c.Total), Searchable: int(c.Searchable), Failed: int(c.Failed),
		}

		if r.FinishedAt.Valid {
			out.FinishedAt = &r.FinishedAt.Time
		}

		return out
	}), nil
}

func text(s string) pgtype.Text { return pgtype.Text{String: s, Valid: s != ""} }
