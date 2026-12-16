package resurface

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/db"
	domain "github.com/omkar273/snipple/server/internal/domain/resurface"
	"github.com/omkar273/snipple/server/internal/repository/postgres/listquery"
	"github.com/omkar273/snipple/server/internal/repository/postgres/resurface/dbgen"
	"github.com/omkar273/snipple/server/internal/types"
)

func digest(r dbgen.DigestsByIDsRow) domain.Digest {
	return domain.Digest{ID: r.ID, SentAt: r.SentAt.Time, ItemIDs: r.ItemIds, Channels: r.Channels}
}

func loadDigests(ctx context.Context, tx pgx.Tx, ids []string, _ []types.Expand) ([]domain.Digest, error) {
	rows, err := dbgen.New(tx).DigestsByIDs(ctx, ids)

	return lo.Map(rows, func(d dbgen.DigestsByIDsRow, _ int) domain.Digest { return digest(d) }), err
}

type Digests struct {
	listquery.Reader[domain.Digest, types.BaseFilter]
}

func NewDigests(pool *pgxpool.Pool) *Digests {
	return &Digests{listquery.Reader[domain.Digest, types.BaseFilter]{
		Pool:  pool,
		Table: listquery.Table{Name: "app.digest_events", Record: "digest", SortBy: []types.SortField{types.SortSentAt}, NoArchive: true},
		Load:  loadDigests, ID: func(d domain.Digest) string { return d.ID },
	}}
}

func (r *Digests) DueAllUsers(ctx context.Context, now time.Time) ([]uuid.UUID, error) {
	return db.WithTxReturning(ctx, r.Pool, func(tx pgx.Tx) ([]uuid.UUID, error) {
		return dbgen.New(tx).UsersDueForDigest(ctx, timestamptz(now))
	})
}

func (r *Digests) Candidates(ctx context.Context, now time.Time) ([]domain.DigestCandidate, error) {
	rows, err := db.WithTxReturning(ctx, r.Pool, func(tx pgx.Tx) ([]dbgen.DigestCandidatesRow, error) {
		return dbgen.New(tx).DigestCandidates(ctx, timestamptz(now))
	})
	if err != nil {
		return nil, err
	}

	return lo.Map(rows, func(r dbgen.DigestCandidatesRow, _ int) domain.DigestCandidate {
		return domain.DigestCandidate{ID: r.ID, SavedAt: r.SavedAt.Time, Opened: r.Opened, Related: r.Related}
	}), nil
}

func (r *Digests) Create(ctx context.Context, d domain.Digest) (*domain.Digest, error) {
	row, err := db.WithTxReturning(ctx, r.Pool, func(tx pgx.Tx) (dbgen.InsertDigestRow, error) {
		return dbgen.New(tx).InsertDigest(ctx, dbgen.InsertDigestParams{ID: d.ID, ItemIds: d.ItemIDs})
	})
	if err != nil {
		return nil, err
	}

	return new(digest(dbgen.DigestsByIDsRow(row))), nil
}

func (r *Digests) AddChannel(ctx context.Context, id, channel string) error {
	return db.WithTx(ctx, r.Pool, func(tx pgx.Tx) error {
		return dbgen.New(tx).AddDigestChannel(ctx, dbgen.AddDigestChannelParams{ID: id, Channel: channel})
	})
}

func (r *Digests) MarkOpened(ctx context.Context, id string) (first bool, sentAt time.Time, err error) {
	row, err := db.WithTxReturning(ctx, r.Pool, func(tx pgx.Tx) (dbgen.MarkDigestOpenedRow, error) {
		return dbgen.New(tx).MarkDigestOpened(ctx, id)
	})

	return row.FirstOpen, row.SentAt.Time, r.Table.Missing(err)
}
