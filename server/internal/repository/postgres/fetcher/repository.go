package fetcher

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/samber/lo"

	domain "github.com/omkar273/snipple/server/internal/domain/fetcher"
	"github.com/omkar273/snipple/server/internal/repository/postgres/fetcher/dbgen"
	"github.com/omkar273/snipple/server/internal/types"
	"github.com/omkar273/snipple/server/pkg/sources"
)

const uniqueViolation = "23505"

func LoadItems(ctx context.Context, tx pgx.Tx, ids []string) ([]domain.Item, error) {
	userID := types.UserID(ctx)

	rows, err := dbgen.New(tx).LoadFetchItems(ctx, dbgen.LoadFetchItemsParams{Ids: ids, UserID: userID})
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

func StartAttempt(ctx context.Context, tx pgx.Tx, id string) (attempts int, started bool, err error) {
	userID := types.UserID(ctx)

	n, err := dbgen.New(tx).StartFetchAttempt(ctx, dbgen.StartFetchAttemptParams{ID: id, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, false, nil
	}

	return int(n), err == nil, err
}

func SaveFetched(ctx context.Context, tx pgx.Tx, id string, f domain.Fetched) error {
	userID := types.UserID(ctx)

	return dbgen.New(tx).SaveFetched(ctx, dbgen.SaveFetchedParams{
		ID: id, UserID: userID, PageText: f.PageText, Transcript: f.Transcript, Language: f.Language, TextPartial: f.TextPartial, ThumbnailUrl: f.ThumbnailURL,
		AudioSeconds: lo.Ternary(f.AudioSeconds == nil, pgtype.Int4{}, pgtype.Int4{Int32: int32(lo.FromPtr(f.AudioSeconds)), Valid: true}), //nolint:gosec // capped at 600
	})
}

func SetOutcome(ctx context.Context, tx pgx.Tx, id string, o domain.Outcome) error {
	userID := types.UserID(ctx)

	return dbgen.New(tx).SetFetchOutcome(ctx, dbgen.SetFetchOutcomeParams{
		ID: id, UserID: userID, Status: o.Status, Error: o.Error, Gone: o.Gone,
	})
}

func SetResolved(ctx context.Context, tx pgx.Tx, id, canonical, externalID string) error {
	userID := types.UserID(ctx)

	return dbgen.New(tx).SetResolvedURL(ctx, dbgen.SetResolvedURLParams{
		ID: id, UserID: userID, CanonicalUrl: canonical, ExternalID: pgtype.Text{String: externalID, Valid: true},
	})
}

func IsCanonicalTaken(err error) bool {
	var pgErr *pgconn.PgError

	return errors.As(err, &pgErr) && pgErr.Code == uniqueViolation
}

func MergeDuplicate(ctx context.Context, tx pgx.Tx, fromID, canonical string) (intoID string, requeued bool, err error) {
	userID := types.UserID(ctx)

	q := dbgen.New(tx)

	into, err := q.LockItemByCanonical(ctx, dbgen.LockItemByCanonicalParams{UserID: userID, CanonicalUrl: canonical})
	if err != nil {
		return "", false, err
	}

	if err := q.MoveFolderLinks(ctx, dbgen.MoveFolderLinksParams{IntoID: into.ID, FromID: fromID, UserID: userID}); err != nil {
		return "", false, err
	}

	if err := q.MoveNote(ctx, dbgen.MoveNoteParams{IntoID: into.ID, FromID: fromID, UserID: userID}); err != nil {
		return "", false, err
	}

	if err := q.ArchiveItem(ctx, dbgen.ArchiveItemParams{ID: fromID, UserID: userID}); err != nil {
		return "", false, err
	}

	_, err = q.RequeueFailedItem(ctx, dbgen.RequeueFailedItemParams{ID: into.ID, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return into.ID, false, nil
	}

	return into.ID, err == nil, err
}

func RequeueForFetcher(ctx context.Context, tx pgx.Tx, ids []string) error {
	userID := types.UserID(ctx)

	return dbgen.New(tx).RequeueFetchItems(ctx, dbgen.RequeueFetchItemsParams{Ids: ids, UserID: userID})
}
