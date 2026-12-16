package telegram

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/samber/lo"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/db"
	"github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/domain/jobs"
	"github.com/omkar273/snipple/server/internal/domain/ports"
	"github.com/omkar273/snipple/server/internal/repository/postgres/telegram/dbgen"
	"github.com/omkar273/snipple/server/internal/service"
	"github.com/omkar273/snipple/server/pkg/notifications"
)

const (
	progressText    = "Saving..."
	captureEvery    = time.Minute
	componentPoll   = "telegram_poller"
	tagComponent    = "component"
	logSendFailed   = "telegram_send_failed"
	logPollFailed   = "telegram_poll_failed"
	logPollConflict = "telegram_poll_conflict"
	tokenRedaction  = "<token>"
)

type poll struct {
	client    *conflictClient
	serverURL string

	mu          sync.Mutex
	lastCapture time.Time
	cancel      context.CancelFunc
	done        chan struct{}
}

func (s *telegramService) Start(ctx context.Context) error {
	token := s.cfg.Telegram.BotToken
	if token == "" {
		s.logger.Info("telegram_bot_off")

		return nil
	}

	opts := []bot.Option{
		bot.WithSkipGetMe(),
		bot.WithDefaultHandler(s.onUpdate),
		bot.WithErrorsHandler(s.onError),
		bot.WithAllowedUpdates(bot.AllowedUpdates{"message"}),
		bot.WithNotAsyncHandlers(),
		bot.WithHTTPClient(pollTimeout, s.poll.client),
	}
	if s.poll.serverURL != "" {
		opts = append(opts, bot.WithServerURL(s.poll.serverURL))
	}

	b, err := bot.New(token, opts...)
	if err != nil {
		return fmt.Errorf("telegram: new poller: %w", errors.New(s.redact(err))) //nolint:err113 // the library error can carry the token
	}

	pollCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	done := make(chan struct{})

	s.poll.mu.Lock()
	s.poll.cancel, s.poll.done = cancel, done
	s.poll.mu.Unlock()

	go func() {
		defer close(done)

		b.Start(pollCtx)
	}()

	s.logger.Info("telegram_poller_started")

	return nil
}

func (s *telegramService) Stop(ctx context.Context) error {
	s.poll.mu.Lock()
	cancel, done := s.poll.cancel, s.poll.done
	s.poll.mu.Unlock()

	if cancel == nil {
		return nil
	}

	cancel()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("telegram: stop poller: %w", ctx.Err())
	}
}

func (s *telegramService) onUpdate(ctx context.Context, _ *bot.Bot, u *models.Update) {
	m := u.Message
	if m == nil || m.From == nil {
		return
	}

	text := messageText(m)
	if text == "" {
		return
	}

	chat := m.Chat.ID
	in := Incoming{ChatID: chat, FromID: m.From.ID, Private: m.Chat.Type == models.ChatTypePrivate, Text: text}

	reply := s.handle(ctx, in, func() { s.send(ctx, chat, progressText) })
	if reply != "" {
		s.send(ctx, chat, reply)
	}
}

func (s *telegramService) send(ctx context.Context, chat int64, text string) {
	if err := s.sendToChat(ctx, chat, text); err != nil {
		s.logger.Warn(logSendFailed, zap.String("error", s.redact(err)))
	}
}

func (s *telegramService) onError(err error) {
	if s.poll.client.conflict.Load() {
		s.logger.Warn(logPollConflict, zap.Int64("wait_ms", s.poll.client.pendingWait().Milliseconds()))

		return
	}

	redacted := s.redact(err)
	s.logger.Error(logPollFailed, zap.String("error", redacted))

	s.poll.mu.Lock()
	now := s.now()
	due := now.Sub(s.poll.lastCapture) >= captureEvery
	if due {
		s.poll.lastCapture = now
	}
	s.poll.mu.Unlock()

	if due {
		s.tracker.CaptureError(context.Background(), errors.New(redacted), map[string]string{tagComponent: componentPoll}) //nolint:err113,forbidigo // the message is the redacted library error; the callback has no context
	}
}

func (s *telegramService) redact(err error) string {
	token := s.cfg.Telegram.BotToken
	if token == "" {
		return err.Error()
	}

	return strings.ReplaceAll(err.Error(), token, tokenRedaction)
}

