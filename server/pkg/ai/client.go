package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/shopspring/decimal"
	"go.uber.org/fx"
)

type Config struct {
	Enabled         bool
	BaseURL, APIKey string
	DailyBudgetUSD  decimal.Decimal
	BreakerFailures int
	BreakerOpen     time.Duration
	Prices          map[string]Price
	HTTP            *http.Client
	Now             func() time.Time
}

type SpendStore interface {
	SpentOn(ctx context.Context, day time.Time) (usdMicros int64, err error)
	Add(ctx context.Context, day time.Time, usdMicros int64) error
}

type Effort string

const (
	EffortLow    Effort = "low"
	EffortMedium Effort = "medium"
	EffortHigh   Effort = "high"
	EffortXHigh  Effort = "xhigh"
	EffortMax    Effort = "max"
)

type Request struct {
	Model, System, Prompt string
	Images                [][]byte
	JSONSchema            map[string]any
	MaxTokens             int
	Effort                Effort
}

type Usage struct {
	Model                     string
	InputTokens, OutputTokens int64
	Seconds                   int
	CostMicros                int64
	Duration                  time.Duration
}

type Response struct {
	Text    string
	JSON    json.RawMessage
	Refused bool
	Usage   Usage
}

type Transcript struct {
	Text, Language string
	Usage          Usage
}

type Client struct {
	cfg    Config
	spend  SpendStore
	prices map[string]Price

	mu        sync.Mutex
	failures  int
	openUntil time.Time
}

func New(cfg Config, spend SpendStore) (*Client, error) {
	if spend == nil {
		return nil, errNoSpend
	}
	cfg.BaseURL = strings.TrimRight(cfg.BaseURL, "/")
	if cfg.HTTP == nil {
		cfg.HTTP = &http.Client{}
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.BreakerFailures == 0 {
		cfg.BreakerFailures = 5
	}
	if cfg.BreakerOpen == 0 {
		cfg.BreakerOpen = 3 * time.Minute
	}
	prices := cfg.Prices
	if prices == nil {
		prices = DefaultPrices()
	}

	return &Client{cfg: cfg, spend: spend, prices: prices}, nil
}

func (c *Client) record(ctx context.Context, u Usage) error {
	if u.CostMicros == 0 {
		return nil
	}

	return c.spend.Add(ctx, c.today(), u.CostMicros)
}

func (c *Client) usage(model string, in, out int64, seconds int, took time.Duration) Usage {
	p := c.price(model)

	return Usage{Model: p.model, InputTokens: in, OutputTokens: out, Seconds: seconds, CostMicros: p.micros(in, out, seconds), Duration: took}
}

func (c *Client) post(ctx context.Context, path string, headers map[string]string, timeout time.Duration, note string, body, out any) error {
	payload, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("ai: encode request: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.BaseURL+path, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("ai: build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	res, err := c.cfg.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %w", errTransient, err)
	}
	defer func() { _ = res.Body.Close() }()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		return fmt.Errorf("%w: %w", errTransient, err)
	}
	if err := classify(res.StatusCode, note); err != nil {
		return err
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("%w: invalid output: %w", ErrPermanent, err)
	}

	return nil
}

var (
	ErrDisabled   = errors.New("ai: disabled")
	ErrPermanent  = errors.New("ai: permanent failure")
	errTransient  = errors.New("ai: transient failure")
	errBadRequest = errors.New("ai: request needs a json schema")
	errNoSpend    = errors.New("ai: spend store is required")
)

type Reason string

const (
	ReasonCircuitOpen Reason = "circuit_open"
	ReasonSpendCap    Reason = "spend_cap"
)

type UnavailableError struct {
	RetryAt time.Time
	Reason  Reason
}

func (e *UnavailableError) Error() string {
	return fmt.Sprintf("ai: unavailable (%s) until %s", e.Reason, e.RetryAt.Format(time.RFC3339))
}

func classify(status int, note string) error {
	switch {
	case status == http.StatusRequestTimeout, status == http.StatusTooManyRequests,
		status == http.StatusUnauthorized, status == http.StatusForbidden, status >= 500:
		return fmt.Errorf("%w: status %d", errTransient, status)
	case status >= 400:
		return fmt.Errorf("%w: %s (status %d)", ErrPermanent, note, status)
	}

	return nil
}

func Module() fx.Option { return fx.Module("ai", fx.Provide(New)) } //nolint:ireturn // fx modules are only available as fx.Option

func (c *Client) today() time.Time {
	return c.cfg.Now().UTC().Truncate(24 * time.Hour)
}

func (c *Client) admit(ctx context.Context) error {
	if !c.cfg.Enabled {
		return ErrDisabled
	}
	c.mu.Lock()
	openUntil := c.openUntil
	c.mu.Unlock()
	if c.cfg.Now().Before(openUntil) {
		return &UnavailableError{RetryAt: openUntil, Reason: ReasonCircuitOpen}
	}
	day := c.today()
	spent, err := c.spend.SpentOn(ctx, day)
	if err != nil {
		return fmt.Errorf("ai: read spend: %w", err)
	}
	if decimal.NewFromInt(spent).GreaterThanOrEqual(c.cfg.DailyBudgetUSD.Mul(decimal.NewFromInt(microsPerUSD))) {
		return &UnavailableError{RetryAt: day.Add(24 * time.Hour), Reason: ReasonSpendCap}
	}

	return nil
}

func (c *Client) settle(err error, refused bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	switch {
	case errors.Is(err, errTransient):
		c.failures++
		if c.failures >= c.cfg.BreakerFailures {
			c.openUntil = c.cfg.Now().Add(c.cfg.BreakerOpen)
		}
	case err == nil && !refused:
		c.failures = 0
	}
}

type Price struct {
	InPerM, OutPerM, InPerMLong, OutPerMLong, PerSecond decimal.Decimal
	LongAbove                                           int64
}

const (
	sonnetModel   = "claude-sonnet-5-5"
	unpricedMark  = "unpriced:"
	microsPerUSD  = 1_000_000
	longThreshold = 100_000
)

func DefaultPrices() map[string]Price {
	d := decimal.RequireFromString

	return map[string]Price{
		"claude-haiku-5-5":      {InPerM: d("0.10"), OutPerM: d("0.50"), InPerMLong: d("0.50"), OutPerMLong: d("2.50"), LongAbove: longThreshold},
		sonnetModel:             {InPerM: d("2"), OutPerM: d("10")},
		"voyage/voyage-4":       {InPerM: d("0.06")},
		"openai/gpt-transcribe": {PerSecond: d("0.000075")},
	}
}

type priced struct {
	Price
	model string
}

func (c *Client) price(model string) priced {
	if p, ok := c.prices[model]; ok {
		return priced{p, model}
	}
	if _, bare, ok := strings.Cut(model, "/"); ok {
		if p, ok := c.prices[bare]; ok {
			return priced{p, model}
		}
	}

	return priced{c.prices[sonnetModel], unpricedMark + model}
}

func (p Price) micros(in, out int64, seconds int) int64 {
	inRate, outRate := p.InPerM, p.OutPerM
	if p.LongAbove > 0 && in > p.LongAbove {
		inRate, outRate = p.InPerMLong, p.OutPerMLong
	}
	usd := decimal.NewFromInt(in).Mul(inRate).
		Add(decimal.NewFromInt(out).Mul(outRate)).
		Add(decimal.NewFromInt(int64(seconds)).Mul(p.PerSecond).Mul(decimal.NewFromInt(microsPerUSD)))

	return usd.Ceil().IntPart()
}
