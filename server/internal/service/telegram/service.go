package telegram

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/go-telegram/bot/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/samber/lo"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/config"
	"github.com/omkar273/snipple/server/internal/db"
	"github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/domain/jobs"
	"github.com/omkar273/snipple/server/internal/domain/ports"
	"github.com/omkar273/snipple/server/internal/domain/resurface"
	domain "github.com/omkar273/snipple/server/internal/domain/telegram"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	"github.com/omkar273/snipple/server/internal/service"
	"github.com/omkar273/snipple/server/internal/types"
	tgnotify "github.com/omkar273/snipple/server/pkg/notifications/telegram"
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
	Track(ctx context.Context, event string, props map[string]any)
	CaptureError(ctx context.Context, err error, tags map[string]string)
}

type TelegramService interface {
	ports.TelegramService
	CreateLinkCode(ctx context.Context) (*LinkCode, error)
	Unlink(ctx context.Context) error
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
}

type telegramService struct {
	cfg         *config.Configuration
	pool        *pgxpool.Pool
	registry    *sources.Registry
	itemService ports.ItemService
	search      ports.SearchService
	repo        domain.Repository
	items       items.Repository
	reminders   resurface.ReminderRepository
	queue       ports.JobQueue
	notifier    notifier
	tracker     tracker
	logger      *zap.Logger
	now         func() time.Time
	poll        poll
}

func NewTelegramService(
	p service.Params, repo domain.Repository, itemRepository items.Repository, reminders resurface.ReminderRepository, queue ports.JobQueue,
	registry *sources.Registry, itemService ports.ItemService, search ports.SearchService, client *tgnotify.Sender,
) TelegramService {
	return &telegramService{
		cfg: p.Config, pool: p.Pool, registry: registry, itemService: itemService, search: search,
		repo: repo, items: itemRepository, reminders: reminders, queue: queue, notifier: client,
		tracker: p.Analytics, logger: p.Logger, now: time.Now, poll: poll{client: newConflictClient()},
	}
}

func (s *telegramService) linkText() string {
	return "This chat isn't linked to a Snipple account yet.\nIn Snipple, tap Link Telegram (You → Connect → Telegram on Android, Settings → Telegram on the web), then tap the link or send me the code.\n" + s.cfg.WebAppURL()
}

func (s *telegramService) handle(ctx context.Context, in Incoming, progress func()) string {
	started := s.now()
	reply, kind, uid := s.route(ctx, in, progress)

	fields := []zap.Field{
		zap.String("kind", kind),
		zap.Int("links", len(extractURLs(in.Text))),
		zap.Int64("duration_ms", s.now().Sub(started).Milliseconds()),
	}
	if uid != uuid.Nil {
		fields = append(fields, zap.String("user_id", uid.String()))
	}

	s.logger.Info("telegram_update", fields...)

	return reply
}

func (s *telegramService) route(ctx context.Context, in Incoming, progress func()) (reply, kind string, uid uuid.UUID) {
	if !in.Private {
		return "", kindIgnored, uuid.Nil
	}

	cmd, arg, isCmd := parseCommand(in.Text)
	if isCmd && cmd == "/start" && arg != "" {
		reply, uid = s.redeem(ctx, in.ChatID, arg)

		return reply, kindStart, uid
	}

	uid, err := s.userForChat(ctx, in.ChatID)
	if err != nil {
		s.tracker.CaptureError(ctx, err, map[string]string{tagStep: "user_for_chat"})
		s.logger.Warn("telegram_lookup_failed", zap.Error(err))

		return failedText, kindUnlinked, uuid.Nil
	}

	if uid == uuid.Nil {
		return s.linkText(), kindUnlinked, uuid.Nil
	}

	reply, kind = s.routeLinked(types.WithUserID(ctx, uid), in, progress)

	return reply, kind, uid
}