const (
	pollTimeout      = time.Minute
	pollClientMargin = 5 * time.Second
	conflictBase     = 5 * time.Second
	conflictCap      = time.Minute
	getUpdatesSuffix = "/getUpdates"
	jitterFloorPct   = 80
	jitterSpanPct    = 41
)

type conflictClient struct {
	inner *http.Client
	base  time.Duration
	cap   time.Duration

	mu      sync.Mutex
	delay   time.Duration
	pending time.Duration
	waits   []time.Duration

	conflict atomic.Bool
}

func newConflictClient() *conflictClient {
	return &conflictClient{
		inner: &http.Client{Timeout: pollTimeout + pollClientMargin},
		base:  conflictBase,
		cap:   conflictCap,
	}
}

func (c *conflictClient) Do(req *http.Request) (*http.Response, error) {
	if !strings.HasSuffix(req.URL.Path, getUpdatesSuffix) {
		return c.inner.Do(req) //nolint:gosec // the library builds the request to the configured Telegram URL
	}

	if err := c.wait(req); err != nil {
		return nil, err
	}

	resp, err := c.inner.Do(req) //nolint:gosec // the library builds the request to the configured Telegram URL
	if err != nil {
		c.conflict.Store(false)

		return nil, err
	}

	c.record(resp.StatusCode == http.StatusConflict)

	return resp, nil
}

func (c *conflictClient) wait(req *http.Request) error {
	c.mu.Lock()
	d := c.pending
	c.mu.Unlock()

	if d <= 0 {
		return nil
	}

	t := time.NewTimer(d)
	defer t.Stop()

	select {
	case <-t.C:
		return nil
	case <-req.Context().Done():
		return req.Context().Err()
	}
}

func (c *conflictClient) record(conflict bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.conflict.Store(conflict)

	if !conflict {
		c.delay, c.pending = 0, 0

		return
	}

	c.delay = min(max(2*c.delay, c.base), c.cap)
	c.pending = time.Duration(int64(c.delay) * (jitterFloorPct + rand.Int64N(jitterSpanPct)) / 100) //nolint:gosec // retry jitter, not security
	c.waits = append(c.waits, c.pending)
}

func (c *conflictClient) pendingWait() time.Duration {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.pending
}

const (
	relatedLimit = 3
	errorRunes   = 200

	statusReady      = "ready"
	statusBlocked    = "blocked"
	statusFailed     = "failed"
	statusOverQuota  = "over_quota"
	statusNeedsRetry = "needs_retry"

	blockedSuffix = "\n\nCouldn't download the post itself, so it's searchable by its link and caption. Reply with a note to add context."
)

type readyWorker struct {
	river.WorkerDefaults[jobs.TelegramItemReady]
	pool     *pgxpool.Pool
	telegram TelegramService
	search   ports.SearchService
	logger   *zap.Logger
}

func RegisterReady(p service.Params, telegram TelegramService, search ports.SearchService) func(*river.Workers) {
	w := &readyWorker{pool: p.Pool, telegram: telegram, search: search, logger: p.Logger}

	return func(ws *river.Workers) { river.AddWorker(ws, w) }
}

