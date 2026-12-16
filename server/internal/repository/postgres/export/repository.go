package export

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
	domain "github.com/omkar273/snipple/server/internal/domain/export"
	"github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/domain/resurface"
	collectionspostgres "github.com/omkar273/snipple/server/internal/repository/postgres/collections"
	"github.com/omkar273/snipple/server/internal/repository/postgres/export/dbgen"
	itemspostgres "github.com/omkar273/snipple/server/internal/repository/postgres/items"
	resurfacepostgres "github.com/omkar273/snipple/server/internal/repository/postgres/resurface"
	"github.com/omkar273/snipple/server/internal/types"
	"github.com/omkar273/snipple/server/pkg/sources"
)

type Repository struct{ pool *pgxpool.Pool }

func New(pool *pgxpool.Pool) *Repository { return &Repository{pool: pool} }

func (r *Repository) User(ctx context.Context) (*domain.User, error) {
	userID := types.UserID(ctx)

	var out domain.User

	err := db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		u, err := dbgen.New(tx).ExportUser(ctx, userID)
		out = domain.User{
			Timezone: u.Timezone, DigestEnabled: u.DigestEnabled, DigestDay: int(u.DigestDow), DigestHour: int(u.DigestHour), Plan: u.Plan,
		}

		return err
	})
	if err != nil {
		return nil, err
	}

	return &out, nil
}

func (r *Repository) Items(ctx context.Context, f types.BaseFilter) (*types.Page[items.Detail], error) {
	var page *types.Page[items.Detail]

	err := db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		q := dbgen.New(tx)

		ids, err := itemspostgres.IDs(ctx, tx, items.ListFilter{BaseFilter: f})
		if err != nil {
			return err
		}

		rows, err := q.ExportItems(ctx, ids.Items)
		if err != nil {
			return err
		}

		folders, err := q.ExportItemFolders(ctx, ids.Items)
		if err != nil {
			return err
		}

		byItem := lo.GroupBy(folders, func(f dbgen.ExportItemFoldersRow) string { return f.ItemID })

		out := make([]items.Detail, 0, len(rows))

		for i := range rows {
			d, err := detail(&rows[i], lo.Map(byItem[rows[i].ID], func(f dbgen.ExportItemFoldersRow, _ int) items.Folder {
				return items.Folder{ID: f.ID, Name: f.Name, Origin: f.Origin}
			}))
			if err != nil {
				return err
			}

			out = append(out, *d)
		}

		page = types.PageWith(ids, out)

		return nil
	})

	return page, err
}

func (r *Repository) Collections(ctx context.Context) ([]domain.Collection, error) {
	var out []domain.Collection

	err := db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		page, err := collectionspostgres.List(ctx, tx, collections.ListFilter{Limit: types.NoLimit, Sort: types.SortOldest})
		if err != nil {
			return err
		}

		links, err := dbgen.New(tx).ExportCollectionLinks(ctx)
		if err != nil {
			return err
		}

		byCollection := lo.GroupBy(links, func(l dbgen.ExportCollectionLinksRow) string { return l.CollectionID })

		out = lo.Map(page.Items, func(c collections.Collection, _ int) domain.Collection {
			return domain.Collection{
				ID: c.ID, Name: c.Name, CreatedAt: c.CreatedAt, PublicSlug: lo.EmptyableToPtr(c.PublicSlug),
				ItemIDs: lo.Map(byCollection[c.ID], func(l dbgen.ExportCollectionLinksRow, _ int) string {
					return l.ItemID
				}),
			}
		})

		return nil
	})

	return out, err
}

func (r *Repository) Reminders(ctx context.Context) ([]domain.Reminder, error) {
	page, err := db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (*types.Page[resurface.Reminder], error) {
		return resurfacepostgres.ListReminders(ctx, tx, resurface.ReminderFilter{Limit: types.NoLimit, Sort: types.SortOldest})
	})
	if err != nil {
		return nil, err
	}

	return lo.Map(page.Items, func(r resurface.Reminder, _ int) domain.Reminder {
		return domain.Reminder{ID: r.ID, ItemID: r.ItemID, DueAt: r.DueAt, SentAt: r.SentAt}
	}), nil
}

func detail(r *dbgen.ExportItemsRow, folders []items.Folder) (*items.Detail, error) {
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

	if err := errors.Join(decode(r.Extra, &d.Extra), decode(r.KeyPoints, &d.KeyPoints), decode(r.Relations, &d.Relations)); err != nil {
		return nil, err
	}

	return &d, nil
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

	return json.Unmarshal(raw, into)
}
