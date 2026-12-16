package account

import (
	"context"
	"errors"
	"time"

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

const monthLayout = "2006-01"

type Repository struct{ pool *pgxpool.Pool }

func New(pool *pgxpool.Pool) *Repository { return &Repository{pool: pool} }

func (r *Repository) Get(ctx context.Context, month time.Time) (*domain.Account, error) {
	var out *domain.Account

	err := db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		q := dbgen.New(tx)

		u, err := q.GetAccount(ctx, types.UserID(ctx))
		if err != nil {
			return err
		}

		out, err = withUsage(ctx, q, u, month)

		return err
	})
	if err != nil {
		return nil, err
	}

	return out, nil
}

func (r *Repository) Update(ctx context.Context, month time.Time, s domain.Settings) (*domain.Account, error) {
	var out *domain.Account

	err := db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		q := dbgen.New(tx)

		u, err := q.UpdateSettings(ctx, dbgen.UpdateSettingsParams{
			ID:             types.UserID(ctx),
			Timezone:       pgtype.Text{String: lo.FromPtr(s.Timezone), Valid: s.Timezone != nil},
			DigestEnabled:  pgtype.Bool{Bool: lo.FromPtr(s.DigestEnabled), Valid: s.DigestEnabled != nil},
			DigestDow:      pgtype.Int2{Int16: int16(lo.FromPtr(s.DigestDay)), Valid: s.DigestDay != nil},   //nolint:gosec // the contract limits the day to 0..6
			DigestHour:     pgtype.Int2{Int16: int16(lo.FromPtr(s.DigestHour)), Valid: s.DigestHour != nil}, //nolint:gosec // the contract limits the hour to 0..23
			ShareUsageData: pgtype.Bool{Bool: lo.FromPtr(s.ShareUsageData), Valid: s.ShareUsageData != nil},
			AutoFile:       pgtype.Bool{Bool: lo.FromPtr(s.AutoFile), Valid: s.AutoFile != nil},
		})
		if err != nil {
			return err
		}

		out, err = withUsage(ctx, q, dbgen.GetAccountRow(u), month)

		return err
	})
	if err != nil {
		return nil, err
	}

	return out, nil
}

func withUsage(ctx context.Context, q *dbgen.Queries, u dbgen.GetAccountRow, month time.Time) (*domain.Account, error) {
	usage, err := q.GetMonthUsage(ctx, dbgen.GetMonthUsageParams{UserID: u.ID, Month: pgtype.Date{Time: month, Valid: true}})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	return &domain.Account{
		ID: u.ID, Email: u.Email.String, Timezone: u.Timezone, DigestEnabled: u.DigestEnabled,
		DigestDay: int(u.DigestDow), DigestHour: int(u.DigestHour), Plan: u.Plan,
		TelegramLinked: u.TelegramLinked, ShareUsageData: u.ShareUsageData, AutoFile: u.AutoFile,
		Month: month.Format(monthLayout),
		Usage: domain.Usage{
			Saves: int(usage.Saves), AudioSeconds: int(usage.AudioSeconds), Asks: int(usage.Asks), AITokens: usage.AiTokens,
		},
	}, nil
}

func (r *Repository) MediaOwners(ctx context.Context) (*domain.MediaOwners, error) {
	var out domain.MediaOwners

	everything := types.BaseFilter{Limit: types.NoLimit, RecordStatuses: []types.RecordStatus{types.RecordActive, types.RecordArchived}}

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
