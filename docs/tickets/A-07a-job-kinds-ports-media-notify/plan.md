# A-07a: Job kinds, ports, media and notifications Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Job kinds, ports, media and notifications

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/phase-a-foundation.md](../../plans/phase-a-foundation.md) ("Global Constraints" apply to this ticket).

---

### A-07a: Job kinds, ports, media and notifications

Split from A-07 (part 1 of 2; A-07b is the modules, HTTP and worker wiring and the modes). Depends on: A-03 (`dto.ItemCard`), A-05 (`testdb`, River tables) · Blocks: A-07b, A-14 · Parallel with: A-06, A-09 · Size: 1 h

**Files:**
- Create: `server/pkg/media/{media.go,module.go,README.md,media_test.go}`, `server/pkg/notifications/{notifications.go,README.md}`, `server/pkg/notifications/fcm/module.go` and `server/pkg/notifications/telegram/module.go` (empty `var Module = fx.Module("notifications/fcm")` / `fx.Module("notifications/telegram")`; L6-07 and L3-03a fill them and add READMEs), empty block skeletons (`module.go` with `var Module = fx.Module("<block>")` + `README.md` stating the interface from architecture.md "Blocks and layers") for `server/pkg/{ai,hybridsearch,fetch,mcpgw,payments}`, `server/internal/domain/jobs/{jobs.go,middleware.go,jobs_test.go,middleware_test.go}`, `server/internal/domain/ports/ports.go`, `server/internal/domain/ports/portstest/{fakes.go,fakes_test.go}`.

