package pipeline

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/db"
	"github.com/omkar273/snipple/server/internal/domain/jobs"
	domain "github.com/omkar273/snipple/server/internal/domain/pipeline"
	"github.com/omkar273/snipple/server/internal/domain/ports"
	repo "github.com/omkar273/snipple/server/internal/repository/postgres/pipeline"
)

const (
	reembedBatch = 64
	minSnooze    = 30 * time.Second
)

var errEmbedCount = errors.New("embedding count differs from the texts sent")

type reembedWorker struct {
	river.WorkerDefaults[jobs.Reembed]

	pool  *pgxpool.Pool
	ai    ports.AI
	model string
}

func RegisterReembed(pool *pgxpool.Pool, ai ports.AI, model string) func(*river.Workers) {
	w := &reembedWorker{pool: pool, ai: ai, model: model}

	return func(ws *river.Workers) { river.AddWorker(ws, w) }
}

func (w *reembedWorker) Work(ctx context.Context, job *river.Job[jobs.Reembed]) error {
	a := job.Args

	for after := ""; ; {
		var batch []domain.EmbedSource

		err := db.WithUser(ctx, w.pool, a.UserID, func(tx pgx.Tx) (err error) { //nolint:nonamedreturns // the closure assigns the batch it reads
			batch, err = repo.ReembedSources(ctx, tx, a.UserID, a.ItemIDs, after, reembedBatch)

			return err //nolint:wrapcheck // the job logger records the failure
		})
		if err != nil {
			return err //nolint:wrapcheck // see above
		}

		if len(batch) == 0 {
			return nil
		}

		after = batch[len(batch)-1].ID

		if err := w.embed(ctx, a.UserID, batch); err != nil {
			return snooze(err)
		}
	}
}

func (w *reembedWorker) embed(ctx context.Context, userID uuid.UUID, all []domain.EmbedSource) error {
	text := func(s domain.EmbedSource) string {
		return EmbedText(EmbedFields{
			Title: s.Title, Summary: s.Summary, SummaryOriginal: s.SummaryOriginal, Tags: s.Tags,
			Note: s.Note, Caption: s.Caption, OCRText: s.OCRText, Transcript: s.Transcript, PageText: s.PageText,
		})
	}
	batch := lo.Filter(all, func(s domain.EmbedSource, _ int) bool { return text(s) != "" })

	if len(batch) == 0 {
		return nil
	}

	texts := lo.Map(batch, func(s domain.EmbedSource, _ int) string { return text(s) })

	vectors, err := w.ai.Embed(ctx, texts, "document")
	if err != nil {
		return err //nolint:wrapcheck // see Work
	}

	if len(vectors) != len(batch) {
		return errEmbedCount
	}

	return db.WithUser(ctx, w.pool, userID, func(tx pgx.Tx) error { //nolint:wrapcheck // see Work
		for i := range batch {
			if err := repo.UpsertEmbedding(ctx, tx, userID, batch[i].ID, w.model, vectors[i]); err != nil {
				return err //nolint:wrapcheck // see Work
			}
		}

		return nil
	})
}

func snooze(err error) error {
	if unavailable, ok := errors.AsType[*ports.AIUnavailableError](err); ok {
		return river.JobSnooze(max(time.Until(unavailable.RetryAt), minSnooze))
	}

	return err
}
