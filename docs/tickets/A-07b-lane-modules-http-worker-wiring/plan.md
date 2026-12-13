# A-07b: Lane modules, HTTP and worker wiring, modes Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Lane modules, HTTP and worker wiring, modes

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/phase-a-foundation.md](../../plans/phase-a-foundation.md) ("Global Constraints" apply to this ticket).

---

### A-07b: Lane modules, HTTP and worker wiring, modes

Split from A-07 (part 2 of 2; A-07a is jobs, ports, fakes, media and notify). Depends on: A-06, A-07a · Blocks: A-10, A-14 · Parallel with: A-09 · Size: 1.25 h

**Files:**
- Create: `server/internal/app/modules.go` (ConfigModule, CoreModule, HTTPModule, WorkerModule, fx group types), `server/internal/rest/middleware/cors.go`, `server/internal/app/optout.go` (`NewUsageOptOut`), `server/internal/app/modules_test.go` (`TestUsageOptOutReadsSetting`, `TestCORSExtensionOnly`, `TestWebFallback`), `server/internal/webui/{webui.go,dist/index.html,webui_test.go}`, `server/cmd/snipple/modes.go`, `server/cmd/snipple/modes_test.go`, and for each lane package a `module.go` skeleton (list below), plus `server/internal/service/fetcher/server_module.go`.
- Modify: `server/cmd/snipple/main.go` (`run(mode, logger)` takes the options from `modes.go`; worker mode uses `fx.StopTimeout(115*time.Second)`).

