package pipeline

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	pgvector "github.com/pgvector/pgvector-go"
	"github.com/samber/lo"

	domain "github.com/omkar273/snipple/server/internal/domain/pipeline"
	"github.com/omkar273/snipple/server/internal/repository/postgres/pipeline/dbgen"
)

var ErrItemNotFound = errors.New("pipeline: item missing or archived")

func text(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}

	return pgtype.Text{String: *s, Valid: true}
}

func LoadItem(ctx context.Context, tx pgx.Tx, userID uuid.UUID, itemID string) (domain.Item, error) {
	r, err := dbgen.New(tx).LoadItem(ctx, dbgen.LoadItemParams{ID: itemID, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Item{}, ErrItemNotFound
	}

	if err != nil {
		return domain.Item{}, err //nolint:wrapcheck // the job logger records the failure
	}

	return domain.Item{
		ID: r.ID, UserID: r.UserID, Platform: r.Platform, Source: r.Source, Status: r.Status, Depth: r.Depth,
		Title: r.Title.String, Language: r.Language.String, Caption: r.Caption.String, SourceSummary: r.SourceSummary.String,
		PageText: r.PageText.String, AuthorName: r.AuthorName.String, AuthorHandle: r.AuthorHandle.String,
		Community: r.Community.String, SiteName: r.SiteName.String, Note: r.Note.String, Summary: r.Summary.String,
		SummaryOriginal: r.SummaryOriginal.String, OCRText: r.OcrText.String, UnderstoodDepth: r.UnderstoodDepth.String,
		Transcript:   lo.Ternary(r.Transcript.Valid, &r.Transcript.String, nil),
		AudioSeconds: lo.Ternary(r.AudioSeconds.Valid, new(int(r.AudioSeconds.Int32)), nil),
		SavesCharged: r.SavesChargedAt.Valid, AudioCharged: r.AudioChargedAt.Valid,
		SourceTags: r.SourceTags, Tags: r.Tags,
	}, nil
}

func SetProcessing(ctx context.Context, tx pgx.Tx, userID uuid.UUID, itemID string) error {
	return dbgen.New(tx).SetProcessing(ctx, dbgen.SetProcessingParams{ID: itemID, UserID: userID}) //nolint:wrapcheck // the job logger records the failure
}

func RequeueProcessing(ctx context.Context, tx pgx.Tx, userID uuid.UUID, itemID string) error {
	return dbgen.New(tx).RequeueProcessing(ctx, dbgen.RequeueProcessingParams{ID: itemID, UserID: userID}) //nolint:wrapcheck // see above
}

func MarkSavesCharged(ctx context.Context, tx pgx.Tx, userID uuid.UUID, itemID string) error {
	return dbgen.New(tx).MarkSavesCharged(ctx, dbgen.MarkSavesChargedParams{ID: itemID, UserID: userID}) //nolint:wrapcheck // see above
}

func MarkAudioCharged(ctx context.Context, tx pgx.Tx, userID uuid.UUID, itemID string) error {
	return dbgen.New(tx).MarkAudioCharged(ctx, dbgen.MarkAudioChargedParams{ID: itemID, UserID: userID}) //nolint:wrapcheck // see above
}

func SaveTranscript(ctx context.Context, tx pgx.Tx, userID uuid.UUID, itemID string, t domain.Transcript) error {
	return dbgen.New(tx).SaveTranscript(ctx, dbgen.SaveTranscriptParams{ //nolint:wrapcheck // see above
		ID: itemID, UserID: userID, Transcript: pgtype.Text{String: t.Text, Valid: true},
		Language: t.Language, AudioSeconds: int32(t.Seconds), //nolint:gosec // the gateway reports seconds of a bounded clip
	})
}

func SaveUnderstood(ctx context.Context, tx pgx.Tx, userID uuid.UUID, itemID string, u domain.Understood) (domain.Saved, error) {
	r, err := dbgen.New(tx).SaveUnderstood(ctx, dbgen.SaveUnderstoodParams{
		ID: itemID, UserID: userID, Title: u.Title, Summary: pgtype.Text{String: u.Summary, Valid: true},
		SummaryOriginal: text(u.SummaryOriginal), KeyPoints: u.KeyPoints, Tags: u.Tags, Language: u.Language,
		ContentType: pgtype.Text{String: u.ContentType, Valid: true}, OcrText: text(u.OCRText), Structured: u.Structured,
		UnderstoodDepth: pgtype.Text{String: u.Depth, Valid: true},
	})
	if err != nil {
		return domain.Saved{}, err //nolint:wrapcheck // the job logger records the failure
	}

	return domain.Saved{
		Title: r.Title.String, Summary: r.Summary.String, SummaryOriginal: r.SummaryOriginal.String,
		OCRText: r.OcrText.String, Tags: r.Tags,
	}, nil
}

func UpsertEmbedding(ctx context.Context, tx pgx.Tx, userID uuid.UUID, itemID, model string, vec []float32) error { //nolint:forbidigo // embedding vectors are floats
	return dbgen.New(tx).UpsertEmbedding(ctx, dbgen.UpsertEmbeddingParams{ //nolint:wrapcheck // see above
		ItemID: itemID, UserID: userID, Model: model, Embedding: pgvector.NewVector(vec),
	})
}

func Finalize(ctx context.Context, tx pgx.Tx, userID uuid.UUID, itemID, status, reason, depth string) error {
	return dbgen.New(tx).FinaliseItem(ctx, dbgen.FinaliseItemParams{ //nolint:wrapcheck // see above
		ID: itemID, UserID: userID, Status: status, Error: pgtype.Text{String: reason, Valid: reason != ""}, Depth: depth,
	})
}

func ReembedItems(ctx context.Context, tx pgx.Tx, userID uuid.UUID, ids []string, afterID string, batch int) ([]domain.Item, error) {
	rows, err := dbgen.New(tx).ReembedItems(ctx, dbgen.ReembedItemsParams{
		UserID: userID, Ids: lo.Ternary(ids == nil, []string{}, ids), AfterID: afterID, Batch: int32(batch), //nolint:gosec // batch is a small constant
	})
	if err != nil {
		return nil, err //nolint:wrapcheck // the job logger records the failure
	}

	return lo.Map(rows, func(r dbgen.ReembedItemsRow, _ int) domain.Item {
		return domain.Item{
			ID: r.ID, Title: r.Title.String, Summary: r.Summary.String, SummaryOriginal: r.SummaryOriginal.String, Tags: r.Tags,
			Note: r.Note.String, Caption: r.Caption.String, OCRText: r.OcrText.String,
			Transcript: lo.Ternary(r.Transcript.Valid, &r.Transcript.String, nil), PageText: r.PageText.String,
		}
	}), nil
}

func AutoFileEligible(ctx context.Context, tx pgx.Tx, userID uuid.UUID, itemID string) (bool, error) {
	ok, err := dbgen.New(tx).AutoFileEligible(ctx, dbgen.AutoFileEligibleParams{UserID: userID, ItemID: itemID})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}

	return ok, err //nolint:wrapcheck // the job logger records the failure
}

func ActiveFolderNames(ctx context.Context, tx pgx.Tx, userID uuid.UUID) ([]string, error) {
	return dbgen.New(tx).ActiveFolderNames(ctx, userID) //nolint:wrapcheck // see above
}

func LinkAutoFolder(ctx context.Context, tx pgx.Tx, userID uuid.UUID, itemID, name string) (bool, error) {
	n, err := dbgen.New(tx).LinkAutoFolder(ctx, dbgen.LinkAutoFolderParams{UserID: userID, ItemID: itemID, Name: name})

	return n > 0, err //nolint:wrapcheck // see above
}

func CountAutoFolders(ctx context.Context, tx pgx.Tx, userID uuid.UUID) (int, error) {
	n, err := dbgen.New(tx).CountAutoFolders(ctx, userID)

	return int(n), err //nolint:wrapcheck // see above
}

func InsertAutoFolder(ctx context.Context, tx pgx.Tx, userID uuid.UUID, id, name string) error {
	return dbgen.New(tx).InsertAutoFolder(ctx, dbgen.InsertAutoFolderParams{ID: id, UserID: userID, Name: name}) //nolint:wrapcheck // see above
}
