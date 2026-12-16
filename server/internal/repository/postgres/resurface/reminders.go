package resurface

import (
	"context"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/db"
	"github.com/omkar273/snipple/server/internal/domain/items"
	domain "github.com/omkar273/snipple/server/internal/domain/resurface"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	itemspostgres "github.com/omkar273/snipple/server/internal/repository/postgres/items"
	"github.com/omkar273/snipple/server/internal/repository/postgres/listquery"
	"github.com/omkar273/snipple/server/internal/repository/postgres/resurface/dbgen"
	"github.com/omkar273/snipple/server/internal/types"
)

var reminderTable = listquery.Table{Name: "app.reminders", SortBy: "due_at"}

func reminderConds(f domain.ReminderFilter) listquery.Conds {
	var out listquery.Conds

	out.Add(true, "exists (select 1 from app.items i where i.id = d.item_id and i.record_status = 'active')")
	out.Add(f.State == domain.ReminderSent, "d.sent_at is not null")
	out.Add(f.State == domain.ReminderUnsent, "d.sent_at is null")

	return out
}

func ListReminders(ctx context.Context, tx pgx.Tx, f domain.ReminderFilter) (*types.Page[domain.Reminder], error) {
	ids, err := listquery.IDs(ctx, tx, reminderTable, f.BaseFilter, reminderConds(f))
	if err != nil {
		return nil, err
	}

	rows, err := dbgen.New(tx).RemindersByIDs(ctx, ids.Items)
	if err != nil {
		return nil, err
	}

	cards, withCards := map[string]items.Card{}, slices.Contains(f.Expand, types.ExpandCards)

	if withCards {
		found, err := itemspostgres.Cards(ctx, tx, lo.Map(rows, func(r dbgen.RemindersByIDsRow, _ int) string { return r.ItemID }))
		if err != nil {
			return nil, err
		}

		cards = lo.KeyBy(found, func(c items.Card) string { return c.ID })
	}

	byID := lo.KeyBy(rows, func(r dbgen.RemindersByIDsRow) string { return r.ID })

	return types.PageWith(ids, lo.FilterMap(ids.Items, func(id string, _ int) (domain.Reminder, bool) {
		r := byID[id]
		card, ok := cards[r.ItemID]

		return domain.Reminder{
			ID: r.ID, ItemID: r.ItemID, DueAt: r.DueAt.Time, SentAt: lo.Ternary(r.SentAt.Valid, &r.SentAt.Time, nil), Card: card,
		}, ok || !withCards
	})), nil
}

type Reminders struct{ pool *pgxpool.Pool }

func NewReminders(pool *pgxpool.Pool) *Reminders { return &Reminders{pool: pool} }

func (r *Reminders) List(ctx context.Context, f domain.ReminderFilter) (*types.Page[domain.Reminder], error) {
	return db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (*types.Page[domain.Reminder], error) { return ListReminders(ctx, tx, f) })
}

func (r *Reminders) Count(ctx context.Context, f domain.ReminderFilter) (int, error) {
	return db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (int, error) {
		return listquery.Count(ctx, tx, reminderTable, f.BaseFilter, reminderConds(f))
	})
}

func (r *Reminders) Create(ctx context.Context, id, itemID string, dueAt time.Time) (*domain.Reminder, error) {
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

func (r *Reminders) Archive(ctx context.Context, id string) error {
	n, err := db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (int64, error) { return dbgen.New(tx).ArchiveReminder(ctx, id) })
	if err == nil && n == 0 {
		err = ierr.New(ierr.CodeNotFound, "reminder not found")
	}

	return err
}

func (r *Reminders) MarkSent(ctx context.Context, id string) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error { return dbgen.New(tx).MarkReminderSent(ctx, id) })
}

func timestamptz(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }

var deviceTable = listquery.Table{Name: "app.devices", SortBy: "created_at"}

type Devices struct{ pool *pgxpool.Pool }

func NewDevices(pool *pgxpool.Pool) *Devices { return &Devices{pool: pool} }

func (r *Devices) List(ctx context.Context, f types.BaseFilter) (*types.Page[domain.Device], error) {
	return db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (*types.Page[domain.Device], error) {
		ids, err := listquery.IDs(ctx, tx, deviceTable, f, nil)
		if err != nil {
			return nil, err
		}

		rows, err := dbgen.New(tx).DevicesByIDs(ctx, ids.Items)
		if err != nil {
			return nil, err
		}

		byID := lo.KeyBy(rows, func(d dbgen.DevicesByIDsRow) string { return d.ID.String() })

		return types.PageWith(ids, lo.Map(ids.Items, func(id string, _ int) domain.Device {
			return domain.Device{ID: byID[id].ID, Token: byID[id].FcmToken}
		})), nil
	})
}

func (r *Devices) Count(ctx context.Context, f types.BaseFilter) (int, error) {
	return db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (int, error) { return listquery.Count(ctx, tx, deviceTable, f, nil) })
}

func (r *Devices) Claim(ctx context.Context, token string) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error { return dbgen.New(tx).ClaimDevice(ctx, token) })
}

func (r *Devices) Archive(ctx context.Context, token string) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error { return dbgen.New(tx).ArchiveDevice(ctx, token) })
}
