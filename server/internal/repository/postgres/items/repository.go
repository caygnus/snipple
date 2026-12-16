package items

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
	domain "github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/repository/postgres/items/dbgen"
	"github.com/omkar273/snipple/server/internal/repository/postgres/listquery"
	"github.com/omkar273/snipple/server/internal/types"
	"github.com/omkar273/snipple/server/pkg/sources"
)

const uniqueViolation = "23505"

type Repository struct {
	listquery.Reader[domain.Card, domain.ListFilter]
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{listquery.Reader[domain.Card, domain.ListFilter]{
		Pool: pool, Table: table, Conds: conds, Load: load, ID: func(c domain.Card) string { return c.ID },
	}}
}

func load(ctx context.Context, tx pgx.Tx, ids []string, _ []types.Expand) ([]domain.Card, error) {
	return Cards(ctx, tx, ids)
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

func (r *Repository) Create(ctx context.Context, n domain.NewItem) (created *domain.Card, duplicate bool, err error) {
	columns, err := json.Marshal(n.Columns)
	if err != nil {
		return nil, false, err
	}

	row, err := db.WithTxReturning(ctx, r.Pool, func(tx pgx.Tx) (dbgen.InsertItemRow, error) {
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
	row, err := db.WithTxReturning(ctx, r.Pool, func(tx pgx.Tx) (dbgen.LockItemByCanonicalURLRow, error) {
		return dbgen.New(tx).LockItemByCanonicalURL(ctx, canonicalURL)
	})
	if err != nil {
		return nil, r.Table.Missing(err)
	}

	return &domain.Existing{
		ID: row.ID, Status: row.Status, RecordStatus: types.RecordStatus(row.RecordStatus), Title: row.Title.String, HasText: row.HasText,
	}, nil
}

func (r *Repository) Fill(ctx context.Context, id string, c domain.PostColumns, restore, requeue bool) (*domain.Card, error) {
	columns, err := json.Marshal(c)
	if err != nil {
		return nil, err
	}

	row, err := db.WithTxReturning(ctx, r.Pool, func(tx pgx.Tx) (dbgen.FillItemRow, error) {
		return dbgen.New(tx).FillItem(ctx, dbgen.FillItemParams{ID: id, Columns: columns, Restore: restore, Requeue: requeue})
	})
	if err != nil {
		return nil, r.Table.Missing(err)
	}

	return card(dbgen.CardsByIDsRow(row)), nil
}

func (r *Repository) update(ctx context.Context, ids []string, c domain.Changes) ([]dbgen.UpdateItemsRow, error) {
	rows, err := db.WithTxReturning(ctx, r.Pool, func(tx pgx.Tx) ([]dbgen.UpdateItemsRow, error) {
		return dbgen.New(tx).UpdateItems(ctx, dbgen.UpdateItemsParams{
			Ids: ids, RecordStatuses: c.Only.Records(), Statuses: lo.CoalesceSliceOrEmpty(c.Only.Statuses),
			RecordStatus: listquery.Text(c.RecordStatus), Status: listquery.Text(c.Status), Error: listquery.Text(c.Error),
			Depth: listquery.Text(c.Depth), Note: listquery.Text(c.Note),
			CanonicalUrl: listquery.Text(c.CanonicalURL), ExternalID: listquery.Text(c.ExternalID),
			OpenedAt: listquery.Time(c.OpenedAt), ProcessedAt: listquery.Time(c.ProcessedAt), SourceGoneAt: listquery.Time(c.SourceGoneAt),
			SavesChargedAt: listquery.Time(c.SavesChargedAt), AudioChargedAt: listquery.Time(c.AudioChargedAt),
		})
	})
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == uniqueViolation {
		return nil, domain.ErrURLTaken
	}

	return rows, err
}

func (r *Repository) Update(ctx context.Context, id string, c domain.Changes) (*domain.Card, error) {
	rows, err := r.update(ctx, []string{id}, c)
	if err != nil {
		return nil, err
	}

	if len(rows) == 0 {
		return nil, r.Table.Missing(pgx.ErrNoRows)
	}

	return card(dbgen.CardsByIDsRow(rows[0])), nil
}

func (r *Repository) UpdateMany(ctx context.Context, ids []string, c domain.Changes) ([]string, error) {
	rows, err := r.update(ctx, ids, c)

	return lo.Map(rows, func(r dbgen.UpdateItemsRow, _ int) string { return r.ID }), err
}

func (r *Repository) Delete(ctx context.Context, id string) error {
	_, err := r.Update(ctx, id, domain.Changes{RecordStatus: new(types.RecordArchived)})

	return err
}

func (r *Repository) Detail(ctx context.Context, id string) (*domain.Detail, error) {
	return db.WithTxReturning(ctx, r.Pool, func(tx pgx.Tx) (*domain.Detail, error) {
		q := dbgen.New(tx)

		row, err := q.ItemDetail(ctx, id)
		if err != nil {
			return nil, r.Table.Missing(err)
		}

		cards, err := Cards(ctx, tx, []string{id})
		if err != nil {
			return nil, err
		}

		folders, err := q.ItemFolders(ctx, id)
		if err != nil {
			return nil, err
		}

		if len(cards) == 0 {
			return nil, r.Table.Missing(pgx.ErrNoRows)
		}

		return detail(cards[0], row, folders)
	})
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

func (r *Repository) HasEmbedding(ctx context.Context, id string) (bool, error) {
	return db.WithTxReturning(ctx, r.Pool, func(tx pgx.Tx) (bool, error) { return dbgen.New(tx).HasEmbedding(ctx, id) })
}

func (r *Repository) LockDeepenTargets(ctx context.Context, ids []string) ([]domain.DeepenTarget, error) {
	rows, err := db.WithTxReturning(ctx, r.Pool, func(tx pgx.Tx) ([]dbgen.LockDeepenTargetsRow, error) {
		return dbgen.New(tx).LockDeepenTargets(ctx, ids)
	})
	if err != nil {
		return nil, err
	}

	return lo.Map(rows, func(r dbgen.LockDeepenTargetsRow, _ int) domain.DeepenTarget {
		return domain.DeepenTarget{ID: r.ID, Platform: r.Platform, Depth: r.Depth, Status: r.Status}
	}), nil
}
