package resurface

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/samber/lo"

	domain "github.com/omkar273/snipple/server/internal/domain/resurface"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	"github.com/omkar273/snipple/server/internal/repository/postgres/resurface/dbgen"
)

func InsertReminder(ctx context.Context, tx pgx.Tx, id, itemID string, dueAt time.Time) error {
	err := dbgen.New(tx).InsertReminder(ctx, dbgen.InsertReminderParams{
		ID: id, ItemID: itemID, DueAt: pgtype.Timestamptz{Time: dueAt, Valid: true},
	})

	return err //nolint:wrapcheck // an unclassified database error is a generic 500
}

func ListReminders(ctx context.Context, tx pgx.Tx) ([]domain.Reminder, error) {
	rows, err := dbgen.New(tx).ListReminders(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // an unclassified database error is a generic 500
	}

	return lo.Map(rows, func(r dbgen.ListRemindersRow, _ int) domain.Reminder {
		var sent *time.Time
		if r.SentAt.Valid {
			sent = &r.SentAt.Time
		}

		return domain.Reminder{ID: r.ID, ItemID: r.ItemID, DueAt: r.DueAt.Time, SentAt: sent}
	}), nil
}

func ArchiveReminder(ctx context.Context, tx pgx.Tx, id string) (bool, error) {
	n, err := dbgen.New(tx).ArchiveReminder(ctx, id)

	return n > 0, err //nolint:wrapcheck // an unclassified database error is a generic 500
}

func ClaimDevice(ctx context.Context, tx pgx.Tx, token string) error {
	return dbgen.New(tx).ClaimDevice(ctx, token) //nolint:wrapcheck // an unclassified database error is a generic 500
}

func ArchiveDevice(ctx context.Context, tx pgx.Tx, token string) error {
	return dbgen.New(tx).ArchiveDevice(ctx, token) //nolint:wrapcheck // an unclassified database error is a generic 500
}

func GetUnsentReminder(ctx context.Context, tx pgx.Tx, id string) (domain.DueReminder, bool, error) {
	row, err := dbgen.New(tx).GetUnsentReminder(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.DueReminder{}, false, nil
	}

	if err != nil {
		return domain.DueReminder{}, false, err //nolint:wrapcheck // an unclassified database error is a generic 500
	}

	return domain.DueReminder{ItemID: row.ItemID, Title: row.Title.String, URL: row.Url}, true, nil
}

func MarkReminderSent(ctx context.Context, tx pgx.Tx, id string) error {
	return dbgen.New(tx).MarkReminderSent(ctx, id) //nolint:wrapcheck // an unclassified database error is a generic 500
}

func ListActiveDevices(ctx context.Context, tx pgx.Tx) ([]domain.Device, error) {
	rows, err := dbgen.New(tx).ListActiveDevices(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // an unclassified database error is a generic 500
	}

	return lo.Map(rows, func(r dbgen.ListActiveDevicesRow, _ int) domain.Device {
		return domain.Device{ID: r.ID, Token: r.FcmToken}
	}), nil
}

func ArchiveDeviceByID(ctx context.Context, tx pgx.Tx, id uuid.UUID) error {
	return dbgen.New(tx).ArchiveDeviceByID(ctx, id) //nolint:wrapcheck // an unclassified database error is a generic 500
}

func DigestCandidates(ctx context.Context, tx pgx.Tx, now time.Time) ([]domain.DigestCandidate, error) {
	rows, err := dbgen.New(tx).DigestCandidates(ctx, pgtype.Timestamptz{Time: now, Valid: true})
	if err != nil {
		return nil, err //nolint:wrapcheck // an unclassified database error is a generic 500
	}

	return lo.Map(rows, func(r dbgen.DigestCandidatesRow, _ int) domain.DigestCandidate {
		return domain.DigestCandidate{ID: r.ID, SavedAt: r.SavedAt.Time, Opened: r.Opened, Related: r.Related}
	}), nil
}

func LatestDigest(ctx context.Context, tx pgx.Tx) (domain.Digest, error) {
	r, err := dbgen.New(tx).LatestDigest(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Digest{}, ierr.New(ierr.CodeNotFound, "no digest yet")
	}

	return domain.Digest{ID: r.ID, SentAt: r.SentAt.Time, ItemIDs: r.ItemIds}, err //nolint:wrapcheck // an unclassified database error is a generic 500
}

func MarkDigestOpened(ctx context.Context, tx pgx.Tx, id string) (bool, time.Time, error) {
	r, err := dbgen.New(tx).MarkDigestOpened(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, time.Time{}, ierr.New(ierr.CodeNotFound, "digest not found")
	}

	return r.FirstOpen, r.SentAt.Time, err //nolint:wrapcheck // an unclassified database error is a generic 500
}

func UsersDueForDigest(ctx context.Context, tx pgx.Tx, now time.Time) ([]uuid.UUID, error) {
	ids, err := dbgen.New(tx).UsersDueForDigest(ctx, pgtype.Timestamptz{Time: now, Valid: true})

	return ids, err //nolint:wrapcheck // an unclassified database error is a generic 500
}

func RecentDigest(ctx context.Context, tx pgx.Tx, now time.Time) (domain.DigestRecord, bool, error) {
	r, err := dbgen.New(tx).RecentDigest(ctx, pgtype.Timestamptz{Time: now, Valid: true})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.DigestRecord{}, false, nil
	}

	return domain.DigestRecord{ID: r.ID, ItemIDs: r.ItemIds, Channels: r.Channels}, err == nil, err //nolint:wrapcheck // an unclassified database error is a generic 500
}

func InsertDigest(ctx context.Context, tx pgx.Tx, id string, itemIDs []string) (domain.DigestRecord, error) {
	r, err := dbgen.New(tx).InsertDigest(ctx, dbgen.InsertDigestParams{ID: id, ItemIds: itemIDs})

	return domain.DigestRecord{ID: r.ID, ItemIDs: r.ItemIds, Channels: r.Channels}, err //nolint:wrapcheck // an unclassified database error is a generic 500
}

func DigestItems(ctx context.Context, tx pgx.Tx, ids []string) ([]domain.DigestItem, error) {
	rows, err := dbgen.New(tx).DigestItems(ctx, ids)
	if err != nil {
		return nil, err //nolint:wrapcheck // an unclassified database error is a generic 500
	}

	return lo.Map(rows, func(r dbgen.DigestItemsRow, _ int) domain.DigestItem {
		return domain.DigestItem{ID: r.ID, Title: r.Title.String, URL: r.Url}
	}), nil
}

func AddDigestChannel(ctx context.Context, tx pgx.Tx, id, channel string) error {
	return dbgen.New(tx).AddDigestChannel(ctx, dbgen.AddDigestChannelParams{ID: id, Channel: channel}) //nolint:wrapcheck // an unclassified database error is a generic 500
}
