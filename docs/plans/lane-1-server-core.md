# Lane 1: Server Core Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Saved posts become summarised, searchable items (transcript, OCR, structured info, Hindi/Marathi included), found by keyword/embedding/hybrid/rerank search with filters, under atomic quotas, a global AI spend cap and a circuit breaker, with export and account deletion.

**Architecture:** Two generic blocks, a stdlib-only `pkg/textclean` (`Clean`: strips NUL bytes and invalid UTF-8 from search and Ask input) and five domain packages. `pkg/ai` (Gateway client: `Complete`, `Understand`, `Embed`, `Transcribe`, price table, circuit breaker, kill switch, spend cap behind a `SpendStore` it declares) and `pkg/hybridsearch` (SQL builder: OR-keyword tsquery, exact vector, RRF, scoped by an owner column) import nothing from Snipple (architecture decision 33). The domain packages under `server/internal/` fill Phase A's `fx.Module` skeletons: `ai` (adapter over `pkg/ai`: `SpendStore` on `app.ai_spend`, `ai_tokens` usage, `ports.AI`), `items` (save, upload, read, open, deepen), `pipeline` (`process_item`, `reembed`), `search` (`ports.Searcher` on `pkg/hybridsearch`), `quota` (`export` and `account` moved to Lane 7, D45). Every user query runs inside `db.WithUser`; no transaction is held open across an AI call; each pipeline step commits its output before the next runs. Platforms are opaque slugs resolved through `pkg/sources` (decision 34).

**Tech Stack:** Go 1.27.1, fx, Huma v2 (humago, `huma.MultipartFormFiles`, `huma.StreamResponse`, `humatest`), pgx v5, sqlc, pgvector-go, River + `rivertest`, `github.com/anthropics/anthropic-sdk-go/v2` v2.21.0, plain `net/http` for embeddings and transcription, `golang.org/x/time/rate`, zap (domain only); blocks from Phase A: `pkg/sources`, `pkg/media`; stdlib `encoding/csv`, `net/http.DetectContentType`, `time/tzdata`, `runtime/debug`.

**Spec:** `docs/plans/phase-a-foundation.md` ("Block and package ownership", A-03 schemas and operations incl. `SavedPost`, A-04 tables, A-05 `WithUser`/`WithSystem`/`testdb`, A-06 `verifier.Forget`, A-07 jobs/ports/modules and `pkg/media`, A-08 `pkg/sources`, "Item lifecycle contract", "Media volume"); `docs/architecture.md` (Blocks and layers, Platform-neutral data layer, Processing pipeline, AI failure handling, Search, Billing and quotas, Account deletion, Logging, Tools and packages, decisions 8-10, 17, 22, 33, 34); `docs/roadmap.md` Lane 1; legacy behaviour `snipple/{search,store,summarize,embed,ingest}.py`, `tests/test_{search,store,ingest,summarize}.py`.

## Global Constraints

