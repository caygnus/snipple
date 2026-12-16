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

func Cards(ctx context.Context, tx pgx.Tx, ids []string) ([]domain.Card, error) {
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
			Kind:         sources.Kind(r.Kind.String),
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

	byID := lo.KeyBy(cards, func(c domain.Card) string { return c.ID })

	return lo.FilterMap(ids, func(id string, _ int) (domain.Card, bool) {
		c, ok := byID[id]

		return c, ok
	}), nil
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

	return domain.Existing{ID: row.ID, Status: row.Status, RecordStatus: domain.RecordStatus(row.RecordStatus), Title: row.Title.String}, nil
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

func ListItemIDs(ctx context.Context, tx pgx.Tx, userID uuid.UUID, f domain.ListFilter) ([]domain.Cursor, error) {
	p := dbgen.ListItemIDsParams{
		UserID: userID, Platforms: lo.Ternary(f.Platforms == nil, []string{}, f.Platforms), Author: f.Author, Tag: f.Tag,
		CollectionID: f.CollectionID, FromAt: timestamptz(f.From), ToAt: timestamptz(f.To),
		Statuses: lo.Ternary(f.Statuses == nil, []string{}, f.Statuses), Oldest: f.Oldest,
		RowLimit: int32(f.Limit), //nolint:gosec // the service clamps the limit to at most 101
	}

	if f.Opened != nil {
		p.Opened = pgtype.Bool{Bool: *f.Opened, Valid: true}
	}

	if f.After != nil {
		p.CursorSavedAt, p.CursorID = timestamptz(&f.After.SavedAt), f.After.ID
	}

	rows, err := dbgen.New(tx).ListItemIDs(ctx, p)
	if err != nil {
		return nil, err //nolint:wrapcheck // an unclassified database error is a generic 500
	}

	return lo.Map(rows, func(r dbgen.ListItemIDsRow, _ int) domain.Cursor {
		return domain.Cursor{SavedAt: r.SavedAt.Time, ID: r.ID}
	}), nil
}

func timestamptz(t *time.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{}
	}

	return pgtype.Timestamptz{Time: *t, Valid: true}
}

func Detail(ctx context.Context, tx pgx.Tx, card domain.Card) (domain.Detail, error) {
	q := dbgen.New(tx)

	r, err := q.ItemDetail(ctx, card.ID)
	if err != nil {
		return domain.Detail{}, err //nolint:wrapcheck // an unclassified database error is a generic 500
	}

	folders, err := q.ItemFolders(ctx, card.ID)
	if err != nil {
		return domain.Detail{}, err //nolint:wrapcheck // see above
	}

	d := domain.Detail{
		Card: card, CanonicalURL: r.CanonicalUrl, Source: r.Source, ExternalID: r.ExternalID.String,
		PublishedAt: optionalTime(r.PublishedAt), EditedAt: optionalTime(r.EditedAt), SummaryOriginal: r.SummaryOriginal.String,
		Language: r.Language.String, ContentType: r.ContentType.String, Structured: r.Structured, Caption: r.Caption.String,
		PageText: r.PageText.String, Transcript: r.Transcript.String, OCRText: r.OcrText.String, Error: r.Error.String,
		CreatedAt: r.CreatedAt.Time, Subtype: sources.Subtype(r.Subtype.String), SourceSummary: r.SourceSummary.String,
		SourceTags: r.SourceTags, Community: r.Community.String, SiteName: r.SiteName.String, TextPartial: r.TextPartial,
		Folders: lo.Map(folders, func(f dbgen.ItemFoldersRow, _ int) domain.Folder {
			return domain.Folder{ID: f.ID, Name: f.Name, Origin: f.Origin}
		}),
	}

	if err := errors.Join(decode(r.Extra, &d.Extra), decode(r.KeyPoints, &d.KeyPoints), decode(r.Relations, &d.Relations)); err != nil {
		return domain.Detail{}, err
	}

	return d, nil
}

func decode[T any](raw []byte, into *T) error {
	if len(raw) == 0 {
		return nil
	}

	return json.Unmarshal(raw, into) //nolint:wrapcheck // a malformed stored column is a generic 500
}

func UpdateNote(ctx context.Context, tx pgx.Tx, id, note string) (hasEmbedding bool, err error) { //nolint:nonamedreturns // the name says what the bool means
	return dbgen.New(tx).UpdateNote(ctx, dbgen.UpdateNoteParams{ID: id, Note: pgtype.Text{String: note, Valid: note != ""}}) //nolint:wrapcheck // pgx.ErrNoRows is mapped by the service
}

func ArchiveItem(ctx context.Context, tx pgx.Tx, id string) (bool, error) {
	n, err := dbgen.New(tx).ArchiveItem(ctx, id)

	return n > 0, err //nolint:wrapcheck // an unclassified database error is a generic 500
}

func OpenItem(ctx context.Context, tx pgx.Tx, id string) (domain.DeepenTarget, error) {
	r, err := dbgen.New(tx).OpenItem(ctx, id)

	return domain.DeepenTarget{ID: r.ID, Platform: r.Platform, Depth: r.Depth, Status: r.Status}, err //nolint:wrapcheck // pgx.ErrNoRows is mapped by the service
}

func LockDeepenTargets(ctx context.Context, tx pgx.Tx, userID uuid.UUID, ids []string) ([]domain.DeepenTarget, error) {
	rows, err := dbgen.New(tx).LockDeepenTargets(ctx, dbgen.LockDeepenTargetsParams{Ids: ids, UserID: userID})
	if err != nil {
		return nil, err //nolint:wrapcheck // an unclassified database error is a generic 500
	}

	return lo.Map(rows, func(r dbgen.LockDeepenTargetsRow, _ int) domain.DeepenTarget {
		return domain.DeepenTarget{ID: r.ID, Platform: r.Platform, Depth: r.Depth, Status: r.Status}
	}), nil
}

func MarkDeepenQueued(ctx context.Context, tx pgx.Tx, id string) error {
	return dbgen.New(tx).MarkDeepenQueued(ctx, id) //nolint:wrapcheck // an unclassified database error is a generic 500
}

func SetRecordStatus(ctx context.Context, tx pgx.Tx, userID uuid.UUID, ids []string, from, to domain.RecordStatus) (int, error) {
	n, err := dbgen.New(tx).SetRecordStatus(ctx, dbgen.SetRecordStatusParams{ToStatus: string(to), UserID: userID, Ids: ids, FromStatus: string(from)})

	return int(n), err //nolint:wrapcheck // an unclassified database error is a generic 500
}

func InsertReminders(ctx context.Context, tx pgx.Tx, userID uuid.UUID, itemIDs, reminderIDs []string, dueAt time.Time) (map[string]string, error) {
	rows, err := dbgen.New(tx).InsertReminders(ctx, dbgen.InsertRemindersParams{
		UserID: userID, DueAt: timestamptz(&dueAt), ReminderIds: reminderIDs, ItemIds: itemIDs,
	})
	if err != nil {
		return nil, err //nolint:wrapcheck // an unclassified database error is a generic 500
	}

	return lo.SliceToMap(rows, func(r dbgen.InsertRemindersRow) (string, string) { return r.ItemID, r.ID }), nil
}

func MoveToFolder(ctx context.Context, tx pgx.Tx, userID uuid.UUID, folderID string, ids []string) (int, error) {
	n, err := dbgen.New(tx).MoveToFolder(ctx, dbgen.MoveToFolderParams{CollectionID: folderID, UserID: userID, Ids: ids})

	return int(n), err //nolint:wrapcheck // an unclassified database error is a generic 500
}
