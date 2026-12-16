package collections

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/db"
	domain "github.com/omkar273/snipple/server/internal/domain/collections"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	"github.com/omkar273/snipple/server/internal/repository/postgres/collections/dbgen"
	"github.com/omkar273/snipple/server/internal/types"
)

const uniqueViolation = "23505"

type Repository struct{ pool *pgxpool.Pool }

func New(pool *pgxpool.Pool) *Repository { return &Repository{pool: pool} }

func errNotFound() error { return ierr.New(ierr.CodeCollectionNotFound, "collection not found") }

func (r *Repository) List(ctx context.Context, f domain.ListFilter) (*types.Page[domain.Collection], error) {
	return db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (*types.Page[domain.Collection], error) { return List(ctx, tx, f) })
}

func (r *Repository) Count(ctx context.Context, f domain.ListFilter) (int, error) {
	return db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (int, error) { return Count(ctx, tx, f) })
}

func (r *Repository) Create(ctx context.Context, id, name string) (*domain.Collection, error) {
	var out *domain.Collection

	err := r.exec(ctx, func(q *dbgen.Queries) error {
		row, err := q.InsertCollection(ctx, dbgen.InsertCollectionParams{ID: id, Name: name})
		out = collection(dbgen.CollectionsByIDsRow(row))

		return nameTaken(err)
	})
	if err != nil {
		return nil, err
	}

	return out, nil
}

func (r *Repository) Rename(ctx context.Context, id, name string) (*domain.Collection, error) {
	return r.update(ctx, dbgen.UpdateCollectionParams{ID: id, Name: pgtype.Text{String: name, Valid: true}})
}

func (r *Repository) Publish(ctx context.Context, id, slug string) (*domain.Collection, error) {
	return r.update(ctx, dbgen.UpdateCollectionParams{ID: id, Slug: pgtype.Text{String: slug, Valid: true}})
}

func (r *Repository) Unpublish(ctx context.Context, id string) (*domain.Collection, error) {
	return r.update(ctx, dbgen.UpdateCollectionParams{ID: id, Unpublish: true})
}

func (r *Repository) update(ctx context.Context, p dbgen.UpdateCollectionParams) (*domain.Collection, error) {
	var out *domain.Collection

	err := r.exec(ctx, func(q *dbgen.Queries) error {
		row, err := q.UpdateCollection(ctx, p)
		if errors.Is(err, pgx.ErrNoRows) {
			return errNotFound()
		}

		out = collection(dbgen.CollectionsByIDsRow(row))

		return nameTaken(err)
	})
	if err != nil {
		return nil, err
	}

	return out, nil
}

func (r *Repository) Archive(ctx context.Context, id string) error {
	return r.exec(ctx, func(q *dbgen.Queries) error {
		n, err := q.ArchiveCollection(ctx, id)
		if err != nil {
			return err
		}

		return foundOne(n)
	})
}

func (r *Repository) AddItems(ctx context.Context, id string, itemIDs []string) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		if err := Require(ctx, tx, id); err != nil {
			return err
		}

		return dbgen.New(tx).AddCollectionItems(ctx, dbgen.AddCollectionItemsParams{CollectionID: id, ItemIds: itemIDs})
	})
}

func (r *Repository) RemoveItem(ctx context.Context, id, itemID string) error {
	return r.exec(ctx, func(q *dbgen.Queries) error {
		n, err := q.ArchiveCollectionItem(ctx, dbgen.ArchiveCollectionItemParams{CollectionID: id, ItemID: itemID})
		if err != nil {
			return err
		}

		return foundOne(n)
	})
}

func (r *Repository) OutcomeRows(ctx context.Context, id string) ([]domain.OutcomeRow, error) {
	var out []domain.OutcomeRow

	err := db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		if err := Require(ctx, tx, id); err != nil {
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

func (r *Repository) exec(ctx context.Context, fn func(q *dbgen.Queries) error) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		return fn(dbgen.New(tx))
	})
}

func collection(c dbgen.CollectionsByIDsRow) *domain.Collection {
	return &domain.Collection{
		ID: c.ID, Name: c.Name, Origin: c.Origin, ItemCount: int(c.ItemCount), PublicSlug: c.PublicSlug.String,
		Outcomes: c.Outcomes, CreatedAt: c.CreatedAt.Time,
	}
}

func foundOne(n int64) error {
	if n == 0 {
		return errNotFound()
	}

	return nil
}

func nameTaken(err error) error {
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == uniqueViolation {
		return ierr.Wrap(err, ierr.CodeNameTaken, "a folder with this name already exists")
	}

	return err
}
