# A-02: Config, logging, fx modes Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Config, logging, fx modes

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/phase-a-foundation.md](../../plans/phase-a-foundation.md) ("Global Constraints" apply to this ticket).

---

### A-02: Config, logging, fx modes

Depends on: A-01 · Blocks: A-04, A-10, A-14 · Parallel with: A-03, A-08 · Size: 45 min

**Files:**
- Create: `server/internal/config/config.go`, `server/internal/config/config.yaml`, `server/internal/config/config_test.go`, `server/cmd/snipple/main.go` (mode switch, logger, fx run/stop like kip's `cmd/api/main.go`), `server/internal/reqctx/reqctx.go`, `server/internal/rest/middleware/obs.go` (request logging middleware), `server/internal/rest/middleware/obs_test.go`, `server/internal/rest/middleware/recover.go`, `server/internal/rest/middleware/recover_test.go`, `server/internal/analytics/{analytics.go,events.go,analytics_test.go}` (PostHog: errors, events, flags), `server/internal/api/v1/health.go`, `server/internal/api/v1/health_test.go`.
- `server/go.mod`: add only what this ticket's code imports (fx, dig, huma, viper, validator, zap, posthog-go, uuid), then `go mod tidy`, so A-01's `go mod tidy -diff` stays clean.

**Interfaces:**
- Produces: `config.New() (*config.Configuration, error)` exactly as kip's (embedded `config.yaml` defaults → `bindEnvs` from each leaf's `env` tag → `v.Unmarshal` → `validator` with the env name as field name), plus `(*Configuration).Check(mode string) error` which runs `validate.StructPartial` on the sections each mode needs and the conditional rules below. Errors are `ErrMissingEnv` / `ErrInvalidEnv` joined, naming variables only.
- Sections (`mapstructure` key · env · default in `config.yaml` · rule). Lanes read config only through this struct; a lane needing a new key asks the integration owner (README "Changing a shared file").

