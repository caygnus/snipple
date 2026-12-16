package telegram

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/omkar273/snipple/server/internal/db"
	domain "github.com/omkar273/snipple/server/internal/domain/telegram"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	"github.com/omkar273/snipple/server/internal/repository/postgres/telegram/dbgen"
)

const uniqueViolation = "23505"

type Repository struct{ pool *pgxpool.Pool }

func New(pool *pgxpool.Pool) *Repository { return &Repository{pool: pool} }

func notFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ierr.New(ierr.CodeNotFound, "item not found")
	}

	return err
}

func (r *Repository) UserForChat(ctx context.Context, chatID int64) (uuid.UUID, error) {
	return db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (uuid.UUID, error) { return dbgen.New(tx).UserForChat(ctx, chatID) })
}

func (r *Repository) RedeemLinkCode(ctx context.Context, code string, chatID int64) (uuid.UUID, error) {
	return db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (uuid.UUID, error) {
		return dbgen.New(tx).RedeemLinkCode(ctx, dbgen.RedeemLinkCodeParams{Code: code, ChatID: chatID})
	})
}

func (r *Repository) ReplaceLinkCode(ctx context.Context, code string, expiresAt time.Time) error {
	err := db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		q := dbgen.New(tx)

		if err := q.DeleteMyLinkCodes(ctx); err != nil {
			return err
		}

		return q.InsertLinkCode(ctx, dbgen.InsertLinkCodeParams{Code: code, ExpiresAt: pgtype.Timestamptz{Time: expiresAt, Valid: true}})
	})
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == uniqueViolation {
		return domain.ErrCodeTaken
	}

	return err
}

func (r *Repository) Chat(ctx context.Context) (chatID int64, linked bool, err error) {
	chat, err := db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (pgtype.Int8, error) { return dbgen.New(tx).ChatForUser(ctx) })

	return chat.Int64, chat.Valid, err
}

func (r *Repository) ClearChat(ctx context.Context) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error { return dbgen.New(tx).ClearChat(ctx) })
}

func (r *Repository) Timezone(ctx context.Context) (string, error) {
	return db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (string, error) { return dbgen.New(tx).UserTimezone(ctx) })
}

func (r *Repository) LastItem(ctx context.Context) (*domain.LastItem, error) {
	row, err := db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (dbgen.LastItemRow, error) { return dbgen.New(tx).LastItem(ctx) })
	if err != nil {
		return nil, notFound(err)
	}

	return &domain.LastItem{ID: row.ID, Title: row.Title}, nil
}

func (r *Repository) AppendNote(ctx context.Context, itemID, note string) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		return dbgen.New(tx).AppendNote(ctx, dbgen.AppendNoteParams{Note: note, ID: itemID})
	})
}

func (r *Repository) ItemForReply(ctx context.Context, itemID string) (*domain.ReplyItem, error) {
	row, err := db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (dbgen.ItemForReplyRow, error) {
		return dbgen.New(tx).ItemForReply(ctx, itemID)
	})
	if err != nil {
		return nil, notFound(err)
	}

	return &domain.ReplyItem{
		ID: row.ID, URL: row.Url, Title: row.Title, Summary: row.Summary, Tags: row.Tags, Status: row.Status, Error: row.Error, Processed: row.Processed,
	}, nil
}
