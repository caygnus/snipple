package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/shopspring/decimal"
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
