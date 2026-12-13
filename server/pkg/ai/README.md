# pkg/ai

The one client for the Vercel AI Gateway: Claude (`Complete`, `Understand`), embeddings (`Embed`) and transcription (`Transcribe`). A block: it imports no Snipple code, no database and no logger. `Module()` provides `New`; the app supplies `Config` and a `SpendStore`.

## Interface

- `Complete(ctx, Request) (Response, error)`: Claude through anthropic-sdk-go v2 (Gateway base URL, 1 SDK retry, 90 s timeout). Images go first as base64 blocks, then one text block.
- `Understand`: `Complete` that requires `JSONSchema`; the first text block comes back as `JSON`.
- `Embed(ctx, model, texts, inputType)`: `POST {base}/v1/embeddings`, 128 inputs per request, 30 s. Every vector must have 1024 dimensions and is normalised to unit length.
- `Transcribe(ctx, model, audio, mediaType)`: `POST {base}/v4/ai/transcription-model` with `ai-model-id` and `ai-transcription-model-specification-version: 4`, 120 s. `Seconds = ceil(durationInSeconds)`.

Every call with usage adds its cost (USD micros) to `SpendStore.Add` for today, UTC. 
## Guards

Before every call, in order: `Enabled == false` returns `ErrDisabled` (no request); an open breaker returns `*UnavailableError{RetryAt: openUntil, Reason: "circuit_open"}`; today's spend (UTC) at or above `DailyBudgetUSD` returns `*UnavailableError{RetryAt: next UTC midnight, Reason: "spend_cap"}`. A zero `DailyBudgetUSD` blocks every call. Calls in flight when the cap is reached finish and are counted.

The breaker is per `Client`. Each method call that returns a transient error adds one failure (a `Complete` the SDK retried once is one failure); `BreakerFailures` (default 5) opens it for `BreakerOpen` (default 3 minutes). A success resets the count; permanent errors and refusals change nothing. After the open time the first transient failure reopens it at once and the first success closes it.

## Error classes

| Case | Result |
| --- | --- |
| network error, timeout, 408, 429, 5xx, 529, 401, 403 | transient (not `ErrPermanent`) |
| other 4xx | `ErrPermanent` with the status (`unsupported audio` for transcription) |
| `max_tokens` stop, invalid JSON, wrong embedding size | `ErrPermanent` (`invalid output`) |
| `stop_reason: refusal` | `Refused: true`, nil error |

## Prices

`DefaultPrices()`, USD per million tokens unless noted: `claude-haiku-5-5` 0.10 in / 0.50 out (0.50 / 2.50 above 100k input tokens), `claude-sonnet-5-5` 2 / 10, `voyage/voyage-4` 0.06 in, `openai/gpt-transcribe` 0.000075 per second. A provider prefix (`anthropic/`) is stripped. An unknown model is priced as Sonnet and `Usage.Model` starts with `unpriced:`. Override with `Config.Prices`.

## Swapping the Gateway for direct keys

Point `Config.BaseURL` at the provider and set its key. Claude works against `api.anthropic.com` as is; embeddings and transcription use the Gateway's paths, so a direct provider needs a new method body in `embed.go` or `transcribe.go`.
