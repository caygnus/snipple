# L1-04: `internal/service/ai` domain adapter (ports.AI) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `internal/service/ai` domain adapter (ports.AI)

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-1-server-core.md](../../plans/lane-1-server-core.md) ("Global Constraints" apply to this ticket).

---

### L1-04: `internal/service/ai` domain adapter (ports.AI)

Depends on: L1-03a, L1-03b, L1-02 · Blocks: L1-08b, L1-10, L1-14 · Parallel with: L1-05, L1-09 · Size: 1 h · Features: spend cap, usage

**Files**
- Create: `server/internal/service/ai/adapter.go`, `server/internal/service/ai/spend.go`, `server/internal/service/ai/adapter_test.go`
- Modify: `server/internal/app/services.go`, `server/internal/repository/postgres/ai/queries.sql`

**Interfaces**
- Produces: `ai.NewClient(c *aigw.Client, cfg *config.Configuration, q ports.Quota, logger *zap.Logger) *ai.Client` (frozen name; `fx.As(new(ports.AI))`; `aigw` = import alias for `pkg/ai`); `newGatewayConfig(cfg *config.Configuration) aigw.Config` and `newSpendStore(pool *pgxpool.Pool) aigw.SpendStore` provided in the module for `pkg/ai.Module`.
- `SpendStore` on `app.ai_spend` via `db.WithSystem`: `SpentOn` = `select usd_micros … where day = @day` (0 when absent); `Add` = `insert into app.ai_spend (day, usd_micros) values (@day, @micros) on conflict (day) do update set usd_micros = ai_spend.usd_micros + excluded.usd_micros`.
- `Complete(r ports.CompleteRequest)`: `Understand` when `Images` or `JSONSchema` are set for `Purpose == "understand"`, else `Complete`; effort `low` for `understand` and `rerank`, model default otherwise; model from the request. `Embed` uses `MODEL_EMBED`, `input_type` = the `EmbedKind`. `Transcribe` reads `audioPath` (the pipeline gets it from `media.Store.Path`), media type `audio/mp4`, model `MODEL_TRANSCRIBE`.
- After each call: when `UserID != uuid.Nil`, `Quota.Record(user, ai_tokens, in+out)`; log `ai_call` with `model`, `purpose`, `input_tokens`, `output_tokens`, `seconds`, `cost_usd_micros`, `duration_ms`, `outcome` (`ok|refused|transient|permanent|unavailable|disabled`); `ai_price_unknown` (error) for `unpriced:` models.
- Error mapping: `aigw.ErrDisabled` → `ports.ErrAIDisabled`; `*aigw.UnavailableError` → `&ports.AIUnavailableError{RetryAt, Reason}` and, once per `RetryAt` value, `ai_spend_cap_reached` (error) or `ai_circuit_open` (warn); `aigw.ErrPermanent` → wrapped `ports.ErrAIPermanent`; others unchanged.

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR) (`testdb` + `httptest` Gateway): `TestSpendStoreAccumulates` (two `Add`s on one day sum; another day separate); `TestRecordsUserTokens` (`UserID = A` → A's `usage.ai_tokens = 9000`; `uuid.Nil` → no usage row); `TestErrorMapping` (each block error → its port error, `errors.As` works for `*ports.AIUnavailableError`); `TestAICallLogged` (zap observer: one `ai_call` with `cost_usd_micros = 1300`, no prompt text in any field); `TestIsolationAITokens` (A's call leaves B's usage absent).
- [ ] Step 2: FAIL. Step 3: implement; the Phase A stub now returns the adapter; `TestModesResolve` green with `pkg/ai.Module` + `internal/service/ai.Module`. Step 4: PASS.

**Done when:** `cd server && go test ./internal/service/ai/ -count=1 && go test ./cmd/snipple/ -run TestModesResolve` → `ok`.
