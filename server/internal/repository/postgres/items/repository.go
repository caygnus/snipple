package items

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/db"
	"github.com/omkar273/snipple/server/internal/domain/collections"
	domain "github.com/omkar273/snipple/server/internal/domain/items"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	collectionspostgres "github.com/omkar273/snipple/server/internal/repository/postgres/collections"
	"github.com/omkar273/snipple/server/internal/repository/postgres/items/dbgen"
	"github.com/omkar273/snipple/server/internal/types"
	"github.com/omkar273/snipple/server/pkg/sources"
)

type Repository struct{ pool *pgxpool.Pool }

func New(pool *pgxpool.Pool) *Repository { return &Repository{pool: pool} }

func errNotFound() error { return ierr.New(ierr.CodeNotFound, "item not found") }

func notFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return errNotFound()
	}

	return err
}

func (r *Repository) List(ctx context.Context, f domain.ListFilter) (*types.Page[domain.Card], error) {
	return db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (*types.Page[domain.Card], error) { return List(ctx, tx, f) })
}

func (r *Repository) Count(ctx context.Context, f domain.ListFilter) (int, error) {
	return db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (int, error) { return Count(ctx, tx, f) })
}

func Cards(ctx context.Context, tx pgx.Tx, ids []string) ([]domain.Card, error) {
	rows, err := dbgen.New(tx).CardsByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}

	cards := lo.Map(rows, func(r dbgen.CardsByIDsRow, _ int) domain.Card { return *card(r) })
	byID := lo.KeyBy(cards, func(c domain.Card) string { return c.ID })

	return lo.FilterMap(ids, func(id string, _ int) (domain.Card, bool) {
		c, ok := byID[id]

		return c, ok
	}), nil
}

func card(r dbgen.CardsByIDsRow) *domain.Card {
	return &domain.Card{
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

func author(r dbgen.CardsByIDsRow) *sources.Author {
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

func (r *Repository) Insert(ctx context.Context, n domain.NewItem) (inserted *domain.Card, duplicate bool, err error) {
	columns, err := json.Marshal(n.Columns)
	if err != nil {
		return nil, false, err
	}

	row, err := db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (dbgen.InsertItemRow, error) {
		return dbgen.New(tx).InsertItem(ctx, dbgen.InsertItemParams{
			ID: n.ID, Url: n.URL, CanonicalUrl: n.CanonicalURL, Platform: n.Platform, Source: n.Source, Columns: columns,
		})
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, true, nil
	}

	if err != nil {
		return nil, false, err
	}

	return card(dbgen.CardsByIDsRow(row)), false, nil
}

func (r *Repository) LockByCanonicalURL(ctx context.Context, canonicalURL string) (*domain.Existing, error) {
	row, err := db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (dbgen.LockItemByCanonicalURLRow, error) {
		return dbgen.New(tx).LockItemByCanonicalURL(ctx, canonicalURL)
	})
	if err != nil {
		return nil, notFound(err)
	}

	return &domain.Existing{
		ID: row.ID, Status: row.Status, RecordStatus: domain.RecordStatus(row.RecordStatus), Title: row.Title.String, HasText: row.HasText,
	}, nil
}

func (r *Repository) Fill(ctx context.Context, id string, c domain.PostColumns, restore, requeue bool) (filled *domain.Card, err error) {
	err = db.WithTx(ctx, r.pool, func(tx pgx.Tx) (err error) {
		filled, err = FillItem(ctx, tx, id, c, restore, requeue)

		return notFound(err)
	})

	return filled, err
}

func FillItem(ctx context.Context, tx pgx.Tx, id string, c domain.PostColumns, restore, requeue bool) (*domain.Card, error) {
	columns, err := json.Marshal(c)
	if err != nil {
		return nil, err
	}

	row, err := dbgen.New(tx).FillItem(ctx, dbgen.FillItemParams{
		ID: id, Columns: columns, Restore: restore, Requeue: requeue,
	})
	if err != nil {
		return nil, err
	}

	return card(dbgen.CardsByIDsRow(row)), nil
}

func (r *Repository) RequireFolder(ctx context.Context, id string) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error { return collectionspostgres.Require(ctx, tx, id) })
}

func (r *Repository) LinkFolders(ctx context.Context, itemID string, folderIDs, names []string) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		q := dbgen.New(tx)

		if len(names) > 0 {
			ids := lo.Times(len(names), func(int) string { return types.GenerateUIDWithPrefix(types.PrefixFolder) })
			if err := q.InsertFolders(ctx, dbgen.InsertFoldersParams{Ids: ids, Names: names}); err != nil {
				return err
			}

			named, err := collectionspostgres.IDs(ctx, tx, collections.ListFilter{Limit: types.NoLimit, Names: names})
			if err != nil {
				return err
			}

			folderIDs = append(folderIDs, named.Items...)
		}

		if len(folderIDs) == 0 {
			return nil
		}

		return q.LinkFolders(ctx, dbgen.LinkFoldersParams{FolderIds: lo.Uniq(folderIDs), ItemID: itemID})
	})
}

func (r *Repository) Detail(ctx context.Context, id string) (d *domain.Detail, err error) {
	err = db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		q := dbgen.New(tx)

		cards, err := Cards(ctx, tx, []string{id})
		if err != nil {
			return err
		}

		if len(cards) == 0 {
			return errNotFound()
		}

		row, err := q.ItemDetail(ctx, id)
		if err != nil {
			return notFound(err)
		}

		folders, err := q.ItemFolders(ctx, id)
		if err != nil {
			return err
		}

		d, err = detail(cards[0], row, folders)

		return err
	})
	if err != nil {
		return nil, err
	}

	return d, nil
}