**fx groups and modules (`internal/app/modules.go`):**
- Group types: `contract.Handlers` in group `"handlers"` (a lane's partial set of operations); `app.Route{Pattern string; Handler http.Handler}` in group `"routes"`; `app.WorkerReg func(*river.Workers)` in group `"workers"`; `[]*river.PeriodicJob` in group `"periodic,flatten"` (every producer, even with one job, provides a slice: `fx.Provide(fx.Annotate(func(…) []*river.PeriodicJob {…}, fx.ResultTags(`group:"periodic,flatten"`)))`; a single `*river.PeriodicJob` or a group without `flatten` would be silently ignored); `app.Background` (`interface{ Start(context.Context) error; Stop(context.Context) error }`) in group `"background"`.
- `app.ConfigModule(mode string) fx.Option`: provides `*config.Configuration` (via `config.New` then `Check(mode)`; an error fails `fx.New`), `sources.Config{YouTubeAPIKey: cfg.YouTube.APIKey}` and `media.Config{Dir: cfg.Media.Dir}`. These two block configs live here because the fetcher mode (no `CoreModule`) needs them too; any other block's `Config` is provided by the domain module that owns the block (for example Lane 2's `fetcher.ServerModule` provides `fetch.Config`), never by `internal/app`.
- `app.CoreModule`: provides `*pgxpool.Pool` (`db.Open(cfg.Database.URL)`, closed on stop), `authjwt.Config` (`auth.JWTConfig`, so `authjwt.Module` builds the `*authjwt.Verifier` that Lane 6's `mcpgw` takes), `*auth.Verifier`, `analytics.UsageOptOut` (A-02's `type UsageOptOut func(ctx context.Context, userID uuid.UUID) (optedOut bool, err error)`) from `app.NewUsageOptOut(pool *pgxpool.Pool) analytics.UsageOptOut`, which runs `select not share_usage_data from app.users where id = $1` inside `db.WithUser(ctx, pool, userID, …)` (no row → `false, nil`), and `*analytics.Client` from `analytics.New(cfg, optOut, logger)` (`Close()` on stop). Test `TestUsageOptOutReadsSetting` (`internal/app`, `testdb`: a new user → `false`; after the owner pool sets `share_usage_data = false` → `true`; another user's setting never changes the answer).
- `app.HTTPModule` (api mode): `*http.ServeMux`, `contract.NewAPI(mux, an, logger)`, `auth.HumaMiddleware`, `contract.Merge` of group `"handlers"` → `contract.Register`, every `"routes"` entry on the mux, `v1.Health(api)`, a `/v1/` catch-all on the mux that answers any method on an unregistered `/v1/…` path with `404`, `Content-Type: application/json`, body `{"status":404,"code":"not_found","message":"not found"}` (the `contract.APIError` shape), the handler chain `middleware.RequestLog(logger)(middleware.Recover(an, logger)(cors(mux)))`, a CORS middleware for `/v1/*` that allows only `chrome-extension://*` and `moz-extension://*` origins (methods GET, POST, PATCH, DELETE; headers `Authorization`, `Content-Type`; no credentials; user decision D27: the extension needs no host permissions), test `TestCORSExtensionOnly` (an extension origin gets `Access-Control-Allow-Origin`, `https://evil.example` does not), an insert-only `*river.Client[pgx.Tx]` (`river.Config{Schema: "river"}`, no queues), and the HTTP server lifecycle from kip's `serve` (`ReadHeaderTimeout` 5 s, `ReadTimeout` 60 s for uploads, `WriteTimeout` 60 s, `IdleTimeout` 60 s; no global `MaxBytesHandler`: Huma's per-operation `MaxBodyBytes` caps bodies).
- `app.WorkerModule` (worker mode): a full `*river.Client[pgx.Tx]` with the four queues (graceful stop, architecture decision 39: on stop it calls `client.Stop` with a 110 s context so running jobs finish, then `StopAndCancel`; worker mode runs with `fx.StopTimeout(115*time.Second)`, under Kamal's `stop_wait_time: 120`; River's stuck-job rescue picks up anything cut off; periodic jobs run only on River's elected leader), `river.NewWorkers()` filled from group `"workers"`, periodic jobs from `"periodic"`, `jobs.LoggingMiddleware(an, logger)`; starts/stops River and every `"background"` entry with the fx lifecycle.

**Web bundle (architecture decision 39):** `internal/webui` (Phase A): `//go:embed all:dist` of the SvelteKit build, served by `app.HTTPModule` as the mux's catch-all `GET /` with `try {path}`, `{path}.html`, then `index.html` (so prerendered `/privacy` and `/delete-account` work), long cache headers for `/_app/immutable/*`, no-cache for HTML. `dist/` holds a placeholder `index.html` in git; the server Dockerfile builds `apps/web` with bun and copies `apps/web/build/` into `internal/webui/dist/` before `go build`. API, MCP, public-page and icon routes are registered first and win. Files: `server/internal/webui/{webui.go,dist/index.html,webui_test.go}`; `webui.Handler() http.Handler`. In Phase A the image copies A-01's placeholder `apps/web` build over `dist/` (A-10); L4B-02 makes it the SvelteKit build. Tests: `webui_test.go` `TestServesPrerenderedAndIndex` (`/` → `index.html`, `Cache-Control: no-cache`); `internal/app` `TestWebFallback` (on the HTTPModule mux: `GET /settings` → 200 `text/html`; `GET /v1/nope` and `POST /v1/nope` → 404 JSON with `code = "not_found"`, not HTML).

**Lane module skeletons** (Phase A writes each `internal/<pkg>/module.go`; the `Module` variable name and the port constructors are frozen, lanes fill bodies and add provides):

| Package | Lane | `var Module = fx.Module(...)` provides in Phase A |
|---|---|---|
| `ai` | 1 | `fx.Annotate(ai.NewClient, fx.As(new(ports.AI)))` returning a stub (`ErrAIDisabled`) |
| `quota` | 1 | `fx.Annotate(quota.New, fx.As(new(ports.Quota)))` stub (always ok) |
| `search` | 1 | `fx.Annotate(search.NewSearcher, fx.As(new(ports.Searcher)))` stub (empty) |
| `items` | 1 | `fx.Annotate(items.NewSaver, fx.As(new(ports.ItemSaver)))` stub (error) |
| `pipeline` | 1 | nothing |
| `export`, `account` | 7 (moved from Lane 1, D45) | nothing |
| `fetcher` | 2 | `fetcher.Module` (worker side) nothing; `fetcher.ServerModule` (fetcher mode, in `internal/service/fetcher/server_module.go`) the internal HTTP server on `:FETCHER_PORT` with only `/healthz` |
| `imports` | 2 | nothing |
| `telegram` | 3 | `fx.Annotate(telegram.NewSender, fx.As(new(ports.TelegramSender)))` stub (false, nil) |
| `ops` | 3 | nothing |
| `mcp`, `ask`, `resurface`, `collections`, `public` | 6 | nothing |
| `billing` | 7 | `fx.Annotate(billing.NewAccount, fx.As(new(ports.BillingAccount)))` stub (nil) |

A lane adds to its own module: `fx.Provide(fx.Annotate(newHandlers, fx.ResultTags(`group:"handlers"`)))`, routes, worker registrations, periodic jobs, background services. It never edits another module or `cmd/snipple`.

**Modes (`cmd/snipple/modes.go`):**
- `api` (`apiOptions()`): `app.ConfigModule("api")`, `app.CoreModule`, `app.HTTPModule`, every block module (`authjwt.Module`, `builtin.Module` (A-08's `pkg/sources/builtin`), `media.Module`, `ai.Module`, `hybridsearch.Module`, `fetch.Module`, `mcpgw.Module`, `fcm.Module`, `telegram.Module` (the empty `pkg/notify/{fcm,telegram}` modules from A-07a), `payments.Module`) and every domain module.
- `worker` (`workerOptions()`): `app.ConfigModule("worker")`, `app.CoreModule`, `app.WorkerModule`, the same block and domain modules.
- `fetcher` (`fetcherOptions()`): `app.ConfigModule("fetcher")`, `media.Module`, `builtin.Module` and `fetcher.ServerModule` (Lane 2's service built on `pkg/fetch`) only: no DB, no secrets.
- `migrate`: no fx graph; `main` calls A-04's `runMigrate(logger)`.
- `openapi`: no fx graph; builds the Huma API with empty handlers (A-03).
- Every module named above exists at A-07b (lane packages from the table, blocks from A-07a and A-08), so `modes.go` compiles in Phase A and lanes never edit it.

- [ ] **Step 1: Failing tests:** `modes_test.go` `TestModesResolve` (`fx.ValidateApp(apiOptions()...)`, same for `workerOptions()` and `fetcherOptions()` → nil, with the env below set; this test is the lanes' guard against broken provides); `TestAPIStartsAndServes501` (start the api graph against local Supabase on a free port; `GET /v1/items` without a token → 401; with a `testdb` user's token → 501; `GET /healthz` → 200); `TestWorkerPeriodicKinds` (first line `if os.Getenv("SNIPPLE_ALL_LANES") != "1" { t.Skip("needs every lane merged: C-01 and C-02 run it with SNIPPLE_ALL_LANES=1") }`; then the worker graph's periodic jobs cover exactly `import_tick`, `media_sweep`, `ops_alerts`, `digest_tick`, `monthly_quota_reset`, so a lane that provides its periodic job in the wrong shape is caught at C-01); `internal/app` `TestUsageOptOutReadsSetting`, `TestCORSExtensionOnly`, `TestWebFallback` (above).
  - Env for the graph tests (`t.Setenv`, values from `testdb.New(t)`): `SNIPPLE_PUBLIC_URL=http://127.0.0.1:<port>`, `SNIPPLE_HTTP_PORT=<port>` (a free port from `net.Listen("tcp", "127.0.0.1:0")`, closed before start), `SNIPPLE_DATABASE_URL=` `testdb.AppRWURL` (`app_rw_local`), `SNIPPLE_SUPABASE_URL=Env.SupabaseURL`, `SNIPPLE_SUPABASE_ANON_KEY=Env.AnonKey`, `SNIPPLE_SUPABASE_SECRET_KEY=Env.ServiceKey`, `SNIPPLE_AI_GATEWAY_API_KEY=test-unused`, `SNIPPLE_MEDIA_DIR=t.TempDir()`. `TestModesResolve` needs no running database (`ValidateApp` builds no values) but sets the same env.

- [ ] **Step 2:** FAIL. **Step 3:** Implement. **Step 4:** PASS.

**Done when:** `cd server && go build ./... && go test ./cmd/... ./internal/app/ ./internal/webui/ -count=1` passes with local Supabase running (`TestWorkerPeriodicKinds` reports SKIP; C-01 and C-02 run it with `SNIPPLE_ALL_LANES=1`).
