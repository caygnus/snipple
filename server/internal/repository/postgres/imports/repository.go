package imports

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/db"
	domain "github.com/omkar273/snipple/server/internal/domain/imports"
	"github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/repository/postgres/imports/dbgen"
	"github.com/omkar273/snipple/server/internal/repository/postgres/listquery"
	"github.com/omkar273/snipple/server/internal/types"
)

type Repository struct {
	listquery.Reader[domain.Import, types.BaseFilter]
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{listquery.Reader[domain.Import, types.BaseFilter]{
		Pool: pool, Table: table, Load: load, ID: func(i domain.Import) string { return i.ID },
	}}
}

var table = listquery.Table{Name: "app.imports", Record: "import", SortBy: []types.SortField{types.SortCreatedAt}}

func IDs(ctx context.Context, tx pgx.Tx, f types.BaseFilter) (*types.Page[string], error) {
	return listquery.IDs(ctx, tx, table, f, nil)
}

func load(ctx context.Context, tx pgx.Tx, ids []string, _ []types.Expand) ([]domain.Import, error) {
	q := dbgen.New(tx)

	rows, err := q.ImportsByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}

	counts, err := q.ImportCounts(ctx, ids)
	if err != nil {
		return nil, err
	}

	countsByID := lo.KeyBy(counts, func(c dbgen.ImportCountsRow) string { return c.ImportID })

	return lo.Map(rows, func(r dbgen.ImportsByIDsRow, _ int) domain.Import { return *toImport(r, countsByID[r.ID]) }), nil
}

func (r *Repository) Create(ctx context.Context, n domain.NewImport) (*domain.Import, error) {
	row, err := db.WithTxReturning(ctx, r.Pool, func(tx pgx.Tx) (dbgen.InsertImportRow, error) {
		return dbgen.New(tx).InsertImport(ctx, dbgen.InsertImportParams{
			ID: n.ID, Platform: n.Platform, Format: n.Format, Filename: n.Filename, UploadPath: text(n.UploadPath),
		})
	})
	if err != nil {
		return nil, err
	}

	return toImport(dbgen.ImportsByIDsRow(row), dbgen.ImportCountsRow{}), nil
}

func toImport(r dbgen.ImportsByIDsRow, c dbgen.ImportCountsRow) *domain.Import {
	out := domain.Import{
		ID: r.ID, Platform: r.Platform, Format: r.Format, Filename: r.Filename, Status: r.Status, Error: r.Error.String,
		CreatedAt: r.CreatedAt.Time, Total: int(c.Total), Searchable: int(c.Searchable), Failed: int(c.Failed),
	}

	if r.FinishedAt.Valid {
		out.FinishedAt = &r.FinishedAt.Time
	}

	return &out
}

func (r *Repository) Lock(ctx context.Context, id string) (*domain.Work, error) {
	row, err := db.WithTxReturning(ctx, r.Pool, func(tx pgx.Tx) (dbgen.LoadImportForWorkRow, error) {
		return dbgen.New(tx).LoadImportForWork(ctx, id)
	})
	if err != nil {
		return nil, r.Table.Missing(err)
	}

	return &domain.Work{
		Platform: row.Platform, Format: row.Format, Filename: row.Filename, Status: row.Status, UploadPath: row.UploadPath.String,
	}, nil
}

func (r *Repository) Update(ctx context.Context, id string, c domain.Changes) (*domain.Import, error) {
	return db.WithTxReturning(ctx, r.Pool, func(tx pgx.Tx) (*domain.Import, error) {
		q := dbgen.New(tx)

		row, err := q.UpdateImport(ctx, dbgen.UpdateImportParams{
			ID: id, Status: listquery.Text(c.Status), Error: listquery.Text(c.Error), UploadPath: listquery.Text(c.UploadPath),
			Total: pgtype.Int4{Int32: int32(lo.FromPtr(c.Total)), Valid: c.Total != nil}, //nolint:gosec // total is at most 20,000
		})
		if err != nil {
			return nil, r.Table.Missing(err)
		}

		counts, err := q.ImportCounts(ctx, []string{id})
		if err != nil {
			return nil, err
		}

		return toImport(dbgen.ImportsByIDsRow(row), lo.FirstOrEmpty(counts)), nil
	})
}

type itemRow struct {
	ID           string `json:"id"`
	URL          string `json:"url"`
	CanonicalURL string `json:"canonical_url"`
	Platform     string `json:"platform"`

	items.PostColumns
}

func (r *Repository) AddItems(ctx context.Context, importID string, batch []items.NewItem) ([]domain.Placed, error) {
	rows, err := json.Marshal(lo.Map(batch, func(n items.NewItem, _ int) itemRow {
		return itemRow{ID: n.ID, URL: n.URL, CanonicalURL: n.CanonicalURL, Platform: n.Platform, PostColumns: n.Columns}
	}))
	if err != nil {
		return nil, err
	}

	placed, err := db.WithTxReturning(ctx, r.Pool, func(tx pgx.Tx) ([]dbgen.InsertImportItemsRow, error) {
		return dbgen.New(tx).InsertImportItems(ctx, dbgen.InsertImportItemsParams{ImportID: importID, Rows: rows})
	})
	if err != nil {
		return nil, err
	}

	return lo.Map(placed, func(r dbgen.InsertImportItemsRow, _ int) domain.Placed {
		return domain.Placed{ID: r.ID, CanonicalURL: r.CanonicalUrl, Restored: r.Restored}
	}), nil
}

func (r *Repository) LinkItems(ctx context.Context, links []domain.FolderLink) error {
	return db.WithTx(ctx, r.Pool, func(tx pgx.Tx) error {
		return dbgen.New(tx).LinkImportItems(ctx, dbgen.LinkImportItemsParams{
			Folders: lo.Map(links, func(l domain.FolderLink, _ int) string { return l.Folder }),
			Urls:    lo.Map(links, func(l domain.FolderLink, _ int) string { return l.CanonicalURL }),
		})
	})
}

func text(s string) pgtype.Text { return pgtype.Text{String: s, Valid: s != ""} }

const (
	nextItemsSQL = "select item_id, user_id, platform from app.next_import_items($1, $2, $3, $4, $5)"
	finishSQL    = "select import_id, user_id, platform, item_count, failed_count from app.finish_imports()"
)

func (r *Repository) PickItemsAllUsers(ctx context.Context, p domain.PickParams) ([]domain.Picked, error) {
	return db.WithTxReturning(ctx, r.Pool, func(tx pgx.Tx) ([]domain.Picked, error) {
		rows, err := tx.Query(ctx, nextItemsSQL, p.PerUser, p.Total, p.Include, p.Exclude, p.WithCaption)
		if err != nil {
			return nil, err
		}

		return pgx.CollectRows(rows, pgx.RowToStructByPos[domain.Picked])
	})
}

func (r *Repository) FinishAllUsers(ctx context.Context) ([]domain.Finished, error) {
	return db.WithTxReturning(ctx, r.Pool, func(tx pgx.Tx) ([]domain.Finished, error) {
		rows, err := tx.Query(ctx, finishSQL)
		if err != nil {
			return nil, err
		}

		return pgx.CollectRows(rows, pgx.RowToStructByPos[domain.Finished])
	})
}

func (r *Repository) PausedKeys(ctx context.Context) ([]string, error) {
	return db.WithTxReturning(ctx, r.Pool, func(tx pgx.Tx) ([]string, error) { return dbgen.New(tx).PausedFetchKeys(ctx) })
}
