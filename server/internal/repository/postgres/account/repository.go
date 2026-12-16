package account

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/db"
	domain "github.com/omkar273/snipple/server/internal/domain/account"
	"github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/repository/postgres/account/dbgen"
	importspostgres "github.com/omkar273/snipple/server/internal/repository/postgres/imports"
	itemspostgres "github.com/omkar273/snipple/server/internal/repository/postgres/items"
	"github.com/omkar273/snipple/server/internal/types"
)

type Repository struct{ pool *pgxpool.Pool }

func New(pool *pgxpool.Pool) *Repository { return &Repository{pool: pool} }

func (r *Repository) Get(ctx context.Context) (*domain.Account, error) {
	row, err := db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (dbgen.GetAccountRow, error) {
		return dbgen.New(tx).GetAccount(ctx, types.UserID(ctx))
	})
	if err != nil {
		return nil, err
	}

	return account(row), nil
}

func (r *Repository) Update(ctx context.Context, s domain.Settings) (*domain.Account, error) {
	row, err := db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (dbgen.UpdateSettingsRow, error) {
		return dbgen.New(tx).UpdateSettings(ctx, dbgen.UpdateSettingsParams{
			ID:             types.UserID(ctx),
			Timezone:       pgtype.Text{String: lo.FromPtr(s.Timezone), Valid: s.Timezone != nil},
			DigestEnabled:  pgtype.Bool{Bool: lo.FromPtr(s.DigestEnabled), Valid: s.DigestEnabled != nil},
			DigestDow:      pgtype.Int2{Int16: int16(lo.FromPtr(s.DigestDay)), Valid: s.DigestDay != nil},   //nolint:gosec // the contract limits the day to 0..6
			DigestHour:     pgtype.Int2{Int16: int16(lo.FromPtr(s.DigestHour)), Valid: s.DigestHour != nil}, //nolint:gosec // the contract limits the hour to 0..23
			ShareUsageData: pgtype.Bool{Bool: lo.FromPtr(s.ShareUsageData), Valid: s.ShareUsageData != nil},
			AutoFile:       pgtype.Bool{Bool: lo.FromPtr(s.AutoFile), Valid: s.AutoFile != nil},
		})
	})
	if err != nil {
		return nil, err
	}

	return account(dbgen.GetAccountRow(row)), nil
}

func account(row dbgen.GetAccountRow) *domain.Account {
	return &domain.Account{
		ID: row.ID, Email: row.Email.String, Timezone: row.Timezone, DigestEnabled: row.DigestEnabled,
		DigestDay: int(row.DigestDow), DigestHour: int(row.DigestHour),
		TelegramLinked: row.TelegramLinked, ShareUsageData: row.ShareUsageData, AutoFile: row.AutoFile,
	}
}

func (r *Repository) MediaOwners(ctx context.Context) (*domain.MediaOwners, error) {
	var out domain.MediaOwners

	everything := types.BaseFilter{Limit: types.NoLimit, RecordStatuses: types.AnyRecord}

	err := db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		owned, err := itemspostgres.IDs(ctx, tx, items.ListFilter{BaseFilter: everything})
		if err != nil {
			return err
		}

		uploaded, err := importspostgres.IDs(ctx, tx, everything)
		if err != nil {
			return err
		}

		out.ItemIDs, out.ImportIDs = owned.Items, uploaded.Items

		return nil
	})
	if err != nil {
		return nil, err
	}

	return &out, nil
}
