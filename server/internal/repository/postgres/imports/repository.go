package imports

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/db"
	domain "github.com/omkar273/snipple/server/internal/domain/imports"
	"github.com/omkar273/snipple/server/internal/domain/items"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	"github.com/omkar273/snipple/server/internal/repository/postgres/imports/dbgen"
	"github.com/omkar273/snipple/server/internal/repository/postgres/listquery"
	"github.com/omkar273/snipple/server/internal/types"
)

type Repository struct{ pool *pgxpool.Pool }

func New(pool *pgxpool.Pool) *Repository { return &Repository{pool: pool} }

var table = listquery.Table{Name: "app.imports", SortBy: "created_at"}

func conds(f domain.ListFilter) listquery.Conds {
	var out listquery.Conds

	out.Add(len(f.Statuses) > 0, "d.status = any(?)", f.Statuses)

	return out
}

func IDs(ctx context.Context, tx pgx.Tx, f domain.ListFilter) (*types.Page[string], error) {
	return listquery.IDs(ctx, tx, table, f.BaseFilter, conds(f))
}

func (r *Repository) List(ctx context.Context, f domain.ListFilter) (*types.Page[domain.Import], error) {
	return db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (*types.Page[domain.Import], error) {
		ids, err := IDs(ctx, tx, f)
		if err != nil {
			return nil, err
		}

		q := dbgen.New(tx)

		rows, err := q.ImportsByIDs(ctx, ids.Items)
		if err != nil {
			return nil, err
		}

		counts, err := q.ImportCounts(ctx, ids.Items)
		if err != nil {
			return nil, err
		}

		rowByID := lo.KeyBy(rows, func(r dbgen.ImportsByIDsRow) string { return r.ID })
		countsByID := lo.KeyBy(counts, func(c dbgen.ImportCountsRow) string { return c.ImportID })

		return types.PageWith(ids, lo.Map(ids.Items, func(id string, _ int) domain.Import {
			return *toImport(rowByID[id], countsByID[id])
		})), nil
	})
}

func (r *Repository) Count(ctx context.Context, f domain.ListFilter) (int, error) {
	return db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (int, error) {
		return listquery.Count(ctx, tx, table, f.BaseFilter, conds(f))
	})
}

func (r *Repository) Create(ctx context.Context, n domain.NewImport) (*domain.Import, error) {
	row, err := db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (dbgen.InsertImportRow, error) {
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
	row, err := db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (dbgen.LoadImportForWorkRow, error) {
		return dbgen.New(tx).LoadImportForWork(ctx, id)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ierr.New(ierr.CodeNotFound, "import not found")
	}

	if err != nil {
		return nil, err
	}

	return &domain.Work{
		Platform: row.Platform, Format: row.Format, Filename: row.Filename, Status: row.Status, UploadPath: row.UploadPath.String,
	}, nil
}

func (r *Repository) SetStatus(ctx context.Context, id, status, message string) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		return dbgen.New(tx).SetImportStatus(ctx, dbgen.SetImportStatusParams{ID: id, Status: status, Error: text(message)})
	})
}

func (r *Repository) MarkRunning(ctx context.Context, id string, total int) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		return dbgen.New(tx).MarkImportRunning(ctx, dbgen.MarkImportRunningParams{ID: id, Total: int32(total)}) //nolint:gosec // total is at most 20,000
	})
}

func (r *Repository) ClearUpload(ctx context.Context, id string) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error { return dbgen.New(tx).ClearImportUpload(ctx, id) })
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

	placed, err := db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) ([]dbgen.InsertImportItemsRow, error) {
		return dbgen.New(tx).InsertImportItems(ctx, dbgen.InsertImportItemsParams{ImportID: importID, Rows: rows})
	})
	if err != nil {
		return nil, err
	}

	return lo.Map(placed, func(r dbgen.InsertImportItemsRow, _ int) domain.Placed {
		return domain.Placed{ID: r.ID, CanonicalURL: r.CanonicalUrl, Restored: r.Restored}
	}), nil
}

func (r *Repository) AddFolders(ctx context.Context, ids, names []string) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		return dbgen.New(tx).InsertImportFolders(ctx, dbgen.InsertImportFoldersParams{Ids: ids, Names: names})
	})
}

func (r *Repository) LinkItems(ctx context.Context, links []domain.FolderLink) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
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

func (r *Repository) PickItems(ctx context.Context, p domain.PickParams) ([]domain.Picked, error) {
	return db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) ([]domain.Picked, error) {
		rows, err := tx.Query(ctx, nextItemsSQL, p.PerUser, p.Total, p.Include, p.Exclude, p.WithCaption)
		if err != nil {
			return nil, err
		}

		return pgx.CollectRows(rows, pgx.RowToStructByPos[domain.Picked])
	})
}

func (r *Repository) FinishImports(ctx context.Context) ([]domain.Finished, error) {
	return db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) ([]domain.Finished, error) {
		rows, err := tx.Query(ctx, finishSQL)
		if err != nil {
			return nil, err
		}

		return pgx.CollectRows(rows, pgx.RowToStructByPos[domain.Finished])
	})
}

func (r *Repository) PausedKeys(ctx context.Context) ([]string, error) {
	return db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) ([]string, error) { return dbgen.New(tx).PausedFetchKeys(ctx) })
}
