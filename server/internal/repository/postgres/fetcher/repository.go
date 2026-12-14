package fetcher

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/samber/lo"

	domain "github.com/omkar273/snipple/server/internal/domain/fetcher"
	"github.com/omkar273/snipple/server/internal/repository/postgres/fetcher/dbgen"
	"github.com/omkar273/snipple/server/pkg/sources"
)

const uniqueViolation = "23505"

func LoadItems(ctx context.Context, tx pgx.Tx, userID uuid.UUID, ids []string) ([]domain.Item, error) {
	rows, err := dbgen.New(tx).LoadFetchItems(ctx, dbgen.LoadFetchItemsParams{Ids: ids, UserID: userID})
	if err != nil {
		return nil, err //nolint:wrapcheck // the job logger records the failure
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

func StartAttempt(ctx context.Context, tx pgx.Tx, userID uuid.UUID, id string) (attempts int, started bool, err error) { //nolint:nonamedreturns // names tell the results apart
	n, err := dbgen.New(tx).StartFetchAttempt(ctx, dbgen.StartFetchAttemptParams{ID: id, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, false, nil
	}

	return int(n), err == nil, err //nolint:wrapcheck // the job logger records the failure
}

func SaveFetched(ctx context.Context, tx pgx.Tx, userID uuid.UUID, id string, f domain.Fetched) error {
	return dbgen.New(tx).SaveFetched(ctx, dbgen.SaveFetchedParams{ //nolint:wrapcheck // the job logger records the failure
		ID: id, UserID: userID, PageText: f.PageText, Transcript: f.Transcript, Language: f.Language, TextPartial: f.TextPartial, ThumbnailUrl: f.ThumbnailURL,
		AudioSeconds: lo.Ternary(f.AudioSeconds == nil, pgtype.Int4{}, pgtype.Int4{Int32: int32(lo.FromPtr(f.AudioSeconds)), Valid: true}), //nolint:gosec // capped at 600
	})
}

func SetOutcome(ctx context.Context, tx pgx.Tx, userID uuid.UUID, id string, o domain.Outcome) error {
	return dbgen.New(tx).SetFetchOutcome(ctx, dbgen.SetFetchOutcomeParams{ //nolint:wrapcheck // the job logger records the failure
		ID: id, UserID: userID, Status: o.Status, Error: o.Error, Gone: o.Gone,
	})
}

func SetResolved(ctx context.Context, tx pgx.Tx, userID uuid.UUID, id, canonical, externalID string) error {
	return dbgen.New(tx).SetResolvedURL(ctx, dbgen.SetResolvedURLParams{ //nolint:wrapcheck // IsCanonicalTaken reads the cause
		ID: id, UserID: userID, CanonicalUrl: canonical, ExternalID: pgtype.Text{String: externalID, Valid: true},
	})
}

func IsCanonicalTaken(err error) bool {
	var pgErr *pgconn.PgError

	return errors.As(err, &pgErr) && pgErr.Code == uniqueViolation
}

func MergeDuplicate(ctx context.Context, tx pgx.Tx, userID uuid.UUID, fromID, canonical string) (intoID string, requeued bool, err error) { //nolint:nonamedreturns // names tell the results apart
	q := dbgen.New(tx)

	into, err := q.LockItemByCanonical(ctx, dbgen.LockItemByCanonicalParams{UserID: userID, CanonicalUrl: canonical})
	if err != nil {
		return "", false, err //nolint:wrapcheck // the job logger records the failure
	}

	if err := q.MoveFolderLinks(ctx, dbgen.MoveFolderLinksParams{IntoID: into.ID, FromID: fromID, UserID: userID}); err != nil {
		return "", false, err //nolint:wrapcheck // see above
	}

	if err := q.MoveNote(ctx, dbgen.MoveNoteParams{IntoID: into.ID, FromID: fromID, UserID: userID}); err != nil {
		return "", false, err //nolint:wrapcheck // see above
	}

	if err := q.ArchiveItem(ctx, dbgen.ArchiveItemParams{ID: fromID, UserID: userID}); err != nil {
		return "", false, err //nolint:wrapcheck // see above
	}

	_, err = q.RequeueFailedItem(ctx, dbgen.RequeueFailedItemParams{ID: into.ID, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return into.ID, false, nil
	}

	return into.ID, err == nil, err //nolint:wrapcheck // see above
}

func RequeueForFetcher(ctx context.Context, tx pgx.Tx, userID uuid.UUID, ids []string) error {
	return dbgen.New(tx).RequeueFetchItems(ctx, dbgen.RequeueFetchItemsParams{Ids: ids, UserID: userID}) //nolint:wrapcheck // the job logger records the failure
}
