# L1-03a: `pkg/ai` block: Gateway client and prices Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `pkg/ai` block: Gateway client and prices

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-1-server-core.md](../../plans/lane-1-server-core.md) ("Global Constraints" apply to this ticket).

---

### L1-03a: `pkg/ai` block: Gateway client and prices

Split from L1-03 (part 1 of 2; L1-03b adds the guard: kill switch, spend cap, breaker). Depends on: A-GATE · Blocks: L1-03b, L1-04, L1-14 · Parallel with: L1-01, L1-02, L1-15 · Size: 1.75 h · Features: F05, F06, F07

**Files**
- Create: `server/pkg/ai/{client.go,claude.go,embed.go,transcribe.go,prices.go,errors.go,client_test.go}`
- Modify: `server/pkg/ai/module.go`, `server/pkg/ai/README.md` (interface, config, error classes, price table, how to swap the Gateway for direct keys)

**Interfaces** (block; no Snipple types, no DB, no logger)

```go
type Config struct {
    Enabled bool; BaseURL, APIKey string
    DailyBudgetUSD  decimal.Decimal
    BreakerFailures int           // default 5
    BreakerOpen     time.Duration // default 3 * time.Minute
    Prices          map[string]Price // nil = DefaultPrices
    HTTP *http.Client; Now func() time.Time // tests
}
type Price struct{ InPerM, OutPerM, InPerMLong, OutPerMLong, PerSecond decimal.Decimal; LongAbove int64 } // USD
type SpendStore interface { // the caller implements it (snipple: app.ai_spend)
    SpentOn(ctx context.Context, day time.Time) (usdMicros int64, err error)
    Add(ctx context.Context, day time.Time, usdMicros int64) error
}
type Request struct {
    Model, System, Prompt string; Images [][]byte; JSONSchema map[string]any
    MaxTokens int; Effort string // "" = model default
}
type Usage struct{ Model string; InputTokens, OutputTokens int64; Seconds int; CostMicros int64; Duration time.Duration }
type Response struct{ Text string; JSON json.RawMessage; Refused bool; Usage Usage }
type Transcript struct{ Text, Language string; Usage Usage }

func New(cfg Config, spend SpendStore) (*Client, error)
func (c *Client) Complete(ctx context.Context, r Request) (Response, error)
func (c *Client) Understand(ctx context.Context, r Request) (Response, error) // Complete that requires JSONSchema (error without it); images first, then the prompt
func (c *Client) Embed(ctx context.Context, model string, texts []string, inputType string) ([][]float32, Usage, error)
func (c *Client) Transcribe(ctx context.Context, model string, audio []byte, mediaType string) (Transcript, error)
var ErrDisabled, ErrPermanent error
type UnavailableError struct{ RetryAt time.Time; Reason string } // "spend_cap" | "circuit_open"
func Module() fx.Option { return fx.Module("ai", fx.Provide(New)) // Config and SpendStore come from the app (internal/service/ai) }
```

This part declares every type above (including `ErrDisabled` and `UnavailableError`, in `errors.go`); L1-03b makes the guard return them.

- `Complete`/`Understand`: anthropic-sdk-go v2 `Messages.New` with `option.WithBaseURL(cfg.BaseURL)`, `option.WithAPIKey`, `option.WithMaxRetries(1)`, request timeout 90 s; images as base64 image blocks (media type sniffed) before one text block; `output_config.format = {type: json_schema, schema}` when a schema is given and the first text block returned as `JSON`; `output_config.effort` when set; no betas, no `fallbacks` (not verified through the Gateway). `stop_reason == refusal` → `Refused: true`, nil error. `stop_reason == max_tokens` or JSON failing `json.Valid` → `ErrPermanent` wrapped `invalid output`.
- `Embed`: `POST {base}/v1/embeddings`, `Authorization: Bearer`, body `{"model", "input": [...], "input_type"}` (`input_type` dropped if S1 says the Gateway rejects it), ≤128 inputs per request (split larger), timeout 30 s; response `data[i].embedding`, `usage.total_tokens`; any length ≠ 1024 → `ErrPermanent`; normalised to unit length.
- `Transcribe`: `POST {base}/v4/ai/transcription-model`, headers `ai-model-id: <model>`, `ai-transcription-model-specification-version: 4`, `Authorization: Bearer`; body and response per `s1-results.md` (expected `{"audio": "<base64>", "mediaType": "audio/mp4"}` → `{"text", "language", "durationInSeconds"}`); timeout 120 s; `Seconds = ceil(durationInSeconds)`.
- Error classes: network error, timeout, 408, 429, 5xx, 529 → transient (returned as-is); 401/403 → transient (a bad key pauses work instead of failing items); other 4xx → `ErrPermanent` wrapped with the status (`unsupported audio` for transcription 400/413/415/422).
- After every call with usage: `spend.Add(today, CostMicros)` (from the guard rules of L1-03b; this part needs it for the cost assertions below).
- `DefaultPrices` (USD per M tokens, so `CostMicros = ceil(in*InPerM + out*OutPerM)`): `claude-haiku-5-5` 0.10/0.50 (0.50/2.50 above 100k input tokens), `claude-sonnet-5-5` 2/10, `voyage/voyage-4` 0.06 input, `openai/gpt-transcribe` `PerSecond` 0.000075 ($0.27/h). Lookup strips a Gateway provider prefix (`anthropic/claude-haiku-5-5`). Unknown model → Sonnet rates and `Usage.Model` marked `unpriced:` so the adapter can log it; the cap still binds.

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR) (`httptest.Server` playing the Gateway, in-memory `SpendStore`, `Now` fixed at 2026-12-13T10:00Z):
  - `TestUnderstandRequest`: path `/v1/messages`, model `claude-haiku-5-5`, 2 image blocks then text, `output_config.format.type = "json_schema"`; reply usage 8000/1000 and `{"title":"x"}` → `JSON` equal; `CostMicros = 1300`; store has 1300 for 2026-12-13. `Understand` without a schema → error, no request.
  - `TestCompleteRefusal` (`Refused`, nil error, cost still added); `TestCompleteInvalidJSON`, `TestCompleteMaxTokens` → `errors.Is(err, ErrPermanent)`.
  - `TestEmbedShapes`: 130 inputs → 2 requests; `input_type = "query"` passed through; unit length; 512-dim reply → `ErrPermanent`.
  - `TestTranscribeRequest`: both headers, `audio` decodes to the bytes; `durationInSeconds: 59.2` → `Seconds = 60`, cost 4500.
  - `TestErrorClasses`: 429, 503, 529, timeout, 401 → not `ErrPermanent`; 400 → `ErrPermanent`.
  - `TestUnknownModelPricedAsSonnet`.
- [ ] Step 2: `go test ./pkg/ai/` → FAIL. Step 3: implement. Step 4: `go test -race ./pkg/ai/` → PASS; `golangci-lint run ./pkg/ai/...` → no depguard finding.

**Done when:** `cd server && go test -race ./pkg/ai/ -run 'Understand|Complete|Embed|Transcribe|ErrorClasses|UnknownModel' -count=1` → `ok`.
