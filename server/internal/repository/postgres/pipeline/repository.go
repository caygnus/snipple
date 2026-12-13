package pipeline

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	pgvector "github.com/pgvector/pgvector-go"
	"github.com/samber/lo"

	domain "github.com/omkar273/snipple/server/internal/domain/pipeline"
	"github.com/omkar273/snipple/server/internal/repository/postgres/pipeline/dbgen"
)

func ReembedSources(ctx context.Context, tx pgx.Tx, userID uuid.UUID, ids []string, afterID string, batch int) ([]domain.EmbedSource, error) {
	rows, err := dbgen.New(tx).ReembedSources(ctx, dbgen.ReembedSourcesParams{
		UserID: userID, Ids: lo.Ternary(ids == nil, []string{}, ids), AfterID: afterID, Batch: int32(batch), //nolint:gosec // batch is a small constant
	})
	if err != nil {
		return nil, err //nolint:wrapcheck // an unclassified database error is retried by River
	}

	return lo.Map(rows, func(r dbgen.ReembedSourcesRow, _ int) domain.EmbedSource {
		return domain.EmbedSource{
			ID: r.ID, Title: r.Title.String, Summary: r.Summary.String, SummaryOriginal: r.SummaryOriginal.String, Tags: r.Tags,
			Note: r.Note.String, Caption: r.Caption.String, OCRText: r.OcrText.String, Transcript: r.Transcript.String, PageText: r.PageText.String,
		}
	}), nil
}

func UpsertEmbedding(ctx context.Context, tx pgx.Tx, userID uuid.UUID, itemID, model string, vector []float32) error { //nolint:forbidigo // embedding components are not exact values
	return dbgen.New(tx).UpsertEmbedding(ctx, dbgen.UpsertEmbeddingParams{ //nolint:wrapcheck // see ReembedSources
		ItemID: itemID, UserID: userID, Model: model, Embedding: pgvector.NewVector(vector),
	})
}
