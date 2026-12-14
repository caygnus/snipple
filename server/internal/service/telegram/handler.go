package telegram

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/samber/lo"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/analytics"
	"github.com/omkar273/snipple/server/internal/config"
	"github.com/omkar273/snipple/server/internal/db"
	"github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/domain/ports"
	"github.com/omkar273/snipple/server/internal/repository/postgres/telegram/dbgen"
	"github.com/omkar273/snipple/server/pkg/sources"
)

const (
	findLimit     = 3
	badCodeText   = "That code is wrong or expired. Get a new one in Snipple: You → Connect → Telegram on Android, Settings → Telegram on the web."
	findUsageText = "Usage: /find <what you remember>"
	findNoneText  = "Nothing found"
	findFailText  = "Search isn't working right now, try again"
	failedText    = "Something went wrong, try again"
)

const (
	kindStart    = "start"
	kindFind     = "find"
	kindRemind   = "remind"
	kindHelp     = "help"
	kindUnlinked = "unlinked"
	kindIgnored  = "ignored"
)

type Incoming struct {
	ChatID, FromID int64
	Private        bool
	Text           string
}

type tracker interface {
	Track(ctx context.Context, userID uuid.UUID, event string, props map[string]any)
	CaptureError(ctx context.Context, err error, tags map[string]string)
}

type Handler struct {
	cfg      *config.Configuration
	pool     *pgxpool.Pool
	reg      *sources.Registry
	saver    ports.ItemSaver
	searcher ports.Searcher
	rc       *river.Client[pgx.Tx]
	tr       tracker
	logger   *zap.Logger
	now      func() time.Time
}

func NewHandler(
	cfg *config.Configuration, pool *pgxpool.Pool, reg *sources.Registry, saver ports.ItemSaver, searcher ports.Searcher,
	rc *river.Client[pgx.Tx], an *analytics.Client, logger *zap.Logger,
) *Handler {
	return &Handler{cfg: cfg, pool: pool, reg: reg, saver: saver, searcher: searcher, rc: rc, tr: an, logger: logger, now: time.Now}
}

func (h *Handler) linkText() string {
	return "This chat isn't linked to a Snipple account yet.\nIn Snipple, tap Link Telegram (You → Connect → Telegram on Android, Settings → Telegram on the web), then tap the link or send me the code.\n" + h.cfg.WebAppURL()
}

func (h *Handler) Handle(ctx context.Context, in Incoming, progress func()) string {
	started := h.now()
	reply, kind, uid := h.route(ctx, in, progress)

	fields := []zap.Field{
		zap.String("kind", kind),
		zap.Int("links", len(extractURLs(in.Text))),
		zap.Int64("duration_ms", h.now().Sub(started).Milliseconds()),
	}
	if uid != uuid.Nil {
		fields = append(fields, zap.String("user_id", uid.String()))
	}

	h.logger.Info("telegram_update", fields...)

	return reply
}

func (h *Handler) route(ctx context.Context, in Incoming, _ func()) (reply, kind string, uid uuid.UUID) { //nolint:nonamedreturns // named results tell reply, kind and user apart
	if !in.Private {
		return "", kindIgnored, uuid.Nil
	}

	cmd, arg, isCmd := parseCommand(in.Text)
	if isCmd && cmd == "/start" && arg != "" {
		reply, uid = h.redeem(ctx, in.ChatID, arg)

		return reply, kindStart, uid
	}

	uid, err := h.userForChat(ctx, in.ChatID)
	if err != nil {
		h.tr.CaptureError(ctx, err, map[string]string{"step": "user_for_chat"})
		h.logger.Warn("telegram_lookup_failed", zap.Error(err))

		return failedText, kindUnlinked, uuid.Nil
	}

	if uid == uuid.Nil {
		return h.linkText(), kindUnlinked, uuid.Nil
	}

	if !isCmd {
		return helpText, kindHelp, uid
	}

	switch cmd {
	case "/find":
		return h.find(ctx, uid, arg), kindFind, uid
	case "/remind":
		return h.remind(ctx, uid, arg), kindRemind, uid
	}

	return helpText, kindHelp, uid
}

func (h *Handler) redeem(ctx context.Context, chatID int64, code string) (string, uuid.UUID) {
	var uid uuid.UUID

	err := db.WithSystem(ctx, h.pool, func(tx pgx.Tx) (err error) { //nolint:nonamedreturns // the closure assigns the outer result
		uid, err = dbgen.New(tx).RedeemLinkCode(ctx, dbgen.RedeemLinkCodeParams{Code: code, ChatID: chatID})

		return err
	})
	if err != nil {
		h.tr.CaptureError(ctx, err, map[string]string{"step": "redeem_link_code"})
		h.logger.Warn("telegram_redeem_failed", zap.Error(err))

		return failedText, uuid.Nil
	}

	if uid == uuid.Nil {
		return badCodeText, uuid.Nil
	}

	h.logger.Info("telegram_linked", zap.String("user_id", uid.String()))

	return "Linked to your Snipple account.\n\n" + helpText, uid
}

func (h *Handler) userForChat(ctx context.Context, chatID int64) (uuid.UUID, error) {
	var uid uuid.UUID

	err := db.WithSystem(ctx, h.pool, func(tx pgx.Tx) (err error) { //nolint:nonamedreturns // the closure assigns the outer result
		uid, err = dbgen.New(tx).UserForChat(ctx, chatID)

		return err
	})
	if err != nil {
		return uuid.Nil, fmt.Errorf("telegram: user for chat: %w", err)
	}

	return uid, nil
}

func (h *Handler) find(ctx context.Context, uid uuid.UUID, query string) string {
	if query == "" {
		return findUsageText
	}

	res, err := h.searcher.Search(ctx, uid, ports.SearchParams{Query: query, Mode: h.cfg.Search.DefaultMode, Limit: findLimit})
	if err != nil {
		h.logger.Warn("telegram_find_failed", zap.String("user_id", uid.String()), zap.Error(err))

		return findFailText
	}

	if len(res.Items) == 0 {
		return findNoneText
	}

	cards := res.Items[:min(findLimit, len(res.Items))]

	return strings.Join(lo.Map(cards, func(c items.Card, i int) string {
		return fmt.Sprintf("%d. %s\n%s", i+1, lo.CoalesceOrEmpty(c.Title, c.URL), c.URL)
	}), "\n")
}

func (*Handler) remind(_ context.Context, _ uuid.UUID, _ string) string {
	return helpText
}
