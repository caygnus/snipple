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
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/config"
	"github.com/omkar273/snipple/server/internal/db"
	"github.com/omkar273/snipple/server/internal/domain/ports"
	"github.com/omkar273/snipple/server/internal/repository/postgres/ai/dbgen"
	"github.com/omkar273/snipple/server/internal/service"
	"github.com/omkar273/snipple/server/internal/types"
	aigw "github.com/omkar273/snipple/server/pkg/ai"
)

const (
	purposeUnderstand                 = "understand"
	purposeRerank                     = "rerank"
	kindAITokens      ports.QuotaKind = "ai_tokens"
	audioMediaType                    = "audio/mp4"
	unpricedPrefix                    = "unpriced:"
)

func GatewayConfig(cfg *config.Configuration) aigw.Config {
	return aigw.Config{
		Enabled:        cfg.AI.Enabled,
		BaseURL:        cfg.AI.GatewayBaseURL,
		APIKey:         cfg.AI.GatewayAPIKey,
		DailyBudgetUSD: cfg.AI.DailyBudgetUSD,
	}
}

type aiService struct {
	gateway *aigw.Client
	cfg     *config.Configuration
	quota   ports.QuotaService
	logger  *zap.Logger

	mu     sync.Mutex
	logged map[aigw.Reason]time.Time
}

func NewAIService(p service.Params, gateway *aigw.Client, quota ports.QuotaService) ports.AIService {
	return &aiService{gateway: gateway, cfg: p.Config, quota: quota, logger: p.Logger, logged: map[aigw.Reason]time.Time{}}
}

func (c *aiService) Complete(ctx context.Context, r ports.CompleteRequest) (*ports.CompleteResponse, error) {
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

	c.after(ctx, r.Purpose, r.Model, resp.Usage, resp.Refused, err, start)

	if err != nil {
		return nil, c.mapErr(err)
	}

	return &ports.CompleteResponse{
		Text: resp.Text, JSON: resp.JSON, Refused: resp.Refused, InputTokens: resp.Usage.InputTokens, OutputTokens: resp.Usage.OutputTokens,
	}, nil
}

func (c *aiService) Embed(ctx context.Context, texts []string, kind ports.EmbedKind) ([][]float32, error) { //nolint:forbidigo // embedding vectors are floats
	start := time.Now()
	vectors, usage, err := c.gateway.Embed(ctx, c.cfg.AI.Models.Embed, texts, string(kind))
	c.after(types.WithUserID(ctx, uuid.Nil), "embed", c.cfg.AI.Models.Embed, usage, false, err, start)

	return vectors, c.mapErr(err)
}

func (c *aiService) Transcribe(ctx context.Context, audioPath string) (*ports.Transcript, error) {
	audio, err := os.ReadFile(audioPath) //nolint:gosec // the pipeline passes a path from media.Store
	if err != nil {
		return nil, fmt.Errorf("read audio: %w", err)
	}

	start := time.Now()
	t, err := c.gateway.Transcribe(ctx, c.cfg.AI.Models.Transcribe, audio, audioMediaType)
	c.after(ctx, "transcribe", c.cfg.AI.Models.Transcribe, t.Usage, false, err, start)

	if err != nil {
		return nil, c.mapErr(err)
	}

	return &ports.Transcript{Text: t.Text, Language: t.Language, Seconds: t.Usage.Seconds}, nil
}

func (c *aiService) after(ctx context.Context, purpose, reqModel string, u aigw.Usage, refused bool, err error, start time.Time) {
	user := types.UserID(ctx)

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
		if qerr := c.quota.Record(ctx, kindAITokens, tokens); qerr != nil {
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

func (c *aiService) mapErr(err error) error {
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

	return err
}

func (c *aiService) logUnavailable(e *aigw.UnavailableError) {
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

func NewSpendStore(pool *pgxpool.Pool) aigw.SpendStore {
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

		return err
	})
	if err != nil {
		return 0, fmt.Errorf("read ai spend: %w", err)
	}

	return micros, nil
}

func (s *spendStore) Add(ctx context.Context, day time.Time, usdMicros int64) error {
	err := db.WithSystem(ctx, s.pool, func(tx pgx.Tx) error {
		return dbgen.New(tx).AddSpend(ctx, dbgen.AddSpendParams{Day: pgtype.Date{Time: day, Valid: true}, Micros: usdMicros})
	})
	if err != nil {
		return fmt.Errorf("add ai spend: %w", err)
	}

	return nil
}
