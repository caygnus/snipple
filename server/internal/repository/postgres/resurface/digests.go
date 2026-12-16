package resurface

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/db"
	domain "github.com/omkar273/snipple/server/internal/domain/resurface"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	"github.com/omkar273/snipple/server/internal/repository/postgres/listquery"
	"github.com/omkar273/snipple/server/internal/repository/postgres/resurface/dbgen"
	"github.com/omkar273/snipple/server/internal/types"
)

var digestTable = listquery.Table{Name: "app.digest_events", SortBy: "sent_at", NoArchive: true}

func digestConds(f domain.DigestFilter) listquery.Conds {
	var out listquery.Conds

	out.Add(f.SentAfter != nil, "d.sent_at > ?", f.SentAfter)

	return out
}

type Digests struct{ pool *pgxpool.Pool }

func NewDigests(pool *pgxpool.Pool) *Digests { return &Digests{pool: pool} }

func digest(r dbgen.DigestsByIDsRow) domain.Digest {
	return domain.Digest{ID: r.ID, SentAt: r.SentAt.Time, ItemIDs: r.ItemIds, Channels: r.Channels}
}

func (r *Digests) List(ctx context.Context, f domain.DigestFilter) (*types.Page[domain.Digest], error) {
	return db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (*types.Page[domain.Digest], error) {
		ids, err := listquery.IDs(ctx, tx, digestTable, f.BaseFilter, digestConds(f))
		if err != nil {
			return nil, err
		}

		rows, err := dbgen.New(tx).DigestsByIDs(ctx, ids.Items)
		if err != nil {
			return nil, err
		}

		byID := lo.KeyBy(rows, func(d dbgen.DigestsByIDsRow) string { return d.ID })

		return types.PageWith(ids, lo.Map(ids.Items, func(id string, _ int) domain.Digest { return digest(byID[id]) })), nil
	})
}

func (r *Digests) Count(ctx context.Context, f domain.DigestFilter) (int, error) {
	return db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (int, error) {
		return listquery.Count(ctx, tx, digestTable, f.BaseFilter, digestConds(f))
	})
}

func (r *Digests) UsersDue(ctx context.Context, now time.Time) ([]uuid.UUID, error) {
	return db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) ([]uuid.UUID, error) {
		return dbgen.New(tx).UsersDueForDigest(ctx, timestamptz(now))
	})
}

func (r *Digests) Candidates(ctx context.Context, now time.Time) ([]domain.DigestCandidate, error) {
	rows, err := db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) ([]dbgen.DigestCandidatesRow, error) {
		return dbgen.New(tx).DigestCandidates(ctx, timestamptz(now))
	})
	if err != nil {
		return nil, err
	}

	return lo.Map(rows, func(r dbgen.DigestCandidatesRow, _ int) domain.DigestCandidate {
		return domain.DigestCandidate{ID: r.ID, SavedAt: r.SavedAt.Time, Opened: r.Opened, Related: r.Related}
	}), nil
}

func (r *Digests) Insert(ctx context.Context, id string, itemIDs []string) (*domain.Digest, error) {
	row, err := db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (dbgen.InsertDigestRow, error) {
		return dbgen.New(tx).InsertDigest(ctx, dbgen.InsertDigestParams{ID: id, ItemIds: itemIDs})
	})
	if err != nil {
		return nil, err
	}

	return new(digest(dbgen.DigestsByIDsRow(row))), nil
}

func (r *Digests) AddChannel(ctx context.Context, id, channel string) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		return dbgen.New(tx).AddDigestChannel(ctx, dbgen.AddDigestChannelParams{ID: id, Channel: channel})
	})
}

func (r *Digests) MarkOpened(ctx context.Context, id string) (first bool, sentAt time.Time, err error) {
	row, err := db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (dbgen.MarkDigestOpenedRow, error) {
		return dbgen.New(tx).MarkDigestOpened(ctx, id)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		err = ierr.New(ierr.CodeNotFound, "digest not found")
	}

	return row.FirstOpen, row.SentAt.Time, err
}