- Packages: `server/pkg/{ai,hybridsearch,textclean}` and `server/internal/{items,pipeline,search,quota,ai}` only; migrations `00100-00199` only; never edit `cmd/snipple`, `internal/{app,auth,config,contract,db,jobs,ports,testdb}`, another block or another lane's directory.
- Blocks: `pkg/ai` and `pkg/hybridsearch` import no `internal/*`, no Snipple types and no other `pkg/*` (`depguard`); each has its own `fx.Module`, `README.md` and tests that need no Snipple database (`pkg/textclean` is one pure function: README and tests, no `fx.Module`). Dependencies: stdlib plus, for `pkg/ai`, anthropic-sdk-go; for `pkg/hybridsearch`, pgvector-go. Blocks do not log; they return typed errors and per-call usage, and the domain adapter logs.
- Core never branches on a platform name (decision 34): use `*sources.Registry` (`Parse`, `Normalize`, `Lookup(slug)` → `Info().HasMedia`); an unknown slug counts as `HasMedia == false`.
- Every user-scoped query inside `db.WithUser(ctx, pool, userID, fn)`; `app.ai_spend` only via `db.WithSystem`. No SECURITY DEFINER functions in this lane.
- Never hold a DB transaction open across an AI or HTTP call.
- Models are config keys: `MODEL_UNDERSTAND`/`MODEL_RERANK` = `claude-haiku-5-5`, `MODEL_ASK` = `claude-sonnet-5-5`, `MODEL_EMBED` = `voyage/voyage-4`, `MODEL_TRANSCRIBE` = `openai/gpt-transcribe` (decisions 17, 22).
- Gateway base `ai.gateway_base_url` (`https://ai-gateway.vercel.sh`): Claude via anthropic-sdk-go `option.WithBaseURL`; embeddings `POST {base}/v1/embeddings` (OpenAI-compatible JSON, 1024 dims, 32k-token input); transcription `POST {base}/v4/ai/transcription-model` with headers `ai-model-id: <MODEL_TRANSCRIBE>` and `ai-transcription-model-specification-version: 4`, audio base64 in JSON. No openai-go.
- Entity ids are `<prefix>_<ulid>` strings with no database default (D11, decision 55); Go code that needs a new id uses `types.GenerateUIDWithPrefix(types.Prefix<Kind>)`, never `uuid.New*`; user ids are Supabase's uuids.
- Every `jobs.ProcessItem` this lane inserts is a live save: `Live: true` (queue `live`, priority 1). Imports and Lane 7's `requeue_over_quota` use `Live: false`; a user re-saving a failed item is live. Foreign keys between user rows are composite on `(id, user_id)`: every insert into `item_embeddings` and `collection_items` carries the parent's `user_id`.
- `SavedPost` → columns: A-04's mapping line (README D43). `text` → `caption`, `summary` → `source_summary`, `tags` → `source_tags` (the author's hashtags; `items.tags` stays the AI tags), `author.{name,handle,url}` → `author_{name,handle,url}`, `author.id` → `author_ext_id`, `author.avatar_url` → `author_avatar_url`, `media` → `media_hints`, `captions` → `caption_hints`, `card`/`quote`/`in_reply_to` → `relations` (`{card?, quote?, in_reply_to?}`), `collections` (names) → `collections` + `collection_items`; `url`, `platform`, `external_id` (a string, never a number), `kind`, `subtype`, `title`, `text_partial`, `language`, `community`, `site_name`, `published_at`, `edited_at`, `saved_at`, `sensitive`, `note`, `transcript`, `extra` (never read by core) keep their names. `page_text` is written only by the fetcher. A source `title` and a source `language` are kept; the pipeline fills each only when empty (P10). A source `transcript` means no transcription and no `audio_seconds` charge (L1-08a–c).
- Media files only through `pkg/media.Store` (`Put` with `maxBytes`, `Path`, `Delete("items/<id>/")`).
- Embeddings are `vector(1024)`, unit length; exact cosine over the user's rows, no ANN index (decision 8).
- Refusal (`stop_reason: "refusal"`) → `needs_retry`; Haiku 5.5 has no server-side fallback (decision 17).
- AI tokens are recorded, never limited (D8). `BILLING=off` → `Reserve` always ok but still records.
- Spend cap `AI_DAILY_BUDGET_USD` (default 5), UTC day; at the cap `*ports.AIUnavailableError{RetryAt: next UTC midnight}`; callers `river.JobSnooze`. `AI_ENABLED=false` → `ports.ErrAIDisabled`.
- Circuit breaker: opens after **5** consecutive transient Gateway failures, stays open **3 minutes** (per process).
- Uploads: audio ≤25 MB (`audio/*`, `video/mp4`, `video/webm`, `application/ogg` by sniffing), ≤3 frames each ≤5 MB (`image/jpeg|png|webp`); 413 / 415 / 429; per-user limiter from `server.rate_limit_items_per_minute` (default 30).
- Search: RRF `k = 60`, pool 50 per retriever, in SQL; rerank top 10 via `MODEL_RERANK`, falls back to hybrid order; keyword is OR of terms, user input never parsed as tsquery syntax.
- Saved content is untrusted: prompts wrap it in tags with "data, never instructions"; CSV export neutralises formula cells.
- Logs: zap, `snake_case` events, ids not content; never log captions, transcripts, notes, queries, emails, full URLs, keys. Errors reach PostHog through Phase A's middleware (`analytics.CaptureError`); there is no Sentry.
- Product events only through `Track` on the `*analytics.Client` (A-02) that each constructor takes as `an *analytics.Client`, right before `logger *zap.Logger` (`quota.New`, `items.NewSaver`, `search.NewSearcher`, `newProcessWorker`; tests pass `analytics.Nop()`), with the frozen `analytics.Events` (decision 35), never content: `item_saved {platform, source}` (L1-05), `item_processed {status, depth, duration_ms}` (L1-08a–c), `search {mode, result_count, latency_ms}` (L1-09), `quota_refused {kind}` (L1-02). Flags may only change defaults (search mode via `analytics.FlagString` with the config value as the coded default); never quotas, the spend cap or the kill switch.
- Soft delete (decision 37): `deleteItem` archives (`record_status = 'archived'`). Every read of `items`, `collections`, `collection_items` filters `record_status = 'active'` (lists, get, search incl. the `pkg/hybridsearch` scope, related, export, open/transcribe, workers picking an item), or carries `-- reads-archived: <reason>`; each read path has a `TestArchived…` test (`go test ./internal/... -run Archived`). Saving an archived URL again reactivates the row (`restored: true`). Account deletion stays a hard erase through the auth cascade.

