package ask

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/omkar273/snipple/server/internal/db"
	domain "github.com/omkar273/snipple/server/internal/domain/ask"
	"github.com/omkar273/snipple/server/internal/repository/postgres/ask/dbgen"
)

type Repository struct{ pool *pgxpool.Pool }

func New(pool *pgxpool.Pool) *Repository { return &Repository{pool: pool} }

func (r *Repository) Items(ctx context.Context, ids []string) ([]domain.Item, error) {
	var rows []dbgen.AskItemsRow

	err := db.WithTx(ctx, r.pool, func(tx pgx.Tx) (err error) {
		rows, err = dbgen.New(tx).AskItems(ctx, ids)

		return err
	})
	if err != nil {
		return nil, err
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
			return nil, err
		}
	}

	return out, nil
}