func (w *readyWorker) Work(ctx context.Context, job *river.Job[jobs.TelegramItemReady]) error {
	uid, itemID := job.Args.UserID, job.Args.ItemID

	var it dbgen.ItemForReplyRow

	err := db.WithUser(ctx, w.pool, uid, func(tx pgx.Tx) (err error) {
		it, err = dbgen.New(tx).ItemForReply(ctx, itemID)

		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}

	if err != nil {
		return fmt.Errorf("telegram: item for reply: %w", err)
	}

	var related []items.Card

	if it.Status == statusReady {
		related, err = w.search.Related(ctx, uid, itemID, relatedLimit)
		if err != nil {
			w.logger.Warn("telegram_related_failed", zap.String("user_id", uid.String()), zap.String("item_id", itemID), zap.Error(err))

			related = nil
		}
	}

	text := readyText(it, related)
	if text == "" {
		return nil
	}

	if _, err := w.telegram.SendToUser(ctx, uid, text); err != nil {
		return fmt.Errorf("telegram: send ready reply: %w", err)
	}

	return nil
}

func readyText(it dbgen.ItemForReplyRow, related []items.Card) string {
	switch it.Status {
	case statusReady:
		body := readyBody(it)
		if len(related) == 0 {
			return body
		}

		return body + "\n\nRelated:\n" + strings.Join(lo.Map(related, func(c items.Card, i int) string {
			return fmt.Sprintf("%d. %s\n%s", i+1, cardLabel(c), c.URL)
		}), "\n")
	case statusBlocked:
		if it.Title == "" {
			return it.Url + blockedSuffix
		}

		return readyBody(it) + blockedSuffix
	case statusFailed:
		if !it.Processed {
			return fmt.Sprintf("Couldn't fetch %s: %s. The post may be deleted, private or unsupported. The link is kept; reply with a note to add context.", it.Url, clip(it.Error))
		}

		return fmt.Sprintf("Saved %s, but could not read it: %s. To add context, reply with a note.", it.Url, clip(it.Error))
	case statusOverQuota:
		return fmt.Sprintf("Saved %s, but you've used this month's processing allowance, so it isn't summarised yet. It will be when your allowance resets or you upgrade.", it.Url) //nolint:misspell // the spec fixes this user-facing copy
	case statusNeedsRetry:
		return fmt.Sprintf("Saved %s, but couldn't summarise it yet. It's searchable by its caption; send it again to retry.", it.Url) //nolint:misspell // the spec fixes this user-facing copy
	default:
		return ""
	}
}

func readyBody(it dbgen.ItemForReplyRow) string {
	tags := strings.Join(lo.Map(it.Tags, func(t string, _ int) string {
		return "#" + strings.ReplaceAll(t, " ", "_")
	}), " ")

	return strings.Join(lo.Compact([]string{lo.CoalesceOrEmpty(it.Title, it.Url), it.Summary, tags}), "\n")
}

func cardLabel(c items.Card) string {
	return lo.CoalesceOrEmpty(c.Title, c.URL)
}

func clip(s string) string {
	r := []rune(s)

	return string(r[:min(errorRunes, len(r))])
}

var (
	errChatGone    = errors.New("telegram: chat is gone")
	errSendNotMade = errors.New("telegram: send failed")
)

type notifier interface {
	Send(ctx context.Context, to notifications.Recipient, m notifications.Message) (notifications.Outcome, error)
	Enabled() bool
}

func (s *telegramService) SendToUser(ctx context.Context, userID uuid.UUID, text string) (bool, error) {
	if !s.notifier.Enabled() {
		return false, nil
	}

	var chat pgtype.Int8

	err := db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) (err error) {
		chat, err = dbgen.New(tx).ChatForUser(ctx, userID)

		return err
	})
	if err != nil {
		return false, fmt.Errorf("telegram: chat for user: %w", err)
	}

	if !chat.Valid {
		return false, nil
	}

	outcome, err := s.notifier.Send(ctx, recipient(chat.Int64), notifications.Message{Body: text})

	switch outcome {
	case notifications.OutcomeDelivered:
		return true, nil
	case notifications.OutcomeGone:
		return false, s.clearChat(ctx, userID)
	case notifications.OutcomeFailed:
	}

	if err == nil {
		err = errSendNotMade
	}

	return false, err
}

func (s *telegramService) sendToChat(ctx context.Context, chatID int64, text string) error {
	outcome, err := s.notifier.Send(ctx, recipient(chatID), notifications.Message{Body: text})

	switch outcome {
	case notifications.OutcomeDelivered:
		return nil
	case notifications.OutcomeGone:
		return errChatGone
	case notifications.OutcomeFailed:
	}

	if err == nil {
		err = errSendNotMade
	}

	return err
}

func (s *telegramService) clearChat(ctx context.Context, userID uuid.UUID) error {
	err := db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		return dbgen.New(tx).ClearChat(ctx, userID)
	})
	if err != nil {
		return fmt.Errorf("telegram: clear chat: %w", err)
	}

	s.logger.Info("telegram_chat_cleared", zap.String("user_id", userID.String()))

	return nil
}

func recipient(chatID int64) notifications.Recipient {
	return notifications.Recipient{Channel: "telegram", Address: strconv.FormatInt(chatID, 10)}
}