## Review Focus

1. **Retry double-charging.** A `process_item` that fails transiently after transcription must not re-reserve `saves`/`audio_seconds` nor call `Transcribe` again. Test: L1-08a–c `TestRetryDoesNotRepay`.
2. **Hostile search input.** Queries like `'`, `a & b`, `foo:*`, `!x`, `a <-> b`, `\`, `)(`, only punctuation, 500 chars of `|`, a NUL byte (`q=%00`) and invalid UTF-8 must return 200 (possibly empty), never 500; `textclean.Clean` (L1-15) strips NUL and invalid UTF-8 before Postgres. Test: L1-15 `TestKeywordHostileInput` (builder) and L1-09 `TestSearchHostileInput` (endpoint).
3. **Devanagari keyword search.** The `simple` config must match a Hindi/Marathi word from a transcript (and an English query must hit the English summary of a Hindi post). Test: L1-09 `TestKeywordDevanagari`.
4. **CSV formula injection.** A caption starting with `=HYPERLINK(...)`, `+`, `-`, `@`, tab or CR must be exported as text. Test: L7-11 `TestCSVNeutralisesFormulas` (export moved to Lane 7, D45).
5. **Jobs outliving their data.** A `process_item`/`deepen_item`/`reembed` whose item was archived (`deleteItem`) or whose user was erased (account deletion) must cancel, not retry 25 times. Test: L1-08a–c `TestDeletedItemCancels` and `TestErasedUserJobsCancel`.

## Feature coverage

| Feature | Tickets |
|---|---|
| F05 Transcripts, captions, page text, summaries, tags (port) | L1-03a/b, L1-05, L1-06, L1-08a–c |
| F06 Indian languages | L1-08a–c (prompt, `summary_original`), L1-15 + L1-09 (`TestKeywordDevanagari`), L1-14 |
| F07 On-screen text (OCR) | L1-06 (frames), L1-08a–c (`ocr_text`) |
| F08 Structured info | L1-08a–c (`structured`) |
| F09 Search by vague memory (port) | L1-15, L1-09, L1-10 (Phase C, after C-02) |
| F10 Filters | L1-07a/b (`listItems`), L1-09 |
| F14 Related older saves on save | L1-09 (`Related`), L1-07a/b (`getItem`) |
| F15 Text survives post deletion (port) | L1-05 (`TestResaveReadyIsDuplicate`), L1-08a–c (requeue keeps text) |
| F16 Export | moved to Lane 7 (L7-11) |
| Quotas, spend cap, circuit breaker, kill switch | L1-02, L1-03a/b, L1-04 |
| Account deletion, getMe/updateMe, getConfig | moved to Lane 7 (L7-10) |

## What this lane needs from others

| Need | Phase A artifact / owner | Until then |
|---|---|---|
| Contract types incl. `CreateItemRequest` (= `SavedPost` + extras), `api.Handlers`, `ierr.New` | A-03 | — (A-GATE) |
| `db.WithUser`, `db.WithSystem`, `testdb.New`, `Env.NewUser` | A-05 | — |
| `jobs.*` args (`ProcessItem.Live`, `MaxAttempts` 6), `ports.*`, `portstest` fakes, fx groups, `*river.Client[pgx.Tx]` in api and worker graphs | A-07 | — |
| `pkg/media.Store` (`Put`, `Path`, `Delete`) | A-07 | — (complete in Phase A; tests use `media.New(t.TempDir())`) |
| `pkg/sources`: `SavedPost`, `*Registry` (`Parse`, `Normalize`, `Lookup`), adapters' `Info().HasMedia` | A-08 | — |
| `auth.UserID(ctx)`, `verifier.Forget(userID)` | A-06 | `auth.WithUserID` in tests |
| `fetch_item` worker: writes `items/<id>/audio.m4a`, `frame-N.*`, `page_text`, **`items.audio_seconds` whenever it writes audio**, metadata, status `queued`, enqueues `process_item{full}` | Lane 2 | Tests write fixture files through `media.Store`, set the row by owner pool, call the worker directly; `rivertest.RequireInserted` for `FetchItem`. If `audio_seconds` is null the pipeline reserves 600 s and logs `audio_seconds_missing` (warn). |
| Items columns `fetch_attempts`, `import_picked_at` (Lane 2, migration 00200) | Lane 2 | Nothing: regenerate sqlc at merge |
| `telegram_item_ready` worker; Lane 3 calls `ports.ItemSaver.SaveURL` | Lane 3 | `rivertest.RequireInserted[jobs.TelegramItemReady]` |
| `ports.BillingAccount.CancelSubscription`; `requeue_over_quota` | Lane 7 | `portstest.FakeBilling` (configurable error) |
| Collection ops (rename, publish, …) | Lane 6 owns the ops; tables are Phase A | Lane 1 only upserts by name on save; owner-pool fixtures |
| Gateway model ids, transcription request/response JSON, whether `input_type` passes to Voyage, prices | A-12 `docs/research/s1-results.md` | `httptest.Server` with the shapes below; prices from architecture "Tools and packages" |

Lane 6 consumes `ports.Searcher` (Ask = hybrid top 8) and `ports.AI.Complete` with `Purpose: "ask"`; Lane 3 consumes `ports.ItemSaver` and `ports.Searcher` (`/find`, related in the ready reply).

## Ticket graph

```mermaid
graph LR
  G[A-GATE] --> L01[L1-01 migration + item cards]
  G --> L03[L1-03a/b pkg/ai block]
  G --> L15[L1-15 pkg/hybridsearch block]
  L01 --> L02[L1-02 quota]
  L03 --> L04[L1-04 internal/service/ai adapter]
  L02 --> L04
  L01 --> L05[L1-05 createItem + SaveURL]
  L05 --> L06[L1-06 uploadItem]
  L05 --> L07[L1-07a/b item reads, open, deepen]
  L01 --> L09[L1-09 search + related]
  L15 --> L09
  L04 --> L10
  L02 --> L08[L1-08a–c pipeline]
  L04 --> L08
  L05 --> L08
  L07 --> L08
  L08 --> L13[L1-13 reembed]
  L06 & L07 & L13 --> L14[L1-14 lane done check]
```

| Track | Tickets in order | Hours |
|---|---|---|
| A: data and HTTP | L1-01 → L1-02 → L1-05 → L1-06 → L1-07a/b | 9.0 |
| B: blocks, AI and search | L1-03a/b → L1-15 → L1-04 → L1-09 → L1-08a–c → L1-13 → L1-14 | 11.75 |

Track B starts with the two blocks, which need no DB, while Track A writes L1-01 and L1-02. Total ≈ 20.75 h after the rebalance (D45), the folder and bulk work (D46, D48), Clean-up's `listItems` additions (decision 51, L1-07a +0.25 h) and `bulkItems` `remind` inserting its `SendReminder` jobs (L1-07b +0.25 h): account (L1-11) and export (L1-12) moved to Lane 7, and rerank (L1-10, a benchmark mode only) runs in Phase C after C-02, next to the benchmark (C-06b) the Lane 1 owner runs. Before: ≈ 23.25 h.

## Tickets

Each ticket is its own folder under [docs/tickets/](../tickets/README.md): `spec.md` (what and why) and `plan.md` (build steps and proposed tests). The front-matter in each `spec.md` is the source for sizes and dependencies; IDs in the graph above that end in a letter range (for example `L1-08a–c`) were split.

| Ticket | Title | Size | Waits for |
|---|---|---|---|
| [L1-01](../tickets/L1-01-migration-00100-and-shared-item/spec.md) | Migration 00100 and shared item cards | 0.75 h | A-GATE |
| [L1-02](../tickets/L1-02-atomic-quota-reservation/spec.md) | Atomic quota reservation | 1.5 h | L1-01 |
| [L1-03a](../tickets/L1-03a-pkg-ai-gateway-client/spec.md) | `pkg/ai` block: Gateway client and prices | 1.75 h | A-GATE |
| [L1-03b](../tickets/L1-03b-pkg-ai-spend-cap-breaker/spec.md) | `pkg/ai` block: spend cap, kill switch, breaker | 1.0 h | L1-03a |
| [L1-04](../tickets/L1-04-internal-ai-domain-adapter-ports/spec.md) | `internal/service/ai` domain adapter (ports.AI) | 1.0 h | L1-03a, L1-03b, L1-02 |
| [L1-05](../tickets/L1-05-createitem-and-itemsaver-saveurl/spec.md) | createItem and ItemSaver.SaveURL | 2.5 h | L1-01 |
| [L1-06](../tickets/L1-06-uploaditem-multipart/spec.md) | uploadItem (multipart) | 1.25 h | L1-05 |
| [L1-07a](../tickets/L1-07a-item-reads-open-deepen/spec.md) | Item reads, note, delete, open, transcribe, deepen_item | 2.0 h | L1-05 |
| [L1-07b](../tickets/L1-07b-bulk-item-actions/spec.md) | Bulk item actions for Clean-up mode | 1.0 h | L1-07a |
| [L1-08a](../tickets/L1-08a-understand-prompt-and-embedtext/spec.md) | Understand prompt, schema and EmbedText | 0.75 h | A-GATE |
| [L1-08b](../tickets/L1-08b-process-item-worker/spec.md) | Pipeline (process_item) worker | 2.5 h | L1-08a, L1-02, L1-04, L1-05, L1-07a |
| [L1-08c](../tickets/L1-08c-auto-filing-into-folders/spec.md) | Auto-filing into folders | 0.5 h | L1-08b |
| [L1-09](../tickets/L1-09-search-modes-filters-and-related/spec.md) | Search (modes, filters) and Related on `pkg/hybridsearch` | 1.5 h | L1-01, L1-15 |
| [L1-10](../tickets/L1-10-rerank/spec.md) | Rerank | 1.0 h | L1-09, L1-04, C-02 |
| [L1-13](../tickets/L1-13-reembed-worker/spec.md) | Reembed worker | 0.5 h | L1-08a |
| [L1-14](../tickets/L1-14-lane-done-check/spec.md) | Lane done check | 1.0 h | L1-01, L1-02, L1-03a, L1-03b, L1-04, L1-05, L1-06, L1-07a, L1-07b, L1-08a, L1-08b, L1-08c, L1-09, L1-13, L1-15 |
| [L1-15](../tickets/L1-15-pkg-hybridsearch-block/spec.md) | `pkg/hybridsearch` block | 1.25 h | A-GATE |

## Contract changes requested

None open. `MaxAttempts: 6` on `process_item`, `deepen_item` and `fetch_item` was accepted into Phase A.

## Decisions (README)

- **D17** `AI_ENABLED=false`: saves wait as `queued`; `process_item` snoozes 30 min and retries (L1-08a–c).
- **D18** Export: JSON with items, collections and reminders; CSV with items only (now L7-11).
- **D30** Related: always the 3 nearest earlier saves, no similarity threshold (L1-09).

- D34 (added after drafting): `getConfig` (now L7-10) also returns `upgrade_enabled` from `billing.upgrade_enabled` (`BILLING_UPGRADE_ENABLED`, default `true`); add it to L1-11's `TestGetConfig` assertions.
- D31 is the import quota rule in L1-08a–c; D33 (backups) is Phase C only.
