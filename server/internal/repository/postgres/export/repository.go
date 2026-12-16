package export

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/db"
	domain "github.com/omkar273/snipple/server/internal/domain/export"
	"github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/repository/postgres/export/dbgen"
	"github.com/omkar273/snipple/server/pkg/sources"
)

type Repository struct{ pool *pgxpool.Pool }

func New(pool *pgxpool.Pool) *Repository { return &Repository{pool: pool} }

func (r *Repository) User(ctx context.Context, userID uuid.UUID) (domain.User, error) {
	var out domain.User

	err := db.WithUser(ctx, r.pool, userID, func(tx pgx.Tx) error {
		u, err := dbgen.New(tx).ExportUser(ctx, userID)
		out = domain.User{
			Timezone: u.Timezone, DigestEnabled: u.DigestEnabled, DigestDay: int(u.DigestDow), DigestHour: int(u.DigestHour), Plan: u.Plan,
		}

		return err //nolint:wrapcheck // an unclassified database error is a generic 500
	})

	return out, err //nolint:wrapcheck // see above
}

func (r *Repository) Items(ctx context.Context, userID uuid.UUID, after *items.Cursor, limit int) ([]items.Detail, error) {
	var out []items.Detail

	err := db.WithUser(ctx, r.pool, userID, func(tx pgx.Tx) error {
		q := dbgen.New(tx)
		p := dbgen.ExportItemsParams{UserID: userID, RowLimit: int32(limit)} //nolint:gosec // the caller passes a small page size

		if after != nil {
			p.CursorSavedAt, p.CursorID = pgtype.Timestamptz{Time: after.SavedAt, Valid: true}, after.ID
		}

		rows, err := q.ExportItems(ctx, p)
		if err != nil {
			return err //nolint:wrapcheck // an unclassified database error is a generic 500
		}

		folders, err := q.ExportItemFolders(ctx, dbgen.ExportItemFoldersParams{
			ItemIds: lo.Map(rows, func(r dbgen.ExportItemsRow, _ int) string { return r.ID }), UserID: userID,
		})
		if err != nil {
			return err //nolint:wrapcheck // see above
		}

		byItem := lo.GroupBy(folders, func(f dbgen.ExportItemFoldersRow) string { return f.ItemID })

		out = make([]items.Detail, 0, len(rows))

		for i := range rows {
			d, err := detail(&rows[i], lo.Map(byItem[rows[i].ID], func(f dbgen.ExportItemFoldersRow, _ int) items.Folder {
				return items.Folder{ID: f.ID, Name: f.Name, Origin: f.Origin}
			}))
			if err != nil {
				return err
			}

			out = append(out, d)
		}

		return nil
	})

	return out, err //nolint:wrapcheck // see above
}

func (r *Repository) Collections(ctx context.Context, userID uuid.UUID) ([]domain.Collection, error) {
	var out []domain.Collection

	err := db.WithUser(ctx, r.pool, userID, func(tx pgx.Tx) error {
		q := dbgen.New(tx)

		rows, err := q.ExportCollections(ctx, userID)
		if err != nil {
			return err //nolint:wrapcheck // an unclassified database error is a generic 500
		}

		links, err := q.ExportCollectionLinks(ctx, userID)
		if err != nil {
			return err //nolint:wrapcheck // see above
		}

		byCollection := lo.GroupBy(links, func(l dbgen.ExportCollectionLinksRow) string { return l.CollectionID })

		out = lo.Map(rows, func(c dbgen.ExportCollectionsRow, _ int) domain.Collection {
			return domain.Collection{
				ID: c.ID, Name: c.Name, CreatedAt: c.CreatedAt.Time,
				PublicSlug: lo.Ternary(c.PublicSlug.Valid, &c.PublicSlug.String, nil),
				ItemIDs: lo.Map(byCollection[c.ID], func(l dbgen.ExportCollectionLinksRow, _ int) string {
					return l.ItemID
				}),
			}
		})

		return nil
	})

	return out, err //nolint:wrapcheck // see above
}

func (r *Repository) Reminders(ctx context.Context, userID uuid.UUID) ([]domain.Reminder, error) {
	var out []domain.Reminder

	err := db.WithUser(ctx, r.pool, userID, func(tx pgx.Tx) error {
		rows, err := dbgen.New(tx).ExportReminders(ctx, userID)
		out = lo.Map(rows, func(m dbgen.ExportRemindersRow, _ int) domain.Reminder {
			return domain.Reminder{ID: m.ID, ItemID: m.ItemID, DueAt: m.DueAt.Time, SentAt: optionalTime(m.SentAt)}
		})

		return err //nolint:wrapcheck // an unclassified database error is a generic 500
	})

	return out, err //nolint:wrapcheck // see above
}

func detail(r *dbgen.ExportItemsRow, folders []items.Folder) (items.Detail, error) {
	card := items.Card{
		ID: r.ID, URL: r.Url, Platform: r.Platform, Kind: sources.Kind(r.Kind.String), Author: author(r), SavedAt: r.SavedAt.Time,
		OpenedAt: optionalTime(r.OpenedAt), Title: r.Title.String, Summary: r.Summary.String, Tags: r.Tags,
		ThumbnailURL: r.ThumbnailUrl.String, Sensitive: r.Sensitive, Status: r.Status, Depth: r.Depth, Note: r.Note.String,
		SourceGoneAt: optionalTime(r.SourceGoneAt),
	}

	d := items.Detail{
		Card:         card,
		CanonicalURL: r.CanonicalUrl, Source: r.Source, ExternalID: r.ExternalID.String, PublishedAt: optionalTime(r.PublishedAt),
		EditedAt: optionalTime(r.EditedAt), SummaryOriginal: r.SummaryOriginal.String, Language: r.Language.String,
		ContentType: r.ContentType.String, Structured: r.Structured, Caption: r.Caption.String, PageText: r.PageText.String,
		Transcript: r.Transcript.String, OCRText: r.OcrText.String, Error: r.Error.String, CreatedAt: r.CreatedAt.Time,
		Subtype: sources.Subtype(r.Subtype.String), SourceSummary: r.SourceSummary.String, SourceTags: r.SourceTags, Community: r.Community.String,
		SiteName: r.SiteName.String, TextPartial: r.TextPartial, Folders: folders,
	}

	return d, errors.Join(decode(r.Extra, &d.Extra), decode(r.KeyPoints, &d.KeyPoints), decode(r.Relations, &d.Relations))
}

func author(r *dbgen.ExportItemsRow) *sources.Author {
	a := sources.Author{
		Name: r.AuthorName.String, Handle: r.AuthorHandle.String, URL: r.AuthorUrl.String, ID: r.AuthorExtID.String,
		AvatarURL: r.AuthorAvatarUrl.String,
	}

	return lo.Ternary(a == (sources.Author{}), nil, &a)
}

func optionalTime(t pgtype.Timestamptz) *time.Time {
	return lo.Ternary(t.Valid, &t.Time, nil)
}

func decode[T any](raw []byte, into *T) error {
	if len(raw) == 0 {
		return nil
	}

	return json.Unmarshal(raw, into) //nolint:wrapcheck // a malformed stored column is a generic 500
}
