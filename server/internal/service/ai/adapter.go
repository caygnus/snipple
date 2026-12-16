package ai

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/config"
	"github.com/omkar273/snipple/server/internal/db"
	"github.com/omkar273/snipple/server/internal/domain/ports"
	"github.com/omkar273/snipple/server/internal/repository/postgres/ai/dbgen"
	"github.com/omkar273/snipple/server/internal/service"
	aigw "github.com/omkar273/snipple/server/pkg/ai"
)

const (
	purposeUnderstand                 = "understand"
	purposeRerank                     = "rerank"
	kindAITokens      ports.QuotaKind = "ai_tokens"
	audioMediaType                    = "audio/mp4"
	unpricedPrefix                    = "unpriced:"
)

func Module() fx.Option { //nolint:ireturn // fx modules are only available as fx.Option
	return fx.Module("service-ai", fx.Provide(
		fx.Annotate(NewClient, fx.As(new(ports.AI))),
		newGatewayConfig,
		newSpendStore,
	))
}

func newGatewayConfig(cfg *config.Configuration) aigw.Config {
	return aigw.Config{
		Enabled:        cfg.AI.Enabled,
		BaseURL:        cfg.AI.GatewayBaseURL,
		APIKey:         cfg.AI.GatewayAPIKey,
		DailyBudgetUSD: cfg.AI.DailyBudgetUSD,
	}
}

type Client struct {
	gateway *aigw.Client
	cfg     *config.Configuration
	quota   ports.Quota
	logger  *zap.Logger

	mu     sync.Mutex
	logged map[aigw.Reason]time.Time
}

func NewClient(p service.Params, gateway *aigw.Client, quota ports.Quota) *Client {
	return &Client{gateway: gateway, cfg: p.Config, quota: quota, logger: p.Logger, logged: map[aigw.Reason]time.Time{}}
}

func (c *Client) Complete(ctx context.Context, r ports.CompleteRequest) (ports.CompleteResponse, error) {
	req := aigw.Request{
		Model: r.Model, System: r.System, Prompt: r.Prompt, Images: r.Images, JSONSchema: r.JSONSchema, MaxTokens: r.MaxTokens,
	}
	if r.Purpose == purposeUnderstand || r.Purpose == purposeRerank {
		req.Effort = aigw.EffortLow
	}

	start := time.Now()

	var (
		resp aigw.Response
		err  error
	)
	if r.Purpose == purposeUnderstand && (len(r.Images) > 0 || r.JSONSchema != nil) {
		resp, err = c.gateway.Understand(ctx, req)
	} else {
		resp, err = c.gateway.Complete(ctx, req)
	}

	c.after(ctx, r.UserID, r.Purpose, r.Model, resp.Usage, resp.Refused, err, start)

	return ports.CompleteResponse{
		Text: resp.Text, JSON: resp.JSON, Refused: resp.Refused, InputTokens: resp.Usage.InputTokens, OutputTokens: resp.Usage.OutputTokens,
	}, c.mapErr(err)
}

func (c *Client) Embed(ctx context.Context, texts []string, kind ports.EmbedKind) ([][]float32, error) { //nolint:forbidigo // embedding vectors are floats
	start := time.Now()
	vectors, usage, err := c.gateway.Embed(ctx, c.cfg.AI.Models.Embed, texts, string(kind))
	c.after(ctx, uuid.Nil, "embed", c.cfg.AI.Models.Embed, usage, false, err, start)

	return vectors, c.mapErr(err)
}

func (c *Client) Transcribe(ctx context.Context, audioPath string, userID uuid.UUID) (ports.Transcript, error) {
	audio, err := os.ReadFile(audioPath) //nolint:gosec // the pipeline passes a path from media.Store
	if err != nil {
		return ports.Transcript{}, fmt.Errorf("read audio: %w", err)
	}

	start := time.Now()
	t, err := c.gateway.Transcribe(ctx, c.cfg.AI.Models.Transcribe, audio, audioMediaType)
	c.after(ctx, userID, "transcribe", c.cfg.AI.Models.Transcribe, t.Usage, false, err, start)

	return ports.Transcript{Text: t.Text, Language: t.Language, Seconds: t.Usage.Seconds}, c.mapErr(err)
}

