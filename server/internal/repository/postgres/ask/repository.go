package ask

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"

	domain "github.com/omkar273/snipple/server/internal/domain/ask"
	"github.com/omkar273/snipple/server/internal/repository/postgres/ask/dbgen"
)

func Items(ctx context.Context, tx pgx.Tx, ids []string) ([]domain.Item, error) {
	rows, err := dbgen.New(tx).AskItems(ctx, ids)
	if err != nil {
		return nil, err //nolint:wrapcheck // an unclassified database error is a generic 500
	}

	out := make([]domain.Item, len(rows))

	for i := range rows {
		r := &rows[i]
		out[i] = domain.Item{
			ID: r.ID, Title: r.Title.String, AuthorName: r.AuthorName.String, AuthorHandle: r.AuthorHandle.String,
			Platform: r.Platform, SavedAt: r.SavedAt.Time, Summary: r.Summary.String, Note: r.Note.String,
			Caption: r.Caption.String, Transcript: r.Transcript.String, OCRText: r.OcrText.String, PageText: r.PageText.String,
		}

		if err := json.Unmarshal(r.KeyPoints, &out[i].KeyPoints); err != nil {
			return nil, err //nolint:wrapcheck // see above
		}
	}

	return out, nil
}
