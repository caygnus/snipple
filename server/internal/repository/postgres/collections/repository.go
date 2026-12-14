package collections

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/db"
	domain "github.com/omkar273/snipple/server/internal/domain/collections"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	"github.com/omkar273/snipple/server/internal/repository/postgres/collections/dbgen"
)

const uniqueViolation = "23505"

type Repository struct{ pool *pgxpool.Pool }

func New(pool *pgxpool.Pool) *Repository { return &Repository{pool: pool} }

func errNotFound() error { return ierr.New(ierr.CodeCollectionNotFound, "collection not found") }

func (r *Repository) List(ctx context.Context, userID uuid.UUID) ([]domain.Collection, error) {
	var out []domain.Collection

	err := db.WithUser(ctx, r.pool, userID, func(tx pgx.Tx) (err error) { //nolint:nonamedreturns // the closure assigns the outer result
		out, err = list(ctx, tx, pgtype.Text{})

		return err
	})

	return out, err //nolint:wrapcheck // errors are classified where they arise
}

func (r *Repository) Create(ctx context.Context, userID uuid.UUID, id, name string) (domain.Collection, error) {
	return r.write(ctx, userID, id, func(q *dbgen.Queries) error {
		return nameTaken(q.InsertCollection(ctx, dbgen.InsertCollectionParams{ID: id, Name: name}))
	})
}

func (r *Repository) Rename(ctx context.Context, userID uuid.UUID, id, name string) (domain.Collection, error) {
	return r.write(ctx, userID, id, func(q *dbgen.Queries) error {
		n, err := q.RenameCollection(ctx, dbgen.RenameCollectionParams{ID: id, Name: name})
		if err != nil {
			return nameTaken(err)
		}

		return foundOne(n)
	})
}

func (r *Repository) Publish(ctx context.Context, userID uuid.UUID, id, slug string) (domain.Collection, error) {
	return r.write(ctx, userID, id, func(q *dbgen.Queries) error {
		n, err := q.PublishCollection(ctx, dbgen.PublishCollectionParams{ID: id, Slug: slug})
		if err != nil {
			return err //nolint:wrapcheck // an unclassified database error is a generic 500
		}

		return foundOne(n)
	})
}

func (r *Repository) Unpublish(ctx context.Context, userID uuid.UUID, id string) (domain.Collection, error) {
	return r.write(ctx, userID, id, func(q *dbgen.Queries) error {
		n, err := q.UnpublishCollection(ctx, id)
		if err != nil {
			return err //nolint:wrapcheck // an unclassified database error is a generic 500
		}

		return foundOne(n)
	})
}

func (r *Repository) Archive(ctx context.Context, userID uuid.UUID, id string) error {
	return r.exec(ctx, userID, func(q *dbgen.Queries) error {
		n, err := q.ArchiveCollection(ctx, id)
		if err != nil {
			return err //nolint:wrapcheck // an unclassified database error is a generic 500
		}

		return foundOne(n)
	})
}

func (r *Repository) AddItems(ctx context.Context, userID uuid.UUID, id string, itemIDs []string) error {
	return r.exec(ctx, userID, func(q *dbgen.Queries) error {
		active, err := q.CollectionActive(ctx, id)
		if err != nil {
			return err //nolint:wrapcheck // an unclassified database error is a generic 500
		}

		if !active {
			return errNotFound()
		}

		return q.AddCollectionItems(ctx, dbgen.AddCollectionItemsParams{CollectionID: id, ItemIds: itemIDs}) //nolint:wrapcheck // an unclassified database error is a generic 500
	})
}

func (r *Repository) RemoveItem(ctx context.Context, userID uuid.UUID, id, itemID string) error {
	return r.exec(ctx, userID, func(q *dbgen.Queries) error {
		n, err := q.ArchiveCollectionItem(ctx, dbgen.ArchiveCollectionItemParams{CollectionID: id, ItemID: itemID})
		if err != nil {
			return err //nolint:wrapcheck // an unclassified database error is a generic 500
		}

		return foundOne(n)
	})
}

func (r *Repository) OutcomeRows(ctx context.Context, userID uuid.UUID, id string) ([]domain.OutcomeRow, error) {
	var out []domain.OutcomeRow

	err := r.exec(ctx, userID, func(q *dbgen.Queries) error {
		active, err := q.CollectionActive(ctx, id)
		if err != nil {
			return err //nolint:wrapcheck // an unclassified database error is a generic 500
		}

		if !active {
			return errNotFound()
		}

		rows, err := q.OutcomeRows(ctx, id)
		if err != nil {
			return err //nolint:wrapcheck // an unclassified database error is a generic 500
		}

		out = lo.Map(rows, func(r dbgen.OutcomeRowsRow, _ int) domain.OutcomeRow {
			return domain.OutcomeRow{ItemID: r.ID, Ingredients: jsonList[string](r.Ingredients), Places: lo.Map(jsonList[placeJSON](r.Places), placeJSON.domain)}
		})

		return nil
	})

	return out, err //nolint:wrapcheck // errors are classified where they arise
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

func (r *Repository) exec(ctx context.Context, userID uuid.UUID, fn func(q *dbgen.Queries) error) error {
	return db.WithUser(ctx, r.pool, userID, func(tx pgx.Tx) error { //nolint:wrapcheck // errors are classified where they arise
		return fn(dbgen.New(tx))
	})
}

func (r *Repository) write(ctx context.Context, userID uuid.UUID, id string, fn func(q *dbgen.Queries) error) (domain.Collection, error) {
	var out domain.Collection

	err := db.WithUser(ctx, r.pool, userID, func(tx pgx.Tx) error {
		if err := fn(dbgen.New(tx)); err != nil {
			return err
		}

		rows, err := list(ctx, tx, pgtype.Text{String: id, Valid: true})
		if err != nil {
			return err
		}

		out = rows[0]

		return nil
	})

	return out, err //nolint:wrapcheck // errors are classified where they arise
}

func list(ctx context.Context, tx pgx.Tx, id pgtype.Text) ([]domain.Collection, error) {
	rows, err := dbgen.New(tx).ListCollections(ctx, id)
	if err != nil {
		return nil, err //nolint:wrapcheck // an unclassified database error is a generic 500
	}

	return lo.Map(rows, func(c dbgen.ListCollectionsRow, _ int) domain.Collection {
		return domain.Collection{
			ID: c.ID, Name: c.Name, Origin: c.Origin, ItemCount: int(c.ItemCount), PublicSlug: c.PublicSlug.String,
			Outcomes: c.Outcomes, CreatedAt: c.CreatedAt.Time,
		}
	}), nil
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