func (s *telegramService) routeLinked(ctx context.Context, in Incoming, progress func()) (reply, kind string) {
	uid := types.UserID(ctx)

	defer func() {
		if p := recover(); p != nil {
			s.logger.Error("telegram_update_failed", zap.String("user_id", uid.String()), zap.Any("panic", p))
			s.tracker.CaptureError(ctx, errHandlerPanic, map[string]string{"component": "telegram_handler"})

			reply, kind = panicText, kindPanic
		}
	}()

	cmd, arg, isCmd := parseCommand(in.Text)
	text := strings.TrimSpace(in.Text)

	switch {
	case isCmd && cmd == "/find":
		return s.find(ctx, arg), kindFind
	case isCmd && cmd == "/remind":
		return s.remind(ctx, arg), kindRemind
	case isCmd || text == "":
		return helpText, kindHelp
	}

	if urls := extractURLs(text); len(urls) > 0 {
		progress()

		return s.saveLinks(ctx, urls), kindSave
	}

	return s.addNote(ctx, text), kindNote
}

func (s *telegramService) saveLinks(ctx context.Context, urls []string) string {
	uid := types.UserID(ctx)

	return strings.Join(lo.Map(urls, func(u string, _ int) string {
		if _, err := s.registry.Parse(u); err != nil {
			return "Can't save that link: " + u
		}

		res, err := s.itemService.SaveURL(ctx, u, sourceTG)
		if err != nil {
			s.logger.Warn("telegram_save_failed", zap.String("user_id", uid.String()), zap.Error(err))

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

func (s *telegramService) lastItem(ctx context.Context) (*items.Card, error) {
	page, err := s.items.List(ctx, items.ListFilter{Limit: 1})
	if err != nil {
		return nil, fmt.Errorf("last item: %w", err)
	}

	if len(page.Items) == 0 {
		return nil, nil //nolint:nilnil // no saves yet is not an error
	}

	return &page.Items[0], nil
}

func (s *telegramService) addNote(ctx context.Context, note string) string {
	uid := types.UserID(ctx)

	reply := noSavesText

	err := db.WithGroupTx(ctx, s.pool, func(ctx context.Context) error {
		last, err := s.lastItem(ctx)
		if err != nil || last == nil {
			return err
		}

		if err := s.repo.AppendNote(ctx, last.ID, note); err != nil {
			return fmt.Errorf("append note: %w", err)
		}

		if err := s.queue.Insert(ctx, jobs.Reembed{UserID: uid, ItemIDs: []string{last.ID}}, nil); err != nil {
			return fmt.Errorf("insert reembed: %w", err)
		}

		reply = "Note added to: " + lo.CoalesceOrEmpty(last.Title, last.URL)

		return nil
	})
	if err != nil {
		s.tracker.CaptureError(ctx, err, map[string]string{tagStep: "add_note"})
		s.logger.Warn("telegram_note_failed", zap.String("user_id", uid.String()), zap.Error(err))

		return failedText
	}

	return reply
}

func (s *telegramService) redeem(ctx context.Context, chatID int64, code string) (string, uuid.UUID) {
	//lint:all-users the one-time code decides whose account the chat joins
	uid, err := s.repo.RedeemLinkCodeAllUsers(ctx, code, chatID)
	if err != nil {
		s.tracker.CaptureError(ctx, err, map[string]string{tagStep: "redeem_link_code"})
		s.logger.Warn("telegram_redeem_failed", zap.Error(err))

		return failedText, uuid.Nil
	}

	if uid == uuid.Nil {
		return badCodeText, uuid.Nil
	}

	s.logger.Info("telegram_linked", zap.String("user_id", uid.String()))

	return "Linked to your Snipple account.\n\n" + helpText, uid
}

func (s *telegramService) userForChat(ctx context.Context, chatID int64) (uuid.UUID, error) {
	//lint:all-users an incoming message names only its chat, so its user is looked up
	uid, err := s.repo.UserForChatAllUsers(ctx, chatID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("telegram: user for chat: %w", err)
	}

	return uid, nil
}

func (s *telegramService) find(ctx context.Context, query string) string {
	uid := types.UserID(ctx)

	if query == "" {
		return findUsageText
	}

	res, err := s.search.Search(ctx, ports.SearchParams{Query: query, Mode: s.cfg.Search.DefaultMode, Limit: findLimit})
	if err != nil {
		s.logger.Warn("telegram_find_failed", zap.String("user_id", uid.String()), zap.Error(err))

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

func (s *telegramService) remind(ctx context.Context, arg string) string {
	uid := types.UserID(ctx)

	days, err := strconv.Atoi(arg)
	if err != nil || days < 1 || days > maxRemindDays {
		return remindUsageText
	}

	dueAt := s.now().Add(time.Duration(days) * 24 * time.Hour)
	reply, set := noSavesText, false

	err = db.WithGroupTx(ctx, s.pool, func(ctx context.Context) error {
		last, err := s.lastItem(ctx)
		if err != nil || last == nil {
			return err
		}

		if err := s.scheduleReminder(ctx, last.ID, dueAt); err != nil {
			return err
		}

		set = true
		reply = fmt.Sprintf("I'll remind you about %s on %s.", lo.CoalesceOrEmpty(last.Title, last.URL), dueAt.In(s.userLocation(ctx)).Format(remindDateFmt))

		return nil
	})
	if err != nil {
		s.tracker.CaptureError(ctx, err, map[string]string{tagStep: "remind"})
		s.logger.Warn("telegram_remind_failed", zap.String("user_id", uid.String()), zap.Error(err))

		return failedText
	}

	if set {
		s.tracker.Track(ctx, "reminder_set", map[string]any{"source": sourceTG})
	}

	return reply
}

func (s *telegramService) scheduleReminder(ctx context.Context, itemID string, dueAt time.Time) error {
	uid := types.UserID(ctx)

	id := types.GenerateUIDWithPrefix(types.PrefixReminder)
	if _, err := s.reminders.Create(ctx, resurface.Reminder{ID: id, ItemID: itemID, DueAt: dueAt}); err != nil {
		return fmt.Errorf("insert reminder: %w", err)
	}

	if err := s.queue.Insert(ctx, jobs.SendReminder{UserID: uid, ReminderID: id}, &river.InsertOpts{ScheduledAt: dueAt}); err != nil {
		return fmt.Errorf("insert send reminder: %w", err)
	}

	return nil
}

func (s *telegramService) userLocation(ctx context.Context) *time.Location {
	tz, err := s.repo.Timezone(ctx)
	if err != nil {
		return time.UTC
	}

	loc, err := time.LoadLocation(tz)
	if err != nil {
		return time.UTC
	}

	return loc
}

const (
	codeAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ23456789"
	codeLength   = 8
	codeTTL      = 15 * time.Minute
	codeAttempts = 3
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

type LinkCode struct {
	Code      string
	DeepLink  string
	ExpiresAt time.Time
}

func (s *telegramService) CreateLinkCode(ctx context.Context) (*LinkCode, error) {
	userID := types.UserID(ctx)

	if s.cfg.Telegram.BotUsername == "" {
		return nil, ierr.New(ierr.CodeTelegramDisabled, "Telegram is not set up on this server")
	}

	var (
		code    string
		expires time.Time
		err     error
	)

	for range codeAttempts {
		code, expires, err = s.issue(ctx)
		if !errors.Is(err, domain.ErrCodeTaken) {
			break
		}
	}

	if err != nil {
		return nil, err
	}

	s.logger.Info("telegram_link_code_created", zap.String("user_id", userID.String()))

	return &LinkCode{Code: code, DeepLink: "https://t.me/" + s.cfg.Telegram.BotUsername + "?start=" + code, ExpiresAt: expires}, nil
}

func (s *telegramService) issue(ctx context.Context) (string, time.Time, error) {
	code, err := newCode()
	if err != nil {
		return "", time.Time{}, err
	}

	expires := time.Now().Add(codeTTL)

	if err := s.repo.ReplaceLinkCode(ctx, code, expires); err != nil {
		return "", time.Time{}, fmt.Errorf("replace link code: %w", err)
	}

	return code, expires, nil
}

func (s *telegramService) Unlink(ctx context.Context) error {
	userID := types.UserID(ctx)

	if err := s.repo.ClearChat(ctx); err != nil {
		return fmt.Errorf("clear telegram chat: %w", err)
	}

	s.logger.Info("telegram_unlinked", zap.String("user_id", userID.String()))

	return nil
}
