package imports

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/samber/lo"

	domain "github.com/omkar273/snipple/server/internal/domain/imports"
	items "github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/repository/postgres/imports/dbgen"
)

func Insert(ctx context.Context, tx pgx.Tx, id, platform, format, filename, uploadPath string) error {
	err := dbgen.New(tx).InsertImport(ctx, dbgen.InsertImportParams{
		ID: id, Platform: platform, Format: format, Filename: filename, UploadPath: text(uploadPath),
	})

	return err //nolint:wrapcheck // an unclassified database error is a generic 500
}

func CountActive(ctx context.Context, tx pgx.Tx) (int, error) {
	n, err := dbgen.New(tx).CountActiveImports(ctx)

	return int(n), err //nolint:wrapcheck // an unclassified database error is a generic 500
}

func List(ctx context.Context, tx pgx.Tx, id string) ([]domain.Import, error) {
	q := dbgen.New(tx)

	rows, err := q.ListImports(ctx, text(id))
	if err != nil {
		return nil, err //nolint:wrapcheck // an unclassified database error is a generic 500
	}

	counts, err := q.ImportCounts(ctx, lo.Map(rows, func(r dbgen.ListImportsRow, _ int) string { return r.ID }))
	if err != nil {
		return nil, err //nolint:wrapcheck // an unclassified database error is a generic 500
	}

	byID := lo.SliceToMap(counts, func(c dbgen.ImportCountsRow) (string, dbgen.ImportCountsRow) { return c.ImportID, c })

	return lo.Map(rows, func(r dbgen.ListImportsRow, _ int) domain.Import {
		c := byID[r.ID]
		out := domain.Import{
			ID: r.ID, Platform: r.Platform, Format: r.Format, Filename: r.Filename, Status: r.Status, Error: r.Error.String,
			CreatedAt: r.CreatedAt.Time, Total: int(c.Total), Searchable: int(c.Searchable), Failed: int(c.Failed),
		}

		if r.FinishedAt.Valid {
			out.FinishedAt = &r.FinishedAt.Time
		}

		return out
	}), nil
}

var ErrGone = errors.New("imports: import not found")

func Load(ctx context.Context, tx pgx.Tx, id string) (domain.Work, error) {
	r, err := dbgen.New(tx).LoadImportForWork(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Work{}, ErrGone
	}

	if err != nil {
		return domain.Work{}, err //nolint:wrapcheck // an unclassified database error is a generic 500
	}

	return domain.Work{Platform: r.Platform, Format: r.Format, Filename: r.Filename, Status: r.Status, UploadPath: r.UploadPath.String}, nil
}

func SetStatus(ctx context.Context, tx pgx.Tx, id, status, message string) error {
	err := dbgen.New(tx).SetImportStatus(ctx, dbgen.SetImportStatusParams{ID: id, Status: status, Error: text(message)})

	return err //nolint:wrapcheck // an unclassified database error is a generic 500
}

type itemRow struct {
	ID           string `json:"id"`
	URL          string `json:"url"`
	CanonicalURL string `json:"canonical_url"`
	Platform     string `json:"platform"`

	items.PostColumns
}

func InsertItems(ctx context.Context, tx pgx.Tx, importID string, batch []items.NewItem) ([]domain.Placed, error) {
	rows, err := json.Marshal(lo.Map(batch, func(n items.NewItem, _ int) itemRow {
		return itemRow{ID: n.ID, URL: n.URL, CanonicalURL: n.CanonicalURL, Platform: n.Platform, PostColumns: n.Columns}
	}))
	if err != nil {
		return nil, err //nolint:wrapcheck // columns hold only marshalable values
	}

	placed, err := dbgen.New(tx).InsertImportItems(ctx, dbgen.InsertImportItemsParams{ImportID: importID, Rows: rows})
	if err != nil {
		return nil, err //nolint:wrapcheck // an unclassified database error is a generic 500
	}

	return lo.Map(placed, func(r dbgen.InsertImportItemsRow, _ int) domain.Placed {
		return domain.Placed{ID: r.ID, CanonicalURL: r.CanonicalUrl, Restored: r.Restored}
	}), nil
}

