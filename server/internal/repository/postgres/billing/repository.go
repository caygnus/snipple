package billing

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/omkar273/snipple/server/internal/db"
	domain "github.com/omkar273/snipple/server/internal/domain/billing"
	"github.com/omkar273/snipple/server/internal/repository/postgres/billing/dbgen"
	"github.com/omkar273/snipple/server/internal/repository/postgres/listquery"
	"github.com/omkar273/snipple/server/internal/types"
)

type Repository struct{ pool *pgxpool.Pool }

func New(pool *pgxpool.Pool) *Repository { return &Repository{pool: pool} }

var table = listquery.Table{Record: "user"}

func account(r dbgen.GetBillingUserRow) *domain.Account {
	a := domain.Account{
		Plan: types.Plan(r.Plan), CustomerID: r.DodoCustomerID.String, SubscriptionID: r.DodoSubscriptionID.String,
		SubscriptionStatus: r.SubscriptionStatus.String, Email: r.Email.String,
	}
	if r.PaidUntil.Valid {
		a.PaidUntil = &r.PaidUntil.Time
	}

	return &a
}

func (r *Repository) Get(ctx context.Context) (*domain.Account, error) {
	row, err := db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (dbgen.GetBillingUserRow, error) { return dbgen.New(tx).GetBillingUser(ctx) })
	if err != nil {
		return nil, table.Missing(err)
	}

	return account(row), nil
}

func (r *Repository) Lock(ctx context.Context) (*domain.Account, error) {
	row, err := db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (dbgen.GetBillingUserForUpdateRow, error) {
		return dbgen.New(tx).GetBillingUserForUpdate(ctx)
	})
	if err != nil {
		return nil, table.Missing(err)
	}

	return account(dbgen.GetBillingUserRow(row)), nil
}

func (r *Repository) Update(ctx context.Context, c domain.Changes) (*domain.Account, error) {
	row, err := db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (dbgen.UpdateBillingUserRow, error) {
		return dbgen.New(tx).UpdateBillingUser(ctx, dbgen.UpdateBillingUserParams{
			Plan: listquery.Text(c.Plan), SubscriptionStatus: listquery.Text(c.SubscriptionStatus), SubscriptionID: listquery.Text(c.SubscriptionID),
			CustomerID: listquery.Text(c.CustomerID), PaidUntil: listquery.Time(c.PaidUntil),
		})
	})
	if err != nil {
		return nil, table.Missing(err)
	}

	return account(dbgen.GetBillingUserRow(row)), nil
}

func (r *Repository) EventSeen(ctx context.Context, webhookID string) (bool, error) {
	return db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (bool, error) { return dbgen.New(tx).PaymentEventSeen(ctx, webhookID) })
}

func (r *Repository) RecordEvent(ctx context.Context, webhookID, kind string) (bool, error) {
	n, err := db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (int64, error) {
		return dbgen.New(tx).InsertPaymentEvent(ctx, dbgen.InsertPaymentEventParams{WebhookID: webhookID, Type: kind})
	})

	return n > 0, err
}

func (r *Repository) UserForCustomerAllUsers(ctx context.Context, customerID string) (uuid.UUID, error) {
	id, err := db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (uuid.UUID, error) { return dbgen.New(tx).UserForDodoCustomer(ctx, customerID) })

	return id, table.Missing(err)
}

func (r *Repository) DueSyncAllUsers(ctx context.Context) ([]uuid.UUID, error) {
	return db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) ([]uuid.UUID, error) { return dbgen.New(tx).UsersDueBillingSync(ctx) })
}

func (r *Repository) OverQuotaAllUsers(ctx context.Context) ([]uuid.UUID, error) {
	return db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) ([]uuid.UUID, error) { return dbgen.New(tx).UsersWithLiveOverQuota(ctx) })
}