| Key | Env | Default | Rule |
|---|---|---|---|
| `server.port` | `HTTP_PORT` | `8080` | 1-65535 |
| `server.public_url` | `PUBLIC_URL` | — | required (api, worker); `url`; no trailing slash; hosted value `https://<api-host>` (architecture decisions 43, 58, 63), never hard-coded |
| `server.web_app_url` | `WEB_APP_URL` | — | defaults to `public_url` when empty; hosted value `https://<web-host>/app` (a base path is allowed: CORS uses its origin, return URLs append to it; decision 63) |
| `server.rate_limit_items_per_minute` | `RATE_LIMIT_ITEMS_PER_MINUTE` | `30` | min=1 |
| `database.url` | `DATABASE_URL` | — | required (api, worker); role `app_rw` |
| `database.migrate_url` | `MIGRATE_DATABASE_URL` | — | required (migrate) |
| `database.app_rw_password` | `APP_RW_PASSWORD` | — | required (migrate) |
| `supabase.url` | `SUPABASE_URL` | — | required (api, worker); `url` |
| `supabase.anon_key` | `SUPABASE_ANON_KEY` | — | required (api); public value, served by `getConfig` |
| `supabase.secret_key` | `SUPABASE_SECRET_KEY` | — | required (api); admin API for account deletion |
| `media.dir` | `MEDIA_DIR` | `/media` | |
| `fetcher.url` | `FETCHER_URL` | `http://fetcher:8081` | `url` |
| `fetcher.port` | `FETCHER_PORT` | `8081` | |
| `fetcher.egress_proxy_url` | `EGRESS_PROXY_URL` | `http://egress-proxy:4750` | |
| `ai.enabled` | `AI_ENABLED` | `true` | |
| `ai.gateway_base_url` | `AI_GATEWAY_BASE_URL` | `https://ai-gateway.vercel.sh` | |
| `ai.gateway_api_key` | `AI_GATEWAY_API_KEY` | — | required (api, worker) when `ai.enabled` |
| `ai.daily_budget_usd` | `AI_DAILY_BUDGET_USD` | `5` | gt=0 |
| `ai.models.understand` / `ask` / `rerank` | `MODEL_UNDERSTAND` / `MODEL_ASK` / `MODEL_RERANK` | `claude-haiku-5-5` / `claude-sonnet-5-5` / `claude-haiku-5-5` (decision 17; Gateway id prefix, if any, from S1) | |
| `ai.models.embed` / `transcribe` | `MODEL_EMBED` / `MODEL_TRANSCRIBE` | `voyage/voyage-4` / `openai/gpt-transcribe` (architecture "AI"; S1 confirms) | |
| `search.default_mode` | `DEFAULT_SEARCH_MODE` | `hybrid` | oneof keyword embedding hybrid rerank |
| `billing.mode` | `BILLING` | `off` | oneof on off |
| `billing.dodo.api_key` / `webhook_key` / `product_id` | `DODO_PAYMENTS_API_KEY` / `DODO_PAYMENTS_WEBHOOK_KEY` / `DODO_PRODUCT_ID` | — | required (api, worker) when `BILLING=on` |
| `billing.dodo.environment` | `DODO_PAYMENTS_ENVIRONMENT` | `test_mode` | oneof test_mode live_mode |
| `billing.upgrade_enabled` | `BILLING_UPGRADE_ENABLED` | `true` | with `BILLING=on` and `false`, limits apply but checkout is closed ("Paid plan coming soon", user decision D34) |
| `limits.free.saves` / `audio_seconds` / `asks` | `LIMIT_FREE_SAVES` / `LIMIT_FREE_AUDIO_SECONDS` / `LIMIT_FREE_ASKS` | `100` / `3600` / `30` | min=-1 (`-1` = unlimited); placeholders (README P7) |
| `limits.paid.*` | `LIMIT_PAID_SAVES` / `…_AUDIO_SECONDS` / `…_ASKS` | `2000` / `36000` / `500` | |
| (function) | `cfg.PlanLimits(plan string) (saves, audioSeconds, asks int64)` | | `-1` = unlimited; all `-1` when `BILLING=off`. Used by Lane 1's `quota` and Lane 7's `account` (D45), so limits are computed in one place |
| `limits.paid_daily.*` | `LIMIT_PAID_DAILY_SAVES` / `…_AUDIO_SECONDS` / `…_ASKS` | `300` / `7200` / `100` | |
| `telegram.bot_token` / `bot_username` | `TELEGRAM_BOT_TOKEN` / `TELEGRAM_BOT_USERNAME` | — | empty = bot off |
| `telegram.operator_chat_id` | `OPERATOR_TELEGRAM_CHAT_ID` | `0` | 0 = alerts only logged |
| `youtube.api_key` | `YOUTUBE_API_KEY` | — | empty = YouTube metadata via the fetcher |
| `push.mode` | `PUSH` | `off` | oneof on off (self-host stays off: architecture "Push notifications") |
| `push.firebase_project_id` / `service_account_json` | `FIREBASE_PROJECT_ID` / `FIREBASE_SERVICE_ACCOUNT_JSON` | — | required (worker) when `PUSH=on` |
| `admin.password` | `ADMIN_PASSWORD` | — | secret; empty = `/admin/river/` disabled (Phase C's riverui route uses basic auth `admin` + this password, constant-time compare) |
| `posthog.key` / `host` | `POSTHOG_KEY` / `POSTHOG_HOST` | — / `https://eu.i.posthog.com` | empty key = PostHog off (self-host default); the key is the public project key, also served to clients by `getConfig` |
| `posthog.personal_api_key` | `POSTHOG_PERSONAL_API_KEY` | — | secret; enables local flag evaluation; empty = every flag takes its coded default |
| `posthog.environment` | `POSTHOG_ENVIRONMENT` | `development` | tag on every event and exception |
| `android.package_name` | `ANDROID_PACKAGE_NAME` | `com.caygnus.snipple` | served in `assetlinks.json` |
| `android.cert_sha256` | `ANDROID_CERT_SHA256` (full name `SNIPPLE_ANDROID_CERT_SHA256`, as C-04, C-08b and L4A-15 use) | — | comma-separated SHA-256 signing-cert fingerprints (`AA:BB:…`); empty = `/.well-known/assetlinks.json` answers 404 (self-host default) |
| `android.play_url` | `ANDROID_PLAY_URL` (full name `SNIPPLE_ANDROID_PLAY_URL`) | — | `omitempty,url`; the Google Play listing URL, served as `ServerConfig.play_url` by `getConfig` (A-03, L7-10) for the web landing page's Play button (L4B-15); empty = no button |

Every env name in this table is read with the `SNIPPLE_` prefix (architecture "Naming": `SNIPPLE_PUBLIC_URL`, `SNIPPLE_DATABASE_URL`, …); the `env` tags carry the prefix, the table omits it. Errors print the full prefixed name (`SNIPPLE_DATABASE_URL`).

**`Check(mode)` matrix** (required keys per mode; the conditional rules apply only in the modes listed):

| Mode | Required |
|---|---|
| `api` | `server.public_url`, `database.url`, `supabase.url`, `supabase.anon_key`, `supabase.secret_key`; `ai.gateway_api_key` when `ai.enabled`; the three Dodo keys when `BILLING=on` |
| `worker` | `server.public_url`, `database.url`, `supabase.url`; `ai.gateway_api_key` when `ai.enabled`; the three Dodo keys when `BILLING=on`; `push.firebase_project_id` and `push.service_account_json` when `PUSH=on` |
| `migrate` | `database.migrate_url`, `database.app_rw_password` |
| `fetcher` | nothing (no DB, no secrets) |
| `openapi` | nothing (`snipple openapi` runs with no env set) |

Format rules (`url`, `oneof`, `min`, ranges) apply in every mode to keys that are set.

- Helper methods: `BillingEnabled() bool`, `PushEnabled() bool`, `WebAppURL() string`.
- Modes: `snipple api | worker | fetcher | migrate | openapi`. Stop timeout 10 s except worker mode (115 s, see A-07). `main` builds the zap production logger (stdout), calls `run(mode, logger)`, which builds `fx.New(fx.NopLogger, fx.Supply(logger), <mode options>, fx.StopTimeout(10*time.Second))`, starts, waits for a signal, stops; errors via `dig.RootCause` (kip `main.go`). Mode options are assembled in A-07.
- `internal/reqctx` (shared; its own package so `internal/auth` can fill it without importing `internal/app`, which imports `auth`): `type Info struct{ RequestID, UserID string }`; `reqctx.With(ctx, requestID string) (context.Context, *Info)`; `reqctx.From(ctx) *Info` (nil when absent). The value is a pointer, so a middleware deeper in the chain (A-06's `auth.HumaMiddleware`, which adds its own values with `huma.WithValue`) writes `UserID` into the same struct `RequestLog` reads after `next` returns.
- `middleware.RequestLog(logger *zap.Logger) func(http.Handler) http.Handler`: takes `X-Request-ID` or generates one (16 random bytes, hex), echoes it, calls `reqctx.With`, logs once at the end `http_request` with `request_id`, `method`, `route` (`r.Pattern`), `status`, `duration_ms`, `user_id` (the holder's `UserID`; field omitted when empty).
- `middleware.Recover(an *analytics.Client, logger *zap.Logger) func(http.Handler) http.Handler` (`recover.go`; sits inside `RequestLog`): on a panic, logs `panic_recovered` (error) with `request_id` and the stack, calls `an.CaptureError(ctx, err, map[string]string{"request_id": id})`, and writes `500` `{"status":500,"code":"internal_error","message":"internal error"}` (the A-03 error shape, written as literal JSON because `contract` comes later); handlers' 5xx causes reach PostHog through A-03's error override, which calls the same `CaptureError`.
- `internal/analytics` (shared, Phase A): `type UsageOptOut func(ctx context.Context, userID uuid.UUID) (optedOut bool, err error)` (true when `app.users.share_usage_data` is false; this package takes the function, not a pool, because the table comes in A-04 and the pool in A-05; A-07's `app.CoreModule` provides the real one); `analytics.New(cfg *config.Configuration, optOut UsageOptOut, logger *zap.Logger) *analytics.Client` (no-op when `posthog.key` is empty); `Track(ctx, userID uuid.UUID, event string, props map[string]any)` sends only events listed in `analytics.Events` with only that event's allowed property keys (anything else is dropped and logged `analytics_prop_dropped`), skips users for whom `optOut` returns true (answer cached 5 min per user; an `optOut` error skips the event and logs `analytics_optout_failed` with `user_id`), never sends user content (the allowlist is the guard); `CaptureError(ctx, err error, tags map[string]string)` (no user content; user id only as `distinct_id`); `FlagBool(ctx, key string, userID uuid.UUID, def bool) bool` and `FlagString(…, def string) string` (local evaluation; any PostHog error returns `def`); `Close() error` (flushes the PostHog queue). `analytics.Nop() *analytics.Client` returns a client that sends nothing (`Track`/`CaptureError` do nothing, flags return `def`); every method also works on a nil `*Client`, so tests pass `analytics.Nop()` and `zap.NewNop()`. Flags never gate security, billing, quotas or the AI kill switch.
- `analytics.Events` (frozen; lanes emit these, the owner in brackets): `item_saved` {platform, source} [L1], `item_processed` {status, depth, duration_ms} [L1], `search` {mode, result_count, latency_ms} [L1], `quota_refused` {kind} [L1], `import_started` {platform, format} / `import_finished` {platform, count, failed} [L2], `ask` {result_count, fell_back} [L6], `mcp_tool_called` {tool} [L6], `digest_sent` {item_count, channels} / `digest_opened` {} [L6], `reminder_set` {source} [L6, L3 for `/remind`] / `reminder_sent` {channel} [L6], `plan_changed` {from, to} [L7]. Tests: `TestTrackDropsUnknownProps` (a `caption` prop never reaches the fake PostHog server), `TestTrackRespectsOptOut` (a fake `UsageOptOut` returning true for user A, false for user B, and an error for user C: only B's event reaches the fake PostHog server; two `Track` calls for A within 5 min call the fake once), `TestFlagDefaultWhenUnreachable`, `TestOffWhenNoKey`, `TestNopIsSafe` (`analytics.Nop()` and `(*analytics.Client)(nil)`: `Track`, `CaptureError` and `Close` don't panic; `FlagBool(…, true)` returns `true`). Fake PostHog server tests call `Close()` before asserting, so the batch is flushed.
- `v1.Health(api huma.API)`: registers the Huma operation `GET /healthz` (no auth, not under `/v1`) → `200 {"ok":true}` (api); the fetcher serves the same path. Test `TestHealth` (`humatest.New(t)`, no A-03 needed: `GET /healthz` → 200, body field `ok == true`).

- [ ] **Step 1: Failing tests** in `config_test.go`: `TestDefaultsLoad` (only `SNIPPLE_DATABASE_URL`, `SNIPPLE_SUPABASE_*`, `SNIPPLE_PUBLIC_URL`, `SNIPPLE_AI_GATEWAY_API_KEY` set → `Check("api")` nil; `Server.Port == 8080`; `BillingEnabled() == false`; `Limits.Free.Saves == 100`); `TestCheckNamesVariable` (no `SNIPPLE_DATABASE_URL` → `Check("api")` error string contains `SNIPPLE_DATABASE_URL`); `TestOpenAPINeedsNoEnv` (no `SNIPPLE_*` env set → `config.New()` and `Check("openapi")` both nil); `TestMigrateNeedsOwnerURL` (no env → `Check("migrate")` error contains `SNIPPLE_MIGRATE_DATABASE_URL` and `SNIPPLE_APP_RW_PASSWORD`, not `SNIPPLE_DATABASE_URL`); `TestBillingOnRequiresDodo` (`BILLING=on` → error contains `DODO_PAYMENTS_API_KEY`); `TestFetcherNeedsNoDatabase` (`Check("fetcher")` nil with no DB env); `TestErrorsNeverContainValues` (set `DODO_PAYMENTS_ENVIRONMENT=nonsense-secret-123` → error mentions the variable, not `nonsense-secret-123`).
- [ ] **Step 2:** `cd server && go test ./internal/config/` → FAIL.
- [ ] **Step 3:** Implement following kip's `config.go`.
- [ ] **Step 4:** PASS. `server/internal/rest/middleware/obs_test.go` `TestRequestLogFields` (zap `observer` core: one entry `http_request` with `request_id`, `route = "GET /healthz"`, `status = 200`; response header `X-Request-ID` echoed); `TestRequestLogUserFromHolder` (an inner handler does `reqctx.From(r.Context()).UserID = "u-1"` → the entry has `user_id = "u-1"`; without it the entry has no `user_id`). `recover_test.go` `TestRecoverReportsPanic` (`Recover(analytics.New(cfg pointing at a fake PostHog httptest server), logger)` around a handler that panics with `"db password=x"`: response 500 with body `code = "internal_error"` and no `password`; after `Close()` the fake server got one `$exception` event whose properties include `request_id`; the observer has `panic_recovered` with `request_id`). `health_test.go` `TestHealth` (above).

**Done when:** `go test ./internal/config/ ./internal/rest/middleware/ ./internal/api/v1/ ./internal/analytics/` passes.
