package account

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
	domain "github.com/omkar273/snipple/server/internal/domain/account"
	"github.com/omkar273/snipple/server/internal/repository/postgres/account/dbgen"
)

const monthLayout = "2006-01"

type Repository struct{ pool *pgxpool.Pool }

func New(pool *pgxpool.Pool) *Repository { return &Repository{pool: pool} }

func (r *Repository) Get(ctx context.Context, userID uuid.UUID, month time.Time) (domain.Account, error) {
	var out domain.Account

	err := db.WithUser(ctx, r.pool, userID, func(tx pgx.Tx) error {
		q := dbgen.New(tx)

		u, err := q.GetAccount(ctx, userID)
		if err != nil {
			return err //nolint:wrapcheck // an unclassified database error is a generic 500
		}

		usage, err := q.GetMonthUsage(ctx, dbgen.GetMonthUsageParams{
			UserID: userID, Month: pgtype.Date{Time: month, Valid: true},
		})
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err //nolint:wrapcheck // an unclassified database error is a generic 500
		}

		out = domain.Account{
			ID: u.ID, Email: u.Email.String, Timezone: u.Timezone, DigestEnabled: u.DigestEnabled,
			DigestDay: int(u.DigestDow), DigestHour: int(u.DigestHour), Plan: u.Plan,
			TelegramLinked: u.TelegramLinked, ShareUsageData: u.ShareUsageData, AutoFile: u.AutoFile,
			Month: month.Format(monthLayout),
			Usage: domain.Usage{
				Saves: int(usage.Saves), AudioSeconds: int(usage.AudioSeconds), Asks: int(usage.Asks), AITokens: usage.AiTokens,
			},
		}

		return nil
	})

	return out, err //nolint:wrapcheck // an unclassified database error is a generic 500
}

func (r *Repository) Update(ctx context.Context, userID uuid.UUID, s domain.Settings) error {
	return db.WithUser(ctx, r.pool, userID, func(tx pgx.Tx) error { //nolint:wrapcheck // an unclassified database error is a generic 500
		return dbgen.New(tx).UpdateSettings(ctx, dbgen.UpdateSettingsParams{
			ID:             userID,
			Timezone:       pgtype.Text{String: lo.FromPtr(s.Timezone), Valid: s.Timezone != nil},
			DigestEnabled:  pgtype.Bool{Bool: lo.FromPtr(s.DigestEnabled), Valid: s.DigestEnabled != nil},
			DigestDow:      pgtype.Int2{Int16: int16(lo.FromPtr(s.DigestDay)), Valid: s.DigestDay != nil},   //nolint:gosec // the contract limits the day to 0..6
			DigestHour:     pgtype.Int2{Int16: int16(lo.FromPtr(s.DigestHour)), Valid: s.DigestHour != nil}, //nolint:gosec // the contract limits the hour to 0..23
			ShareUsageData: pgtype.Bool{Bool: lo.FromPtr(s.ShareUsageData), Valid: s.ShareUsageData != nil},
			AutoFile:       pgtype.Bool{Bool: lo.FromPtr(s.AutoFile), Valid: s.AutoFile != nil},
		})
	})
}

func (r *Repository) MediaOwners(ctx context.Context, userID uuid.UUID) (domain.MediaOwners, error) {
	var out domain.MediaOwners

	err := db.WithUser(ctx, r.pool, userID, func(tx pgx.Tx) (err error) { //nolint:nonamedreturns // the closure assigns the outer result
		q := dbgen.New(tx)

		if out.ItemIDs, err = q.ListItemIDs(ctx); err != nil {
			return err //nolint:wrapcheck // an unclassified database error is a generic 500
		}

		out.ImportIDs, err = q.ListImportIDs(ctx)

		return err //nolint:wrapcheck // an unclassified database error is a generic 500
	})

	return out, err //nolint:wrapcheck // an unclassified database error is a generic 500
}
