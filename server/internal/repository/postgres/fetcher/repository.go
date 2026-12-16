package fetcher

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/db"
	domain "github.com/omkar273/snipple/server/internal/domain/fetcher"
	"github.com/omkar273/snipple/server/internal/repository/postgres/fetcher/dbgen"
	"github.com/omkar273/snipple/server/pkg/fetch"
	"github.com/omkar273/snipple/server/pkg/sources"
)

const uniqueViolation = "23505"

type Repository struct{ pool *pgxpool.Pool }

func New(pool *pgxpool.Pool) *Repository { return &Repository{pool: pool} }

func (r *Repository) Items(ctx context.Context, ids []string) ([]domain.Item, error) {
	rows, err := db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) ([]dbgen.LoadFetchItemsRow, error) {
		return dbgen.New(tx).LoadFetchItems(ctx, ids)
	})
	if err != nil {
		return nil, err
	}

	return lo.Map(rows, func(r dbgen.LoadFetchItemsRow, _ int) domain.Item {
		var hints []sources.CaptionTrack

		_ = json.Unmarshal(r.CaptionHints, &hints)

		return domain.Item{
			CaptionHints: hints,
			ID:           r.ID, URL: r.Url, CanonicalURL: r.CanonicalUrl, Platform: r.Platform, ExternalID: r.ExternalID.String,
			Source: r.Source, Status: r.Status, Caption: r.Caption.String, PageText: r.PageText.String,
			Transcript: r.Transcript.String, Processed: r.Processed,
		}
	}), nil
}

func (r *Repository) StartAttempts(ctx context.Context, ids []string) (map[string]int, error) {
	rows, err := db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) ([]dbgen.StartFetchAttemptsRow, error) {
		return dbgen.New(tx).StartFetchAttempts(ctx, ids)
	})
	if err != nil {
		return nil, err
	}

	return lo.SliceToMap(rows, func(r dbgen.StartFetchAttemptsRow) (string, int) { return r.ID, int(r.FetchAttempts) }), nil
}

func (r *Repository) SaveFetched(ctx context.Context, id string, f domain.Fetched) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		return dbgen.New(tx).SaveFetched(ctx, dbgen.SaveFetchedParams{
			ID: id, PageText: f.PageText, Transcript: f.Transcript, Language: f.Language, TextPartial: f.TextPartial, ThumbnailUrl: f.ThumbnailURL,
			AudioSeconds: lo.Ternary(f.AudioSeconds == nil, pgtype.Int4{}, pgtype.Int4{Int32: int32(lo.FromPtr(f.AudioSeconds)), Valid: true}), //nolint:gosec // capped at 600
		})
	})
}

func (r *Repository) SetOutcome(ctx context.Context, id string, o domain.Outcome) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		return dbgen.New(tx).SetFetchOutcome(ctx, dbgen.SetFetchOutcomeParams{ID: id, Status: o.Status, Error: o.Error, Gone: o.Gone})
	})
}

func (r *Repository) SetResolved(ctx context.Context, id, canonicalURL, externalID string) (taken bool, err error) {
	err = db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		return dbgen.New(tx).SetResolvedURL(ctx, dbgen.SetResolvedURLParams{
			ID: id, CanonicalUrl: canonicalURL, ExternalID: pgtype.Text{String: externalID, Valid: true},
		})
	})
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == uniqueViolation {
		return true, nil
	}

	return false, err
}

func (r *Repository) MoveInto(ctx context.Context, fromID, intoID string) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		q := dbgen.New(tx)

		if err := q.MoveFolderLinks(ctx, dbgen.MoveFolderLinksParams{IntoID: intoID, FromID: fromID}); err != nil {
			return err
		}

		return q.MoveNote(ctx, dbgen.MoveNoteParams{IntoID: intoID, FromID: fromID})
	})
}

func (r *Repository) Requeue(ctx context.Context, ids, fromStatuses []string) (int, error) {
	n, err := db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (int64, error) {
		return dbgen.New(tx).RequeueItems(ctx, dbgen.RequeueItemsParams{Ids: ids, Statuses: fromStatuses})
	})

	return int(n), err
}

func (r *Repository) UpdatePacing(ctx context.Context, key string, rule func(fetch.State) fetch.State) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		q := dbgen.New(tx)

		row, err := q.LockFetchPacing(ctx, key)
		if err != nil {
			return err
		}

		before := fetch.State{
			NextAllowedAt: row.NextAllowedAt.Time,
			PausedUntil:   row.PausedUntil.Time,
			Backoff:       time.Duration(row.BackoffSeconds) * time.Second,
		}

		after := rule(before)
		if after == before {
			return nil
		}

		return q.SaveFetchPacing(ctx, dbgen.SaveFetchPacingParams{
			Platform:       key,
			NextAllowedAt:  pgtype.Timestamptz{Time: after.NextAllowedAt, Valid: true},
			PausedUntil:    pgtype.Timestamptz{Time: after.PausedUntil, Valid: true},
			BackoffSeconds: int32(after.Backoff / time.Second), //nolint:gosec // at most 86400
		})
	})
}
