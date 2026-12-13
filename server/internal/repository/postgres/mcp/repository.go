package mcp

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	domain "github.com/omkar273/snipple/server/internal/domain/mcp"
	"github.com/omkar273/snipple/server/internal/repository/postgres/mcp/dbgen"
)

func GetSave(ctx context.Context, tx pgx.Tx, userID uuid.UUID, id string) (domain.Save, bool, error) {
	r, err := dbgen.New(tx).GetSave(ctx, dbgen.GetSaveParams{ID: id, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Save{}, false, nil
	}

	if err != nil {
		return domain.Save{}, false, err //nolint:wrapcheck // an unclassified database error is a generic 500
	}

	return domain.Save{
		ID: r.ID, URL: r.Url, Platform: r.Platform, Kind: r.Kind.String,
		AuthorName: r.AuthorName.String, AuthorHandle: r.AuthorHandle.String, AuthorURL: r.AuthorUrl.String,
		SavedAt: r.SavedAt.Time, Title: r.Title.String, Summary: r.Summary.String, Note: r.Note.String, Tags: r.Tags,
		KeyPoints: r.KeyPoints, Structured: r.Structured,
		Caption: r.Caption.String, SourceSummary: r.SourceSummary.String, Transcript: r.Transcript.String,
		OCRText: r.OcrText.String, PageText: r.PageText.String,
	}, true, nil
}