**`internal/domain/jobs`** (River `JobArgs`; every lane enqueues through these types and never imports another lane's package):

**`internal/domain/jobs`** (River `JobArgs`; every lane enqueues through these types and never imports another lane's package):

| Type | `Kind()` | Fields | Queue / priority | Worker owner |
|---|---|---|---|---|
| `ProcessItem` | `process_item` | `UserID uuid.UUID; ItemID string; Depth string` (`text`/`full`); `Live bool` | `live` p1 when `Live`, else `bulk` p3 (imports, requeues) | Lane 1 |
| `FetchItem` | `fetch_item` | `UserID uuid.UUID; ItemIDs []string` (1, or ≤50 YouTube ids of one user); `Want string` (`metadata`/`media`/`prepare`); `Live bool` | `fetch`; p1 when `Live`, else p3 | Lane 2 |
| `ImportFile` | `import_file` | `UserID uuid.UUID; ImportID string` | `bulk` | Lane 2 |
| `ImportTick` | `import_tick` | none; periodic 30 s | `periodic` | Lane 2 |
| `DeepenItem` | `deepen_item` | `UserID uuid.UUID; ItemID string` | `live` p2 | Lane 1 |
| `Reembed` | `reembed` | `UserID uuid.UUID; ItemIDs []string` (empty = all the user's items) | `bulk` | Lane 1 |
| `MediaSweep` | `media_sweep` | none; periodic 1 h | `periodic` | Lane 2 |
| `TelegramItemReady` | `telegram_item_ready` | `UserID uuid.UUID; ItemID string` | `live` p1 | Lane 3 |
| `OpsAlerts` | `ops_alerts` | none; periodic 5 min | `periodic` | Lane 3 |
| `DigestTick` | `digest_tick` | none; periodic hourly at :00 | `periodic` | Lane 6 |
| `WeeklyDigest` | `weekly_digest` | `UserID uuid.UUID` | `live` p4 | Lane 6 |
| `SendReminder` | `send_reminder` | `UserID uuid.UUID; ReminderID string`; inserted with `ScheduledAt = due_at` | `live` p2 | Lane 6 |
| `MonthlyQuotaReset` | `monthly_quota_reset` | none; periodic daily 00:05 UTC, acts on day 1 | `periodic` | Lane 7 |
| `RequeueOverQuota` | `requeue_over_quota` | `UserID uuid.UUID` | `bulk` | Lane 7 |

- Constants: `jobs.QueueLive = "live"` (MaxWorkers 8), `jobs.QueueBulk = "bulk"` (3), `jobs.QueueFetch = "fetch"` (4), `jobs.QueuePeriodic = "periodic"` (2); `jobs.PriorityLive = 1` (p1), `jobs.PriorityDeepen = 2` (p2: `deepen_item`, `send_reminder`), `jobs.PriorityImport = 3` (p3), `jobs.PriorityDigest = 4` (p4: `weekly_digest`); a row without a priority uses River's default (1). `jobs.AllKinds() []string`.
- Each args type implements `InsertOpts() river.InsertOpts` (queue, priority, `UniqueOpts{ByArgs: true, ByState: []rivertype.JobState{Available, Pending, Running, Retryable, Scheduled}}` (unique only among unfinished jobs: River's default also counts `completed`, which would silently drop a legitimate re-run such as a requeue after `over_quota` or a second upgrade; test `TestUniqueIgnoresCompleted`) for `process_item`, `fetch_item`, `deepen_item`, `reembed`, `requeue_over_quota`, `weekly_digest`; `MaxAttempts` 6 for `process_item`, `deepen_item` and `fetch_item`, 5 for `send_reminder`, `weekly_digest` and `telegram_item_ready`, River's default elsewhere, so a stuck item reaches `failed` within hours, not weeks). Test `TestUniqueIgnoresCompleted` (`testdb` pool, insert-only `river.NewClient(riverpgxv5.New(env.Pool), &river.Config{Schema: "river"})`: insert `ProcessItem{…}` → inserted; as owner `update river.river_job set state = 'completed', finalized_at = now()`; insert the same args → `UniqueSkippedAsDuplicate == false`; insert again while that one is `available` → `true`).
- `jobs.LoggingMiddleware(an *analytics.Client, logger *zap.Logger) rivertype.WorkerMiddleware` (`middleware.go`): logs `job_started` / `job_finished` with `job_kind`, `job_id`, `attempt`, `duration_ms`, `user_id` (when the args have a `UserID` field; read by decoding `EncodedArgs` into `struct{ UserID uuid.UUID `json:"user_id"` }`), `outcome` (`ok`, `snoozed`, `error`, `cancelled`); errors and recovered panics (re-raised after reporting) go to `an.CaptureError` tagged `job_id` and `job_kind`. Test `TestLoggingMiddlewareFields` (zap observer, `analytics.Nop()`: a job whose work func returns nil → `job_finished` with `job_kind`, `user_id`, `outcome = "ok"`; one returning an error → `outcome = "error"`).
- `telegram_item_ready`, `digest_tick`, `weekly_digest`, `requeue_over_quota`, `ops_alerts` are additions to the architecture's job list (README P5).

**`pkg/media`** (block, complete in Phase A): `media.New(dir string) *media.Store`; `Put(ctx, key string, r io.Reader, maxBytes int64) (n int64, err error)` (writes `<dir>/<key>` atomically via a temp file + rename, refuses keys with `..` or a leading `/`, `ErrTooLarge` past `maxBytes`); `Open(key) (*os.File, error)`; `Path(key) (string, error)` (for ffmpeg and the fetcher, which need a file path); `Delete(prefix string) error` (removes a key or a key prefix such as `items/<id>/`); `Sweep(olderThan time.Duration, prefix string) (removed int, err error)`. `type Config struct{ Dir string }`; `var Module = fx.Module("media", fx.Provide(func(c Config) *Store { return New(c.Dir) }))` (A-07b's `app.ConfigModule` provides `media.Config` from `media.dir`; the block never reads Snipple config). Keys follow the "Media volume" layout in the overview. Tests on `t.TempDir()`: `TestPutRejectsTraversal`, `TestPutTooLarge`, `TestSweepOlderThan`.

**`pkg/notifications`** (block; interface only in Phase A): `type Recipient struct{ Channel string; Address string }` (`Channel` `fcm` or `telegram`; `Address` an FCM token or a chat id); `type Message struct{ Title, Body string; Data map[string]string; AndroidChannel string; ID string }`; `type Outcome string` (`delivered`, `gone`, `failed`); `type Sender interface{ Send(ctx context.Context, to Recipient, m Message) (Outcome, error) }`. Lane 6 implements `pkg/notifications/fcm`, Lane 3 `pkg/notifications/telegram`, each in the empty module this ticket creates, with tests against `httptest`. Rule for every block module: provide the concrete type (`*fcm.Sender`, `*telegram.Sender`), never the shared interface, so two blocks can't both provide `notifications.Sender` and crash fx; domain code that wants the interface asks for the concrete type and stores it as `notifications.Sender`.

**`internal/domain/ports`** (implemented by the named lane; fakes in `portstest` for other lanes' tests):

**`internal/domain/ports`** (implemented by the named lane; fakes in `portstest` for other lanes' tests):

```go
type QuotaKind string // "saves" | "audio_seconds" | "ai_tokens" | "asks"

type Quota interface { // Lane 1 (quota)
    Reserve(ctx context.Context, userID uuid.UUID, kind QuotaKind, n int64) (ok bool, err error)
    Record(ctx context.Context, userID uuid.UUID, kind QuotaKind, n int64) error // no limit check
}

type CompleteRequest struct {
    Model, System, Prompt string
    Images     [][]byte       // JPEG/PNG/WebP bytes, ≤3
    JSONSchema map[string]any // nil = plain text
    MaxTokens  int
    UserID     uuid.UUID      // for ai_tokens usage; uuid.Nil = not billed to a user
    Purpose    string         // "understand" | "rerank" | "ask", for logs and spend
}
type CompleteResponse struct { Text string; JSON json.RawMessage; Refused bool; InputTokens, OutputTokens int64 }
type Transcript struct { Text, Language string; Seconds int }
type EmbedKind string // "document" | "query"

type AI interface { // Lane 1 (ai)
    Complete(ctx context.Context, r CompleteRequest) (CompleteResponse, error)
    Embed(ctx context.Context, texts []string, kind EmbedKind) ([][]float32, error) // 1024 dims, unit length
    Transcribe(ctx context.Context, audioPath string, userID uuid.UUID) (Transcript, error)
}
var ErrAIDisabled = errors.New("ai disabled")                       // AI_ENABLED=false
type AIUnavailableError struct{ RetryAt time.Time; Reason string } // spend cap or open circuit: snooze until RetryAt
var ErrAIPermanent = errors.New("ai permanent failure")             // wrapped with the reason: invalid output, unsupported audio (a refusal is CompleteResponse.Refused with a nil error)

type SearchParams struct {
    Query string; Mode string; Limit int
    Platforms []string; Author, Tag string; CollectionID *string; From, To *time.Time
}
type SearchResult struct { Items []dto.ItemCard; Scores []float64; ModeUsed string; FellBackToKeyword bool }
type Searcher interface { // Lane 1 (search)
    Search(ctx context.Context, userID uuid.UUID, p SearchParams) (SearchResult, error)
    // Related: up to n nearest items saved before itemID (exact cosine); empty when itemID has no embedding yet.
    Related(ctx context.Context, userID uuid.UUID, itemID string, n int) ([]dto.ItemCard, error)
}

type SaveRequest struct { // CreateItemRequest's fields (A-03), plus Note for callers that build no SavedPost note (Telegram)
    Post         sources.SavedPost
    Source       string     // app | extension | telegram
    ThumbnailURL string
    Note         string     // non-empty wins over Post.Note (A-04 mapping)
    CollectionID *string // optional: file the item into this folder
}
type SaveResult struct { ItemID string; Duplicate, Requeued bool; Status, Title string }
type ItemSaver interface { // Lane 1 (items); same path as POST /v1/items
    SaveURL(ctx context.Context, userID uuid.UUID, r SaveRequest) (SaveResult, error)
}

type BillingAccount interface { // Lane 7; no-op when BILLING=off
    CancelSubscription(ctx context.Context, userID uuid.UUID) error // account deletion; idempotent
}

type TelegramSender interface { // Lane 3; (false, nil) when the user has no linked chat or the bot is off
    SendToUser(ctx context.Context, userID uuid.UUID, text string) (sent bool, err error)
}
```

- `portstest` (one shape for every fake: exported `Calls` recorded in order, scripted results and errors as exported fields set before use; a `sync.Mutex` makes each fake safe across goroutines; read `Calls` after the code under test returns):
  - `FakeSaver{Calls []SaveCall; ErrFor map[string]error; PanicOn string; Result ports.SaveResult}` with `SaveCall{UserID uuid.UUID; Req ports.SaveRequest}`: `ErrFor` is keyed by `Req.Post.URL`; `PanicOn` is a URL whose call panics (to test recover paths); otherwise returns `Result`, or when `Result.ItemID` is empty, `SaveResult{ItemID: types.GenerateUIDWithPrefix(types.PrefixItem), Status: "queued"}`.
  - `FakeSearcher{Calls []SearchCall; Results []ports.SearchResult; Err error; RelatedCalls []RelatedCall; Related []dto.ItemCard}` with `SearchCall{UserID uuid.UUID; Params ports.SearchParams}`, `RelatedCall{UserID uuid.UUID; ItemID string; N int}`: call i returns `Results[i]` (the last one repeats; zero value when empty) or `Err`; `Related` returns at most `N` of `Related`.
  - `FakeAI{CompleteCalls []ports.CompleteRequest; Responses []ports.CompleteResponse; CompleteErr error; EmbedCalls [][]string; EmbedErr error; Transcript ports.Transcript; TranscribeCalls []string; TranscribeErr error}`: `Complete` returns `Responses[i]` (last repeats) or `CompleteErr`; `Embed` is deterministic (SHA-256 of each text expanded to 1024 floats, normalised to unit length) unless `EmbedErr`; `Transcribe` records the path and returns `Transcript` or `TranscribeErr`.
  - `FakeQuota{Calls []QuotaCall; Refuse map[ports.QuotaKind]bool; Err error}` with `QuotaCall{UserID uuid.UUID; Kind ports.QuotaKind; N int64; Record bool}`: `Reserve` returns `!Refuse[kind]` or `Err`; `Record` never refuses.
  - `FakeBilling{Calls []uuid.UUID; Err error}`.
  - `FakeTelegram{Calls []TelegramCall; NotLinked map[uuid.UUID]bool; Err error}` with `TelegramCall{UserID uuid.UUID; Text string}`: returns `(false, nil)` for a `NotLinked` user (still recorded), else `(true, Err)`.
  - Tests (`fakes_test.go`): `TestFakeEmbedDeterministicUnitLength` (same text → same vector; length 1024; norm 1 ± 1e-6); `TestFakeSaverScripted` (`ErrFor["https://a.example/x"]` returned for that URL only; `PanicOn` panics; two calls recorded in order); `TestFakeSearcherScripted` (`Results` returned in call order, last repeats; `Calls[0].Params.Limit` recorded).

- [ ] **Step 1: Failing tests:** `jobs_test.go` `TestWorkerKindsListed` (`len(jobs.AllKinds()) == 14`, no duplicates), `TestUniqueIgnoresCompleted`; `middleware_test.go` `TestLoggingMiddlewareFields`; `media_test.go` (three tests above); `fakes_test.go` (three tests above).
- [ ] **Step 2:** `cd server && go test ./internal/domain/jobs/ ./internal/domain/ports/... ./pkg/media/ -count=1` → FAIL. **Step 3:** Implement. **Step 4:** PASS; `go build ./...` (the empty modules compile).

**Done when:** `cd server && go build ./... && go test ./internal/domain/jobs/ ./internal/domain/ports/... ./pkg/media/ -count=1` passes.
