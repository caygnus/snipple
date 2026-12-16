package telegram

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/go-telegram/bot/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/samber/lo"
	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/config"
	"github.com/omkar273/snipple/server/internal/db"
	"github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/domain/jobs"
	"github.com/omkar273/snipple/server/internal/domain/ports"
	repo "github.com/omkar273/snipple/server/internal/repository/postgres/resurface"
	"github.com/omkar273/snipple/server/internal/repository/postgres/telegram/dbgen"
	"github.com/omkar273/snipple/server/internal/service"
	"github.com/omkar273/snipple/server/internal/types"
	"github.com/omkar273/snipple/server/pkg/sources"
)

var errHandlerPanic = errors.New("telegram: handler panic")

const tagStep = "step"

const (
	findLimit     = 3
	badCodeText   = "That code is wrong or expired. Get a new one in Snipple: You → Connect → Telegram on Android, Settings → Telegram on the web."
	findUsageText = "Usage: /find <what you remember>"
	findNoneText  = "Nothing found"
	findFailText  = "Search isn't working right now, try again"
	failedText    = "Something went wrong, try again"

	panicText   = "Something went wrong saving that, try again"
	noSavesText = "No saves yet. Send me a link first."
	sourceTG    = "telegram"
)

const (
	kindStart    = "start"
	kindFind     = "find"
	kindRemind   = "remind"
	kindHelp     = "help"
	kindSave     = "save"
	kindNote     = "note"
	kindPanic    = "panic"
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
	cfg         *config.Configuration
	pool        *pgxpool.Pool
	registry    *sources.Registry
	saver       ports.ItemSaver
	searcher    ports.Searcher
	riverClient *river.Client[pgx.Tx]
	tracker     tracker
	logger      *zap.Logger
	now         func() time.Time
}

type HandlerParams struct {
	fx.In
	service.Params

	SourceRegistry *sources.Registry
	Saver          ports.ItemSaver
	Searcher       ports.Searcher
	RiverClient    *river.Client[pgx.Tx]
}

func NewHandler(p HandlerParams) *Handler {
	return &Handler{
		cfg: p.Config, pool: p.Pool, registry: p.SourceRegistry, saver: p.Saver, searcher: p.Searcher, riverClient: p.RiverClient,
		tracker: p.Analytics, logger: p.Logger, now: time.Now,
	}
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

func (h *Handler) route(ctx context.Context, in Incoming, progress func()) (reply, kind string, uid uuid.UUID) { //nolint:nonamedreturns // named results tell reply, kind and user apart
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
		h.tracker.CaptureError(ctx, err, map[string]string{tagStep: "user_for_chat"})
		h.logger.Warn("telegram_lookup_failed", zap.Error(err))

		return failedText, kindUnlinked, uuid.Nil
	}

	if uid == uuid.Nil {
		return h.linkText(), kindUnlinked, uuid.Nil
	}

	reply, kind = h.routeLinked(ctx, uid, in, progress)

	return reply, kind, uid
}

func (h *Handler) routeLinked(ctx context.Context, uid uuid.UUID, in Incoming, progress func()) (reply, kind string) { //nolint:nonamedreturns // the recover sets both results
	defer func() {
		if p := recover(); p != nil {
			h.logger.Error("telegram_update_failed", zap.String("user_id", uid.String()), zap.Any("panic", p))
			h.tracker.CaptureError(ctx, errHandlerPanic, map[string]string{"component": "telegram_handler"})

			reply, kind = panicText, kindPanic
		}
	}()

	cmd, arg, isCmd := parseCommand(in.Text)
	text := strings.TrimSpace(in.Text)

	switch {
	case isCmd && cmd == "/find":
		return h.find(ctx, uid, arg), kindFind
	case isCmd && cmd == "/remind":
		return h.remind(ctx, uid, arg), kindRemind
	case isCmd || text == "":
		return helpText, kindHelp
	}

	if urls := extractURLs(text); len(urls) > 0 {
		progress()

		return h.saveLinks(ctx, uid, urls), kindSave
	}

	return h.addNote(ctx, uid, text), kindNote
}

func (h *Handler) saveLinks(ctx context.Context, uid uuid.UUID, urls []string) string {
	return strings.Join(lo.Map(urls, func(u string, _ int) string {
		if _, err := h.registry.Parse(u); err != nil {
			return "Can't save that link: " + u
		}

		res, err := h.saver.SaveURL(ctx, uid, ports.SaveRequest{Post: sources.SavedPost{URL: u}, Source: sourceTG})
		if err != nil {
			h.logger.Warn("telegram_save_failed", zap.String("user_id", uid.String()), zap.Error(err))

			return "Something went wrong saving " + u + ", try again"
		}

		switch {
		case res.Requeued:
			return "Trying again: " + u
		case res.Duplicate:
			return "Already saved: " + lo.CoalesceOrEmpty(res.Title, u)
		}

		return "Saved: " + u
	}), "\n\n")
}