func detail(card domain.Card, r dbgen.ItemDetailRow, folders []dbgen.ItemFoldersRow) (*domain.Detail, error) {
	d := domain.Detail{
		Card: card, CanonicalURL: r.CanonicalUrl, Source: r.Source, ExternalID: r.ExternalID.String,
		PublishedAt: optionalTime(r.PublishedAt), EditedAt: optionalTime(r.EditedAt), SummaryOriginal: r.SummaryOriginal.String,
		Language: r.Language.String, ContentType: r.ContentType.String, Structured: r.Structured, Caption: r.Caption.String,
		PageText: r.PageText.String, Transcript: r.Transcript.String, OCRText: r.OcrText.String, Error: r.Error.String,
		CreatedAt: r.CreatedAt.Time, Subtype: sources.Subtype(r.Subtype.String), SourceSummary: r.SourceSummary.String,
		SourceTags: r.SourceTags, Community: r.Community.String, SiteName: r.SiteName.String, TextPartial: r.TextPartial, Processed: r.Processed,
		Folders: lo.Map(folders, func(f dbgen.ItemFoldersRow, _ int) domain.Folder {
			return domain.Folder{ID: f.ID, Name: f.Name, Origin: f.Origin}
		}),
	}

	if err := errors.Join(decode(r.Extra, &d.Extra), decode(r.KeyPoints, &d.KeyPoints), decode(r.Relations, &d.Relations)); err != nil {
		return nil, err
	}

	return &d, nil
}

func decode[T any](raw []byte, into *T) error {
	if len(raw) == 0 {
		return nil
	}

	return json.Unmarshal(raw, into)
}

func (r *Repository) UpdateNote(ctx context.Context, id, note string) (*domain.Card, error) {
	row, err := db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (dbgen.UpdateNoteRow, error) {
		return dbgen.New(tx).UpdateNote(ctx, dbgen.UpdateNoteParams{ID: id, Note: pgtype.Text{String: note, Valid: note != ""}})
	})
	if err != nil {
		return nil, notFound(err)
	}

	return card(dbgen.CardsByIDsRow(row)), nil
}

func (r *Repository) HasEmbedding(ctx context.Context, id string) (bool, error) {
	return db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (bool, error) { return dbgen.New(tx).HasEmbedding(ctx, id) })
}

func (r *Repository) Archive(ctx context.Context, id string) error {
	n, err := db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (int64, error) { return dbgen.New(tx).ArchiveItem(ctx, id) })
	if err == nil && n == 0 {
		err = errNotFound()
	}

	return err
}

func (r *Repository) Open(ctx context.Context, id string) (*domain.Card, error) {
	row, err := db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (dbgen.OpenItemRow, error) { return dbgen.New(tx).OpenItem(ctx, id) })
	if err != nil {
		return nil, notFound(err)
	}

	return card(dbgen.CardsByIDsRow(row)), nil
}

func (r *Repository) LockDeepenTargets(ctx context.Context, ids []string) ([]domain.DeepenTarget, error) {
	rows, err := db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) ([]dbgen.LockDeepenTargetsRow, error) {
		return dbgen.New(tx).LockDeepenTargets(ctx, ids)
	})
	if err != nil {
		return nil, err
	}

	return lo.Map(rows, func(r dbgen.LockDeepenTargetsRow, _ int) domain.DeepenTarget {
		return domain.DeepenTarget{ID: r.ID, Platform: r.Platform, Depth: r.Depth, Status: r.Status}
	}), nil
}

func (r *Repository) MarkDeepenQueued(ctx context.Context, id string) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error { return dbgen.New(tx).MarkDeepenQueued(ctx, id) })
}

func (r *Repository) SetRecordStatus(ctx context.Context, ids []string, from, to domain.RecordStatus) (int, error) {
	n, err := db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (int64, error) {
		return dbgen.New(tx).SetRecordStatus(ctx, dbgen.SetRecordStatusParams{ToStatus: string(to), Ids: ids, FromStatus: string(from)})
	})

	return int(n), err
}

func (r *Repository) AddReminders(ctx context.Context, itemIDs []string, dueAt time.Time) ([]string, error) {
	rows, err := db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) ([]dbgen.InsertRemindersRow, error) {
		return dbgen.New(tx).InsertReminders(ctx, dbgen.InsertRemindersParams{
			DueAt: pgtype.Timestamptz{Time: dueAt, Valid: true}, ItemIds: itemIDs,
			ReminderIds: lo.Times(len(itemIDs), func(int) string { return types.GenerateUIDWithPrefix(types.PrefixReminder) }),
		})
	})
	if err != nil {
		return nil, err
	}

	byItem := lo.SliceToMap(rows, func(r dbgen.InsertRemindersRow) (string, string) { return r.ItemID, r.ID })

	return lo.FilterMap(itemIDs, func(id string, _ int) (string, bool) {
		reminderID, ok := byItem[id]

		return reminderID, ok
	}), nil
}

func (r *Repository) MoveToFolder(ctx context.Context, folderID string, ids []string) (int, error) {
	n, err := db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (int64, error) {
		if err := collectionspostgres.Require(ctx, tx, folderID); err != nil {
			return 0, err
		}

		return dbgen.New(tx).MoveToFolder(ctx, dbgen.MoveToFolderParams{CollectionID: folderID, Ids: ids})
	})

	return int(n), err
}