func (c *Client) after(ctx context.Context, user uuid.UUID, purpose, reqModel string, u aigw.Usage, refused bool, err error, start time.Time) {
	model, unpriced := strings.CutPrefix(u.Model, unpricedPrefix)
	if unpriced {
		c.logger.Error("ai_price_unknown", zap.String("model", model))
	}
	if model == "" {
		model = reqModel
	}

	c.logger.Info("ai_call", zap.String("model", model), zap.String("purpose", purpose),
		zap.Int64("input_tokens", u.InputTokens), zap.Int64("output_tokens", u.OutputTokens), zap.Int("seconds", u.Seconds),
		zap.Int64("cost_usd_micros", u.CostMicros), zap.Int64("duration_ms", time.Since(start).Milliseconds()),
		zap.String("outcome", outcome(err, refused)))

	if tokens := u.InputTokens + u.OutputTokens; user != uuid.Nil && tokens > 0 {
		if qerr := c.quota.Record(ctx, user, kindAITokens, tokens); qerr != nil {
			c.logger.Error("ai_usage_record_failed", zap.String("user_id", user.String()), zap.Error(qerr))
		}
	}
}

func outcome(err error, refused bool) string {
	var unavailable *aigw.UnavailableError

	switch {
	case errors.Is(err, aigw.ErrDisabled):
		return "disabled"
	case errors.As(err, &unavailable):
		return "unavailable"
	case errors.Is(err, aigw.ErrPermanent):
		return "permanent"
	case err != nil:
		return "transient"
	case refused:
		return "refused"
	}

	return "ok"
}

func (c *Client) mapErr(err error) error {
	var unavailable *aigw.UnavailableError

	switch {
	case err == nil:
		return nil
	case errors.Is(err, aigw.ErrDisabled):
		return ports.ErrAIDisabled
	case errors.As(err, &unavailable):
		c.logUnavailable(unavailable)

		return &ports.AIUnavailableError{RetryAt: unavailable.RetryAt, Reason: string(unavailable.Reason)}
	case errors.Is(err, aigw.ErrPermanent):
		return fmt.Errorf("%w: %w", ports.ErrAIPermanent, err)
	}

	return err //nolint:wrapcheck // other errors reach the caller unchanged
}

func (c *Client) logUnavailable(e *aigw.UnavailableError) {
	c.mu.Lock()
	seen := c.logged[e.Reason].Equal(e.RetryAt)
	c.logged[e.Reason] = e.RetryAt
	c.mu.Unlock()

	if seen {
		return
	}

	if e.Reason == aigw.ReasonSpendCap {
		c.logger.Error("ai_spend_cap_reached", zap.Time("retry_at", e.RetryAt))
	} else {
		c.logger.Warn("ai_circuit_open", zap.Time("retry_at", e.RetryAt))
	}
}

type spendStore struct{ pool *pgxpool.Pool }

func newSpendStore(pool *pgxpool.Pool) aigw.SpendStore { //nolint:ireturn // pkg/ai takes the store as an interface
	return &spendStore{pool: pool}
}

func (s *spendStore) SpentOn(ctx context.Context, day time.Time) (int64, error) {
	var micros int64

	err := db.WithSystem(ctx, s.pool, func(tx pgx.Tx) error {
		var err error

		micros, err = dbgen.New(tx).SpentOn(ctx, pgtype.Date{Time: day, Valid: true})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}

		return err //nolint:wrapcheck // wrapped below
	})
	if err != nil {
		return 0, fmt.Errorf("read ai spend: %w", err)
	}

	return micros, nil
}

func (s *spendStore) Add(ctx context.Context, day time.Time, usdMicros int64) error {
	err := db.WithSystem(ctx, s.pool, func(tx pgx.Tx) error {
		return dbgen.New(tx).AddSpend(ctx, dbgen.AddSpendParams{Day: pgtype.Date{Time: day, Valid: true}, Micros: usdMicros}) //nolint:wrapcheck // wrapped below
	})
	if err != nil {
		return fmt.Errorf("add ai spend: %w", err)
	}

	return nil
}