func (h *Handler) addNote(ctx context.Context, uid uuid.UUID, note string) string {
	reply := noSavesText

	err := db.WithUser(ctx, h.pool, uid, func(tx pgx.Tx) error {
		q := dbgen.New(tx)

		last, err := q.LastItem(ctx)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}

		if err != nil {
			return fmt.Errorf("last item: %w", err)
		}

		if err := q.AppendNote(ctx, dbgen.AppendNoteParams{Note: note, ID: last.ID}); err != nil {
			return fmt.Errorf("append note: %w", err)
		}

		if _, err := h.riverClient.InsertTx(ctx, tx, jobs.Reembed{UserID: uid, ItemIDs: []string{last.ID}}, nil); err != nil {
			return fmt.Errorf("insert reembed: %w", err)
		}

		reply = "Note added to: " + last.Title

		return nil
	})
	if err != nil {
		h.tracker.CaptureError(ctx, err, map[string]string{tagStep: "add_note"})
		h.logger.Warn("telegram_note_failed", zap.String("user_id", uid.String()), zap.Error(err))

		return failedText
	}

	return reply
}

func (h *Handler) redeem(ctx context.Context, chatID int64, code string) (string, uuid.UUID) {
	var uid uuid.UUID

	err := db.WithSystem(ctx, h.pool, func(tx pgx.Tx) (err error) { //nolint:nonamedreturns // the closure assigns the outer result
		uid, err = dbgen.New(tx).RedeemLinkCode(ctx, dbgen.RedeemLinkCodeParams{Code: code, ChatID: chatID})

		return err
	})
	if err != nil {
		h.tracker.CaptureError(ctx, err, map[string]string{tagStep: "redeem_link_code"})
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

const helpText = "Forward me a post or send a link and I will save it.\nPlain text adds a note to the last save.\n/find <query> searches your saves.\n/remind <days> reminds you about the last save."

var urlRE = regexp.MustCompile(`https?://\S+`)

func messageText(m *models.Message) string {
	text, entities := m.Text, m.Entities
	if text == "" {
		text = m.Caption
	}
	if len(entities) == 0 {
		entities = m.CaptionEntities
	}
	parts := []string{text}
	for _, e := range entities {
		if e.Type == models.MessageEntityTypeTextLink && e.URL != "" {
			parts = append(parts, e.URL)
		}
	}

	return strings.TrimSpace(strings.Join(parts, " "))
}

func extractURLs(text string) []string {
	return lo.Uniq(lo.Map(urlRE.FindAllString(text, -1), func(u string, _ int) string {
		return strings.TrimRight(u, ".,);]>'\"")
	}))
}

//nolint:nonamedreturns // named results tell cmd from arg
func parseCommand(text string) (cmd, arg string, ok bool) {
	if !strings.HasPrefix(text, "/") {
		return "", "", false
	}

	head := strings.Fields(text)[0]
	cmd, _, _ = strings.Cut(strings.ToLower(head), "@")

	return cmd, strings.TrimSpace(strings.TrimPrefix(text, head)), true
}

const (
	remindUsageText = "Usage: /remind <days> (1-365)"
	maxRemindDays   = 365
	remindDateFmt   = "Mon 2 Jan"
)

func (h *Handler) remind(ctx context.Context, uid uuid.UUID, arg string) string {
	days, err := strconv.Atoi(arg)
	if err != nil || days < 1 || days > maxRemindDays {
		return remindUsageText
	}

	dueAt := h.now().Add(time.Duration(days) * 24 * time.Hour)
	reply, set := noSavesText, false

	err = db.WithUser(ctx, h.pool, uid, func(tx pgx.Tx) error {
		q := dbgen.New(tx)

		last, err := q.LastItem(ctx)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}

		if err != nil {
			return fmt.Errorf("last item: %w", err)
		}

		if err := h.scheduleReminder(ctx, tx, uid, last.ID, dueAt); err != nil {
			return err
		}

		set = true
		reply = fmt.Sprintf("I'll remind you about %s on %s.", last.Title, dueAt.In(userLocation(ctx, q)).Format(remindDateFmt))

		return nil
	})
	if err != nil {
		h.tracker.CaptureError(ctx, err, map[string]string{tagStep: "remind"})
		h.logger.Warn("telegram_remind_failed", zap.String("user_id", uid.String()), zap.Error(err))

		return failedText
	}

	if set {
		h.tracker.Track(ctx, uid, "reminder_set", map[string]any{"source": sourceTG})
	}

	return reply
}

func (h *Handler) scheduleReminder(ctx context.Context, tx pgx.Tx, uid uuid.UUID, itemID string, dueAt time.Time) error {
	id := types.GenerateUIDWithPrefix(types.PrefixReminder)
	if err := repo.InsertReminder(ctx, tx, id, itemID, dueAt); err != nil {
		return fmt.Errorf("insert reminder: %w", err)
	}

	if _, err := h.riverClient.InsertTx(ctx, tx, jobs.SendReminder{UserID: uid, ReminderID: id}, &river.InsertOpts{ScheduledAt: dueAt}); err != nil {
		return fmt.Errorf("insert send reminder: %w", err)
	}

	return nil
}

func userLocation(ctx context.Context, q *dbgen.Queries) *time.Location {
	tz, err := q.UserTimezone(ctx)
	if err != nil {
		return time.UTC
	}

	loc, err := time.LoadLocation(tz)
	if err != nil {
		return time.UTC
	}

	return loc
}