func InsertFolders(ctx context.Context, tx pgx.Tx, ids, names []string) error {
	return dbgen.New(tx).InsertImportFolders(ctx, dbgen.InsertImportFoldersParams{Ids: ids, Names: names}) //nolint:wrapcheck // an unclassified database error is a generic 500
}

func FolderIDs(ctx context.Context, tx pgx.Tx, names []string) (map[string]string, error) {
	rows, err := dbgen.New(tx).ImportFolderIDs(ctx, names)
	if err != nil {
		return nil, err //nolint:wrapcheck // an unclassified database error is a generic 500
	}

	return lo.SliceToMap(rows, func(r dbgen.ImportFolderIDsRow) (string, string) { return r.Name, r.ID }), nil
}

func ActiveItemIDs(ctx context.Context, tx pgx.Tx, urls []string) (map[string]string, error) {
	rows, err := dbgen.New(tx).ActiveItemIDsByURL(ctx, urls)
	if err != nil {
		return nil, err //nolint:wrapcheck // an unclassified database error is a generic 500
	}

	return lo.SliceToMap(rows, func(r dbgen.ActiveItemIDsByURLRow) (string, string) { return r.CanonicalUrl, r.ID }), nil
}

func LinkItems(ctx context.Context, tx pgx.Tx, folderIDs, itemIDs []string) error {
	return dbgen.New(tx).LinkImportItems(ctx, dbgen.LinkImportItemsParams{CollectionIds: folderIDs, ItemIds: itemIDs}) //nolint:wrapcheck // an unclassified database error is a generic 500
}

func MarkRunning(ctx context.Context, tx pgx.Tx, id string, total int) error {
	return dbgen.New(tx).MarkImportRunning(ctx, dbgen.MarkImportRunningParams{ID: id, Total: int32(total)}) //nolint:wrapcheck,gosec // total is at most 20,000
}

func ClearUpload(ctx context.Context, tx pgx.Tx, id string) error {
	return dbgen.New(tx).ClearImportUpload(ctx, id) //nolint:wrapcheck // an unclassified database error is a generic 500
}

func text(s string) pgtype.Text { return pgtype.Text{String: s, Valid: s != ""} }

const (
	nextItemsSQL = "select item_id, user_id, platform from app.next_import_items($1, $2, $3, $4, $5)"
	finishSQL    = "select import_id, user_id, platform, item_count, failed_count from app.finish_imports()"
)

func NextItems(ctx context.Context, tx pgx.Tx, perUser, maxTotal int, include, exclude []string, withCaption bool) ([]domain.Picked, error) {
	rows, err := tx.Query(ctx, nextItemsSQL, perUser, maxTotal, include, exclude, withCaption)
	if err != nil {
		return nil, err //nolint:wrapcheck // the job logger records the failure
	}

	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Picked, error) {
		var p domain.Picked

		err := row.Scan(&p.ItemID, &p.UserID, &p.Platform)

		return p, err //nolint:wrapcheck // the job logger records the failure
	})
}

func FinishImports(ctx context.Context, tx pgx.Tx) ([]domain.Finished, error) {
	rows, err := tx.Query(ctx, finishSQL)
	if err != nil {
		return nil, err //nolint:wrapcheck // the job logger records the failure
	}

	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Finished, error) {
		var f domain.Finished

		err := row.Scan(&f.ImportID, &f.UserID, &f.Platform, &f.Count, &f.Failed)

		return f, err //nolint:wrapcheck // the job logger records the failure
	})
}

func PausedKeys(ctx context.Context, tx pgx.Tx) ([]string, error) {
	return dbgen.New(tx).PausedFetchKeys(ctx) //nolint:wrapcheck // the job logger records the failure
}
