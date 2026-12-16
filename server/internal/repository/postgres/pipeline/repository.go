package pipeline

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	pgvector "github.com/pgvector/pgvector-go"
	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/db"
	domain "github.com/omkar273/snipple/server/internal/domain/pipeline"
	"github.com/omkar273/snipple/server/internal/repository/postgres/pipeline/dbgen"
)

type Repository struct{ pool *pgxpool.Pool }

func New(pool *pgxpool.Pool) *Repository { return &Repository{pool: pool} }

func text(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}

	return pgtype.Text{String: *s, Valid: true}
}

func (r *Repository) Items(ctx context.Context, ids []string) ([]domain.Item, error) {
	rows, err := db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) ([]dbgen.LoadItemsRow, error) { return dbgen.New(tx).LoadItems(ctx, ids) })
	if err != nil {
		return nil, err
	}

	return lo.Map(rows, func(r dbgen.LoadItemsRow, _ int) domain.Item { return item(r) }), nil
}

func item(r dbgen.LoadItemsRow) domain.Item {
	return domain.Item{
		ID: r.ID, Platform: r.Platform, Source: r.Source, Status: r.Status, Depth: r.Depth,
		Title: r.Title.String, Language: r.Language.String, Caption: r.Caption.String, SourceSummary: r.SourceSummary.String,
		PageText: r.PageText.String, AuthorName: r.AuthorName.String, AuthorHandle: r.AuthorHandle.String,
		Community: r.Community.String, SiteName: r.SiteName.String, Note: r.Note.String, Summary: r.Summary.String,
		SummaryOriginal: r.SummaryOriginal.String, OCRText: r.OcrText.String, UnderstoodDepth: r.UnderstoodDepth.String,
		Transcript:   lo.Ternary(r.Transcript.Valid, &r.Transcript.String, nil),
		AudioSeconds: lo.Ternary(r.AudioSeconds.Valid, new(int(r.AudioSeconds.Int32)), nil),
		SavesCharged: r.SavesChargedAt.Valid, AudioCharged: r.AudioChargedAt.Valid,
		SourceTags: r.SourceTags, Tags: r.Tags,
	}
}

func (r *Repository) SetProcessing(ctx context.Context, itemID string) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error { return dbgen.New(tx).SetProcessing(ctx, itemID) })
}

func (r *Repository) RequeueProcessing(ctx context.Context, itemID string) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error { return dbgen.New(tx).RequeueProcessing(ctx, itemID) })
}

func (r *Repository) MarkSavesCharged(ctx context.Context, itemID string) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error { return dbgen.New(tx).MarkSavesCharged(ctx, itemID) })
}

func (r *Repository) MarkAudioCharged(ctx context.Context, itemID string) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error { return dbgen.New(tx).MarkAudioCharged(ctx, itemID) })
}

func (r *Repository) SaveTranscript(ctx context.Context, itemID string, t domain.Transcript) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		return dbgen.New(tx).SaveTranscript(ctx, dbgen.SaveTranscriptParams{
			ID: itemID, Transcript: pgtype.Text{String: t.Text, Valid: true},
			Language: t.Language, AudioSeconds: int32(t.Seconds), //nolint:gosec // the gateway reports seconds of a bounded clip
		})
	})
}

func (r *Repository) SaveUnderstood(ctx context.Context, itemID string, u domain.Understood) (*domain.Saved, error) {
	row, err := db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (dbgen.SaveUnderstoodRow, error) {
		return dbgen.New(tx).SaveUnderstood(ctx, dbgen.SaveUnderstoodParams{
			ID: itemID, Title: u.Title, Summary: pgtype.Text{String: u.Summary, Valid: true},
			SummaryOriginal: text(u.SummaryOriginal), KeyPoints: u.KeyPoints, Tags: u.Tags, Language: u.Language,
			ContentType: pgtype.Text{String: u.ContentType, Valid: true}, OcrText: text(u.OCRText), Structured: u.Structured,
			UnderstoodDepth: pgtype.Text{String: u.Depth, Valid: true},
		})
	})
	if err != nil {
		return nil, err
	}

	return &domain.Saved{
		Title: row.Title.String, Summary: row.Summary.String, SummaryOriginal: row.SummaryOriginal.String,
		OCRText: row.OcrText.String, Tags: row.Tags,
	}, nil
}

func (r *Repository) SaveEmbeddings(ctx context.Context, model string, embeddings []domain.Embedding) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		for _, e := range embeddings {
			err := dbgen.New(tx).UpsertEmbedding(ctx, dbgen.UpsertEmbeddingParams{ItemID: e.ItemID, Model: model, Embedding: pgvector.NewVector(e.Vector)})
			if err != nil {
				return err
			}
		}

		return nil
	})
}

func (r *Repository) Finalize(ctx context.Context, itemID, status, reason, depth string) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		return dbgen.New(tx).FinaliseItem(ctx, dbgen.FinaliseItemParams{
			ID: itemID, Status: status, Error: pgtype.Text{String: reason, Valid: reason != ""}, Depth: depth,
		})
	})
}

func (r *Repository) AutoFileEligible(ctx context.Context, itemID string) (bool, error) {
	eligible, err := db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (bool, error) { return dbgen.New(tx).AutoFileEligible(ctx, itemID) })
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}

	return eligible, err
}

func (r *Repository) LinkAutoFolder(ctx context.Context, itemID, name string) (bool, error) {
	n, err := db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (int64, error) {
		return dbgen.New(tx).LinkAutoFolder(ctx, dbgen.LinkAutoFolderParams{ItemID: itemID, Name: name})
	})

	return n > 0, err
}

func (r *Repository) AddAutoFolder(ctx context.Context, id, name string) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		return dbgen.New(tx).InsertAutoFolder(ctx, dbgen.InsertAutoFolderParams{ID: id, Name: name})
	})
}
