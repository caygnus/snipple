package items

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/samber/lo"

	domain "github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/repository/postgres/items/dbgen"
	"github.com/omkar273/snipple/server/pkg/sources"
)

func CardsByIDs(ctx context.Context, tx pgx.Tx, ids []string) ([]domain.Card, error) {
	rows, err := dbgen.New(tx).CardsByIDs(ctx, ids)
	if err != nil {
		return nil, err //nolint:wrapcheck // an unclassified database error is a generic 500
	}

	cards := make([]domain.Card, len(rows))
	for i := range rows {
		r := &rows[i]
		cards[i] = domain.Card{
			ID:           r.ID,
			URL:          r.Url,
			Platform:     r.Platform,
			Kind:         r.Kind.String,
			Author:       author(r),
			SavedAt:      r.SavedAt.Time,
			OpenedAt:     optionalTime(r.OpenedAt),
			Title:        r.Title.String,
			Summary:      r.Summary.String,
			Tags:         r.Tags,
			ThumbnailURL: r.ThumbnailUrl.String,
			Sensitive:    r.Sensitive,
			Status:       r.Status,
			Depth:        r.Depth,
			Note:         r.Note.String,
			SourceGoneAt: optionalTime(r.SourceGoneAt),
		}
	}

	return cards, nil
}

func author(r *dbgen.CardsByIDsRow) *sources.Author {
	a := sources.Author{
		Name:      r.AuthorName.String,
		Handle:    r.AuthorHandle.String,
		URL:       r.AuthorUrl.String,
		ID:        r.AuthorExtID.String,
		AvatarURL: r.AuthorAvatarUrl.String,
	}
	if a == (sources.Author{}) {
		return nil
	}

	return &a
}

func optionalTime(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}

	return &t.Time
}

func InsertItem(ctx context.Context, tx pgx.Tx, n domain.NewItem) (bool, error) {
	columns, err := json.Marshal(n.Columns)
	if err != nil {
		return false, err //nolint:wrapcheck // columns hold only marshalable values
	}

	_, err = dbgen.New(tx).InsertItem(ctx, dbgen.InsertItemParams{
		ID: n.ID, UserID: n.UserID, Url: n.URL, CanonicalUrl: n.CanonicalURL, Platform: n.Platform, Source: n.Source,
		Columns: columns,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}

	return err == nil, err //nolint:wrapcheck // an unclassified database error is a generic 500
}

func LockItemByCanonicalURL(ctx context.Context, tx pgx.Tx, userID uuid.UUID, canonicalURL string) (domain.Existing, error) {
	row, err := dbgen.New(tx).LockItemByCanonicalURL(ctx, dbgen.LockItemByCanonicalURLParams{
		UserID: userID, CanonicalUrl: canonicalURL,
	})
	if err != nil {
		return domain.Existing{}, err //nolint:wrapcheck // an unclassified database error is a generic 500
	}

	return domain.Existing{ID: row.ID, Status: row.Status, RecordStatus: row.RecordStatus, Title: row.Title.String}, nil
}

func FillItem(ctx context.Context, tx pgx.Tx, userID uuid.UUID, id string, c domain.PostColumns, restore, requeue bool) (hasText bool, err error) { //nolint:nonamedreturns // names tell the two results apart
	columns, err := json.Marshal(c)
	if err != nil {
		return false, err //nolint:wrapcheck // columns hold only marshalable values
	}

	return dbgen.New(tx).FillItem(ctx, dbgen.FillItemParams{ //nolint:wrapcheck // an unclassified database error is a generic 500
		ID: id, UserID: userID, Columns: columns, Restore: restore, Requeue: requeue,
	})
}

func OwnedFolderExists(ctx context.Context, tx pgx.Tx, userID uuid.UUID, id string) (bool, error) {
	return dbgen.New(tx).OwnedFolderExists(ctx, dbgen.OwnedFolderExistsParams{ID: id, UserID: userID}) //nolint:wrapcheck // an unclassified database error is a generic 500
}

func LinkFolders(ctx context.Context, tx pgx.Tx, userID uuid.UUID, itemID string, folderIDs, names []string, newID func() string) error {
	q := dbgen.New(tx)

	if len(names) > 0 {
		ids := make([]string, len(names))
		for i := range names {
			ids[i] = newID()
		}

		if err := q.InsertFolders(ctx, dbgen.InsertFoldersParams{Ids: ids, UserID: userID, Names: names}); err != nil {
			return err //nolint:wrapcheck // an unclassified database error is a generic 500
		}

		named, err := q.FolderIDsByName(ctx, dbgen.FolderIDsByNameParams{UserID: userID, Names: names})
		if err != nil {
			return err //nolint:wrapcheck // an unclassified database error is a generic 500
		}

		folderIDs = append(folderIDs, named...)
	}

	if len(folderIDs) == 0 {
		return nil
	}

	return q.LinkFolders(ctx, dbgen.LinkFoldersParams{FolderIds: lo.Uniq(folderIDs), ItemID: itemID, UserID: userID}) //nolint:wrapcheck // an unclassified database error is a generic 500
}
