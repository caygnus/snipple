package telegram

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/analytics"
	"github.com/omkar273/snipple/server/internal/config"
	"github.com/omkar273/snipple/server/internal/service"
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

type Poller struct {
	cfg            *config.Configuration
	handler        *Handler
	sender         *Sender
	tracker        tracker
	logger         *zap.Logger
	serverURL      string
	now            func() time.Time
	conflictClient *conflictClient

	mu          sync.Mutex
	lastCapture time.Time
	cancel      context.CancelFunc
	done        chan struct{}
}

func NewPoller(p service.Params, handler *Handler, sender *Sender) *Poller {
	return newPollerWithURL(p.Config, handler, sender, p.Analytics, p.Logger, "")
}

func newPollerWithURL(cfg *config.Configuration, h *Handler, s *Sender, an *analytics.Client, logger *zap.Logger, serverURL string) *Poller {
	return &Poller{cfg: cfg, handler: h, sender: s, tracker: an, logger: logger, serverURL: serverURL, now: time.Now, conflictClient: newConflictClient()}
}

func (p *Poller) Start(ctx context.Context) error {
	token := p.cfg.Telegram.BotToken
	if token == "" {
		p.logger.Info("telegram_bot_off")

		return nil
	}

	opts := []bot.Option{
		bot.WithSkipGetMe(),
		bot.WithDefaultHandler(p.onUpdate),
		bot.WithErrorsHandler(p.onError),
		bot.WithAllowedUpdates(bot.AllowedUpdates{"message"}),
		bot.WithNotAsyncHandlers(),
		bot.WithHTTPClient(pollTimeout, p.conflictClient),
	}
	if p.serverURL != "" {
		opts = append(opts, bot.WithServerURL(p.serverURL))
	}

	b, err := bot.New(token, opts...)
	if err != nil {
		return fmt.Errorf("telegram: new poller: %w", errors.New(p.redact(err))) //nolint:err113 // the library error can carry the token
	}

	pollCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	done := make(chan struct{})

	p.mu.Lock()
	p.cancel, p.done = cancel, done
	p.mu.Unlock()

	go func() {
		defer close(done)

		b.Start(pollCtx)
	}()

	p.logger.Info("telegram_poller_started")

	return nil
}

func (p *Poller) Stop(ctx context.Context) error {
	p.mu.Lock()
	cancel, done := p.cancel, p.done
	p.mu.Unlock()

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

func (p *Poller) onUpdate(ctx context.Context, _ *bot.Bot, u *models.Update) {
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

	reply := p.handler.Handle(ctx, in, func() { p.send(ctx, chat, progressText) })
	if reply != "" {
		p.send(ctx, chat, reply)
	}
}

func (p *Poller) send(ctx context.Context, chat int64, text string) {
	if err := p.sender.SendToChat(ctx, chat, text); err != nil {
		p.logger.Warn(logSendFailed, zap.String("error", p.redact(err)))
	}
}

func (p *Poller) onError(err error) {
	if p.conflictClient.conflict.Load() {
		p.logger.Warn(logPollConflict, zap.Int64("wait_ms", p.conflictClient.pendingWait().Milliseconds()))

		return
	}

	redacted := p.redact(err)
	p.logger.Error(logPollFailed, zap.String("error", redacted))

	p.mu.Lock()
	now := p.now()
	due := now.Sub(p.lastCapture) >= captureEvery
	if due {
		p.lastCapture = now
	}
	p.mu.Unlock()

	if due {
		p.tracker.CaptureError(context.Background(), errors.New(redacted), map[string]string{tagComponent: componentPoll}) //nolint:err113,forbidigo // the message is the redacted library error; the callback has no context
	}
}

func (p *Poller) redact(err error) string {
	token := p.cfg.Telegram.BotToken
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
