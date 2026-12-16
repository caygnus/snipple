package collections

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/db"
	domain "github.com/omkar273/snipple/server/internal/domain/collections"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	"github.com/omkar273/snipple/server/internal/repository/postgres/collections/dbgen"
	"github.com/omkar273/snipple/server/internal/repository/postgres/listquery"
	"github.com/omkar273/snipple/server/internal/types"
)

const uniqueViolation = "23505"

type Repository struct {
	listquery.Reader[domain.Collection, domain.ListFilter]
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{listquery.Reader[domain.Collection, domain.ListFilter]{
		Pool: pool, Table: table, Conds: conds, Load: load, ID: func(c domain.Collection) string { return c.ID },
	}}
}

func (r *Repository) Create(ctx context.Context, c domain.Collection) (*domain.Collection, error) {
	row, err := db.WithTxReturning(ctx, r.Pool, func(tx pgx.Tx) (dbgen.InsertCollectionRow, error) {
		return dbgen.New(tx).InsertCollection(ctx, dbgen.InsertCollectionParams{
			ID: c.ID, Name: c.Name, Origin: lo.CoalesceOrEmpty(c.Origin, string(domain.AddedByUser)),
		})
	})
	if err != nil {
		return nil, nameTaken(err)
	}

	return collection(dbgen.CollectionsByIDsRow(row)), nil
}

func (r *Repository) CreateMissing(ctx context.Context, names []string, origin domain.AddedBy) error {
	return db.WithTx(ctx, r.Pool, func(tx pgx.Tx) error {
		return dbgen.New(tx).InsertMissingCollections(ctx, dbgen.InsertMissingCollectionsParams{
			Ids:   lo.Times(len(names), func(int) string { return types.GenerateUIDWithPrefix(types.PrefixFolder) }),
			Names: names, Origin: string(origin),
		})
	})
}

func (r *Repository) Update(ctx context.Context, id string, c domain.Changes) (*domain.Collection, error) {
	row, err := db.WithTxReturning(ctx, r.Pool, func(tx pgx.Tx) (dbgen.UpdateCollectionRow, error) {
		return dbgen.New(tx).UpdateCollection(ctx, dbgen.UpdateCollectionParams{
			ID: id, Name: listquery.Text(c.Name), PublicSlug: listquery.Text(c.PublicSlug), RecordStatus: listquery.Text(c.RecordStatus),
		})
	})
	if err != nil {
		return nil, nameTaken(r.Table.Missing(err))
	}

	return collection(dbgen.CollectionsByIDsRow(row)), nil
}

func (r *Repository) Delete(ctx context.Context, id string) error {
	_, err := r.Update(ctx, id, domain.Changes{RecordStatus: new(types.RecordArchived)})

	return err
}

func (r *Repository) require(ctx context.Context, tx pgx.Tx, id string) error {
	n, err := listquery.Count(ctx, tx, table, types.BaseFilter{IDs: []string{id}}, nil)
	if err == nil && n == 0 {
		err = r.Table.Missing(pgx.ErrNoRows)
	}

	return err
}

func (r *Repository) AddItems(ctx context.Context, id string, itemIDs []string) (int, error) {
	n, err := db.WithTxReturning(ctx, r.Pool, func(tx pgx.Tx) (int64, error) {
		if err := r.require(ctx, tx, id); err != nil {
			return 0, err
		}

		return dbgen.New(tx).AddCollectionItems(ctx, dbgen.AddCollectionItemsParams{CollectionID: id, ItemIds: itemIDs})
	})

	return int(n), err
}

func (r *Repository) AddItemByName(ctx context.Context, itemID string, names []string, addedBy domain.AddedBy) (int, error) {
	n, err := db.WithTxReturning(ctx, r.Pool, func(tx pgx.Tx) (int64, error) {
		return dbgen.New(tx).AddItemByName(ctx, dbgen.AddItemByNameParams{ItemID: itemID, Names: names, AddedBy: string(addedBy)})
	})

	return int(n), err
}

func (r *Repository) RemoveItem(ctx context.Context, id, itemID string) error {
	n, err := db.WithTxReturning(ctx, r.Pool, func(tx pgx.Tx) (int64, error) {
		return dbgen.New(tx).ArchiveCollectionItem(ctx, dbgen.ArchiveCollectionItemParams{CollectionID: id, ItemID: itemID})
	})
	if err == nil && n == 0 {
		err = r.Table.Missing(pgx.ErrNoRows)
	}

	return err
}

func (r *Repository) OutcomeRows(ctx context.Context, id string) ([]domain.OutcomeRow, error) {
	var out []domain.OutcomeRow

	err := db.WithTx(ctx, r.Pool, func(tx pgx.Tx) error {
		if err := r.require(ctx, tx, id); err != nil {
			return err
		}

		rows, err := dbgen.New(tx).OutcomeRows(ctx, id)
		if err != nil {
			return err
		}

		out = lo.Map(rows, func(r dbgen.OutcomeRowsRow, _ int) domain.OutcomeRow {
			return domain.OutcomeRow{ItemID: r.ID, Ingredients: jsonList[string](r.Ingredients), Places: lo.Map(jsonList[placeJSON](r.Places), placeJSON.domain)}
		})

		return nil
	})

	return out, err
}

type placeJSON struct {
	Name    string `json:"name"`
	Address string `json:"address"`
	City    string `json:"city"`
	Country string `json:"country"`
}

func (p placeJSON) domain(_ int) domain.Place {
	return domain.Place{Name: p.Name, Address: p.Address, City: p.City, Country: p.Country}
}

func jsonList[T any](raw string) []T {
	var out []T
	if json.Unmarshal([]byte(raw), &out) != nil {
		return nil
	}

	return out
}

func collection(c dbgen.CollectionsByIDsRow) *domain.Collection {
	return &domain.Collection{
		ID: c.ID, Name: c.Name, Origin: c.Origin, ItemCount: int(c.ItemCount), PublicSlug: c.PublicSlug.String,
		Outcomes: c.Outcomes, CreatedAt: c.CreatedAt.Time,
	}
}

func nameTaken(err error) error {
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == uniqueViolation {
		return ierr.Wrap(err, ierr.CodeNameTaken, "a folder with this name already exists")
	}

	return err
}
