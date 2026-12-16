package telegram

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/config"
	"github.com/omkar273/snipple/server/internal/db"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	"github.com/omkar273/snipple/server/internal/repository/postgres/telegram/dbgen"
	"github.com/omkar273/snipple/server/internal/service"
)

const (
	codeAlphabet    = "ABCDEFGHIJKLMNOPQRSTUVWXYZ23456789"
	codeLength      = 8
	codeTTL         = 15 * time.Minute
	codeAttempts    = 3
	uniqueViolation = "23505"
)

func newCode() (string, error) {
	upper := big.NewInt(int64(len(codeAlphabet)))
	out := make([]byte, codeLength)

	for i := range out {
		n, err := rand.Int(rand.Reader, upper)
		if err != nil {
			return "", fmt.Errorf("draw link code: %w", err)
		}

		out[i] = codeAlphabet[n.Int64()]
	}

	return string(out), nil
}

type Linker struct {
	cfg    *config.Configuration
	pool   *pgxpool.Pool
	logger *zap.Logger
}

type LinkCode struct {
	Code      string
	DeepLink  string
	ExpiresAt time.Time
}

func NewLinker(p service.Params) *Linker {
	return &Linker{cfg: p.Config, pool: p.Pool, logger: p.Logger}
}

func (l *Linker) CreateLinkCode(ctx context.Context, userID uuid.UUID) (LinkCode, error) {
	if l.cfg.Telegram.BotUsername == "" {
		return LinkCode{}, ierr.New(ierr.CodeTelegramDisabled, "Telegram is not set up on this server")
	}

	var (
		code    string
		expires time.Time
		err     error
	)

	for range codeAttempts {
		code, expires, err = l.issue(ctx, userID)
		if !isUniqueViolation(err) {
			break
		}
	}

	if err != nil {
		return LinkCode{}, err
	}

	l.logger.Info("telegram_link_code_created", zap.String("user_id", userID.String()))

	return LinkCode{Code: code, DeepLink: "https://t.me/" + l.cfg.Telegram.BotUsername + "?start=" + code, ExpiresAt: expires}, nil
}

func (l *Linker) issue(ctx context.Context, userID uuid.UUID) (string, time.Time, error) {
	code, err := newCode()
	if err != nil {
		return "", time.Time{}, err
	}

	expires := time.Now().Add(codeTTL)

	err = db.WithUser(ctx, l.pool, userID, func(tx pgx.Tx) error {
		q := dbgen.New(tx)

		if err := q.DeleteMyLinkCodes(ctx, userID); err != nil {
			return fmt.Errorf("delete link codes: %w", err)
		}

		if err := q.InsertLinkCode(ctx, dbgen.InsertLinkCodeParams{
			Code: code, UserID: userID, ExpiresAt: pgtype.Timestamptz{Time: expires, Valid: true},
		}); err != nil {
			return fmt.Errorf("insert link code: %w", err)
		}

		return nil
	})

	return code, expires, err
}

func (l *Linker) Unlink(ctx context.Context, userID uuid.UUID) error {
	err := db.WithUser(ctx, l.pool, userID, func(tx pgx.Tx) error {
		return dbgen.New(tx).ClearChat(ctx, userID)
	})
	if err != nil {
		return fmt.Errorf("clear telegram chat: %w", err)
	}

	l.logger.Info("telegram_unlinked", zap.String("user_id", userID.String()))

	return nil
}

func isUniqueViolation(err error) bool {
	var pg *pgconn.PgError

	return errors.As(err, &pg) && pg.Code == uniqueViolation
}
