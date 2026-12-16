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

func reminderConds(f domain.ReminderFilter) listquery.Conds {
	var out listquery.Conds

	out.Add(true, "exists (select 1 from app.items i where i.id = d.item_id and i.record_status = 'active')")
	out.Add(f.State == domain.ReminderSent, "d.sent_at is not null")
	out.Add(f.State == domain.ReminderUnsent, "d.sent_at is null")

	return out
}

func reminder(r dbgen.RemindersByIDsRow) domain.Reminder {
	return domain.Reminder{ID: r.ID, ItemID: r.ItemID, DueAt: r.DueAt.Time, SentAt: lo.Ternary(r.SentAt.Valid, &r.SentAt.Time, nil)}
}

func loadReminders(ctx context.Context, tx pgx.Tx, ids []string, expand []types.Expand) ([]domain.Reminder, error) {
	rows, err := dbgen.New(tx).RemindersByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}

	reminders := lo.Map(rows, func(r dbgen.RemindersByIDsRow, _ int) domain.Reminder { return reminder(r) })
	if !slices.Contains(expand, types.ExpandCards) {
		return reminders, nil
	}

	cards, err := itemspostgres.Cards(ctx, tx, lo.Map(reminders, func(r domain.Reminder, _ int) string { return r.ItemID }))
	if err != nil {
		return nil, err
	}

	cardByID := lo.KeyBy(cards, func(c items.Card) string { return c.ID })

	return lo.FilterMap(reminders, func(r domain.Reminder, _ int) (domain.Reminder, bool) {
		card, ok := cardByID[r.ItemID]
		r.Card = card

		return r, ok
	}), nil
}

type Reminders struct {
	listquery.Reader[domain.Reminder, domain.ReminderFilter]
}

func NewReminders(pool *pgxpool.Pool) *Reminders {
	return &Reminders{listquery.Reader[domain.Reminder, domain.ReminderFilter]{
		Pool:  pool,
		Table: listquery.Table{Name: "app.reminders", Record: "reminder", SortBy: []types.SortField{types.SortDueAt, types.SortCreatedAt}},
		Conds: reminderConds, Load: loadReminders, ID: func(r domain.Reminder) string { return r.ID },
	}}
}

func (r *Reminders) Create(ctx context.Context, n domain.Reminder) (*domain.Reminder, error) {
	return db.WithTxReturning(ctx, r.Pool, func(tx pgx.Tx) (*domain.Reminder, error) {
		found, err := itemspostgres.List(ctx, tx, items.ListFilter{IDs: []string{n.ItemID}})
		if err != nil {
			return nil, err
		}

		if len(found.Items) == 0 {
			return nil, ierr.New(ierr.CodeNotFound, "item not found")
		}

		row, err := dbgen.New(tx).InsertReminder(ctx, dbgen.InsertReminderParams{ID: n.ID, ItemID: n.ItemID, DueAt: timestamptz(n.DueAt)})
		if err != nil {
			return nil, err
		}

		created := reminder(dbgen.RemindersByIDsRow(row))
		created.Card = found.Items[0]

		return &created, nil
	})
}

func (r *Reminders) Update(ctx context.Context, id string, c domain.ReminderChanges) (*domain.Reminder, error) {
	row, err := db.WithTxReturning(ctx, r.Pool, func(tx pgx.Tx) (dbgen.UpdateReminderRow, error) {
		return dbgen.New(tx).UpdateReminder(ctx, dbgen.UpdateReminderParams{
			ID:           id,
			SentAt:       pgtype.Timestamptz{Time: lo.FromPtr(c.SentAt), Valid: c.SentAt != nil},
			RecordStatus: pgtype.Text{String: string(lo.FromPtr(c.RecordStatus)), Valid: c.RecordStatus != nil},
		})
	})
	if err != nil {
		return nil, r.Table.Missing(err)
	}

	return new(reminder(dbgen.RemindersByIDsRow(row))), nil
}

func (r *Reminders) Delete(ctx context.Context, id string) error {
	_, err := r.Update(ctx, id, domain.ReminderChanges{RecordStatus: new(types.RecordArchived)})

	return err
}

func timestamptz(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }

func loadDevices(ctx context.Context, tx pgx.Tx, ids []string, _ []types.Expand) ([]domain.Device, error) {
	rows, err := dbgen.New(tx).DevicesByIDs(ctx, ids)

	return lo.Map(rows, func(d dbgen.DevicesByIDsRow, _ int) domain.Device { return domain.Device{ID: d.ID, Token: d.FcmToken} }), err
}

type Devices struct {
	listquery.Reader[domain.Device, types.BaseFilter]
}

func NewDevices(pool *pgxpool.Pool) *Devices {
	return &Devices{listquery.Reader[domain.Device, types.BaseFilter]{
		Pool:  pool,
		Table: listquery.Table{Name: "app.devices", Record: "device", SortBy: []types.SortField{types.SortCreatedAt}},
		Load:  loadDevices, ID: func(d domain.Device) string { return d.ID.String() },
	}}
}

func (r *Devices) Claim(ctx context.Context, token string) error {
	return db.WithTx(ctx, r.Pool, func(tx pgx.Tx) error { return dbgen.New(tx).ClaimDevice(ctx, token) })
}

func (r *Devices) Delete(ctx context.Context, token string) error {
	return db.WithTx(ctx, r.Pool, func(tx pgx.Tx) error { return dbgen.New(tx).ArchiveDevice(ctx, token) })
}
