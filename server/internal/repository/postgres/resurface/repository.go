package resurface

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/db"
	"github.com/omkar273/snipple/server/internal/domain/items"
	domain "github.com/omkar273/snipple/server/internal/domain/resurface"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	itemspostgres "github.com/omkar273/snipple/server/internal/repository/postgres/items"
	"github.com/omkar273/snipple/server/internal/repository/postgres/resurface/dbgen"
)

type Repository struct{ pool *pgxpool.Pool }

func New(pool *pgxpool.Pool) *Repository { return &Repository{pool: pool} }

func notFound(err error, message string) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ierr.New(ierr.CodeNotFound, message)
	}

	return err
}

func timestamptz(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }

func (r *Repository) CreateReminder(ctx context.Context, id, itemID string, dueAt time.Time) (*domain.Reminder, error) {
	reminder := domain.Reminder{ID: id, ItemID: itemID, DueAt: dueAt}

	err := db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		cards, err := itemspostgres.Cards(ctx, tx, []string{itemID})
		if err != nil {
			return err
		}

		if len(cards) == 0 {
			return ierr.New(ierr.CodeNotFound, "item not found")
		}

		reminder.Card = cards[0]

		return dbgen.New(tx).InsertReminder(ctx, dbgen.InsertReminderParams{ID: id, ItemID: itemID, DueAt: timestamptz(dueAt)})
	})
	if err != nil {
		return nil, err
	}

	return &reminder, nil
}

func (r *Repository) ListReminders(ctx context.Context) ([]domain.Reminder, error) {
	var out []domain.Reminder

	err := db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		rows, err := dbgen.New(tx).ListReminders(ctx)
		if err != nil {
			return err
		}

		cards, err := itemspostgres.Cards(ctx, tx, lo.Map(rows, func(r dbgen.ListRemindersRow, _ int) string { return r.ItemID }))
		if err != nil {
			return err
		}

		byID := lo.KeyBy(cards, func(c items.Card) string { return c.ID })
		out = lo.FilterMap(rows, func(r dbgen.ListRemindersRow, _ int) (domain.Reminder, bool) {
			card, ok := byID[r.ItemID]

			return domain.Reminder{
				ID: r.ID, ItemID: r.ItemID, DueAt: r.DueAt.Time, SentAt: lo.Ternary(r.SentAt.Valid, &r.SentAt.Time, nil), Card: card,
			}, ok
		})

		return nil
	})

	return out, err
}

func (r *Repository) ArchiveReminder(ctx context.Context, id string) error {
	n, err := db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (int64, error) { return dbgen.New(tx).ArchiveReminder(ctx, id) })
	if err == nil && n == 0 {
		err = ierr.New(ierr.CodeNotFound, "reminder not found")
	}

	return err
}

func (r *Repository) UnsentReminder(ctx context.Context, id string) (*domain.DueReminder, error) {
	row, err := db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (dbgen.GetUnsentReminderRow, error) { return dbgen.New(tx).GetUnsentReminder(ctx, id) })
	if err != nil {
		return nil, notFound(err, "reminder not found")
	}

	return &domain.DueReminder{ItemID: row.ItemID, Title: row.Title.String, URL: row.Url}, nil
}

func (r *Repository) MarkReminderSent(ctx context.Context, id string) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error { return dbgen.New(tx).MarkReminderSent(ctx, id) })
}

func (r *Repository) ClaimDevice(ctx context.Context, token string) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error { return dbgen.New(tx).ClaimDevice(ctx, token) })
}

func (r *Repository) ListActiveDevices(ctx context.Context) ([]domain.Device, error) {
	rows, err := db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) ([]dbgen.ListActiveDevicesRow, error) { return dbgen.New(tx).ListActiveDevices(ctx) })
	if err != nil {
		return nil, err
	}

	return lo.Map(rows, func(r dbgen.ListActiveDevicesRow, _ int) domain.Device {
		return domain.Device{ID: r.ID, Token: r.FcmToken}
	}), nil
}

func (r *Repository) ArchiveDevice(ctx context.Context, token string) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error { return dbgen.New(tx).ArchiveDevice(ctx, token) })
}

func (r *Repository) ArchiveDeviceByID(ctx context.Context, id uuid.UUID) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error { return dbgen.New(tx).ArchiveDeviceByID(ctx, id) })
}

func (r *Repository) UsersDueForDigest(ctx context.Context, now time.Time) ([]uuid.UUID, error) {
	return db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) ([]uuid.UUID, error) { return dbgen.New(tx).UsersDueForDigest(ctx, timestamptz(now)) })
}

func (r *Repository) DigestCandidates(ctx context.Context, now time.Time) ([]domain.DigestCandidate, error) {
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

func (r *Repository) InsertDigest(ctx context.Context, id string, itemIDs []string) (*domain.DigestRecord, error) {
	row, err := db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (dbgen.InsertDigestRow, error) {
		return dbgen.New(tx).InsertDigest(ctx, dbgen.InsertDigestParams{ID: id, ItemIds: itemIDs})
	})
	if err != nil {
		return nil, err
	}

	return &domain.DigestRecord{ID: row.ID, ItemIDs: row.ItemIds, Channels: row.Channels}, nil
}

func (r *Repository) RecentDigest(ctx context.Context, now time.Time) (recent *domain.DigestRecord, found bool, err error) {
	row, err := db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (dbgen.RecentDigestRow, error) {
		return dbgen.New(tx).RecentDigest(ctx, timestamptz(now))
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false, nil
	}

	if err != nil {
		return nil, false, err
	}

	return &domain.DigestRecord{ID: row.ID, ItemIDs: row.ItemIds, Channels: row.Channels}, true, nil
}

func (r *Repository) DigestItems(ctx context.Context, ids []string) ([]domain.DigestItem, error) {
	rows, err := db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) ([]dbgen.DigestItemsRow, error) { return dbgen.New(tx).DigestItems(ctx, ids) })
	if err != nil {
		return nil, err
	}

	byID := lo.KeyBy(rows, func(r dbgen.DigestItemsRow) string { return r.ID })

	return lo.FilterMap(ids, func(id string, _ int) (domain.DigestItem, bool) {
		row, ok := byID[id]

		return domain.DigestItem{ID: row.ID, Title: row.Title.String, URL: row.Url}, ok
	}), nil
}

func (r *Repository) AddDigestChannel(ctx context.Context, id, channel string) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		return dbgen.New(tx).AddDigestChannel(ctx, dbgen.AddDigestChannelParams{ID: id, Channel: channel})
	})
}

func (r *Repository) LatestDigest(ctx context.Context) (*domain.Digest, error) {
	var out domain.Digest

	err := db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		row, err := dbgen.New(tx).LatestDigest(ctx)
		if err != nil {
			return notFound(err, "no digest yet")
		}

		out = domain.Digest{ID: row.ID, SentAt: row.SentAt.Time, ItemIDs: row.ItemIds}
		out.Cards, err = itemspostgres.Cards(ctx, tx, row.ItemIds)

		return err
	})
	if err != nil {
		return nil, err
	}

	return &out, nil
}

func (r *Repository) MarkDigestOpened(ctx context.Context, id string) (first bool, sentAt time.Time, err error) {
	row, err := db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (dbgen.MarkDigestOpenedRow, error) { return dbgen.New(tx).MarkDigestOpened(ctx, id) })
	if err != nil {
		return false, time.Time{}, notFound(err, "digest not found")
	}

	return row.FirstOpen, row.SentAt.Time, nil
}
