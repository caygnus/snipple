# L1-03b: `pkg/ai` block: spend cap, kill switch, breaker Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `pkg/ai` block: spend cap, kill switch, breaker

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-1-server-core.md](../../plans/lane-1-server-core.md) ("Global Constraints" apply to this ticket).

---

### L1-03b: `pkg/ai` block: spend cap, kill switch, breaker

Split from L1-03 (part 2 of 2). Depends on: L1-03a · Blocks: L1-04, L1-14 · Size: 1 h · Features: spend cap, breaker

**Files**
- Create: `server/pkg/ai/{guard.go,guard_test.go}`
- Modify: `server/pkg/ai/client.go` (run the guard before every call)

**Interfaces** (block; no Snipple types, no DB, no logger)
- Consumes from L1-03a: `Config.{Enabled, DailyBudgetUSD, BreakerFailures, BreakerOpen, Now}`, `SpendStore`, `ErrDisabled`, `ErrPermanent`, `UnavailableError{RetryAt, Reason}` (`"spend_cap"` | `"circuit_open"`), the four methods `Complete`, `Understand`, `Embed`, `Transcribe` and their error classes.

- Guard, in this order before every call: `!Enabled` → `ErrDisabled` (no SDK set up, no request); `now < openUntil` → `&UnavailableError{openUntil, "circuit_open"}`; `SpentOn(today) >= DailyBudgetUSD*1e6` → `&UnavailableError{next UTC midnight, "spend_cap"}`. After every call with usage: `spend.Add(today, CostMicros)`.
- Breaker (`sync.Mutex`, one per `Client`): transient error returned by a method → `consecutive++` (counted per method call: a `Complete`/`Understand` call that the SDK retried once is one failure, two requests), when `>= BreakerFailures` → `openUntil = now + BreakerOpen`; success → `consecutive = 0`; permanent errors and refusals leave it unchanged. After `openUntil` passes calls go through; `consecutive` is still at the threshold, so the first transient failure reopens at once and the first success closes. Accepted overshoot of the cap: calls already in flight finish and are counted.

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR) (`httptest.Server` playing the Gateway, in-memory `SpendStore`, `Now` fixed at 2026-12-13T10:00Z):
  - `guard_test.go`: `TestKillSwitch` (`Enabled=false` → all four methods `ErrDisabled`, 0 requests); `TestSpendCapBlocksUntilMidnight` (budget 0.001, spent 1000 → `UnavailableError{2026-12-14T00:00Z, "spend_cap"}`, 0 requests; yesterday's spend ignored); `TestSpendCapCountsOwnCalls` (budget 0.0013: one 8000/1000 Haiku call ok, next `spend_cap`); `TestBreakerOpensAfterFive` (driven through `Embed`, which has no SDK retry; 503s: 5 transient errors, 6th `circuit_open` with `RetryAt = now+3m`, server saw 5 requests; at `now+3m+1s` one call reaches it); `TestBreakerCountsCompleteOnce` (server always 503 on `/v1/messages`; the SDK back-off sleeps (about 1 s per call) are accepted: 5 × `Complete` → 6th `circuit_open`, server saw 10 requests); `TestBreakerIgnoresPermanent` (10 × 400 via `Embed` → never open); `TestBreakerClosesOnSuccess` (via `Embed`: 4 × 503, 200, 4 × 503 → never open).
- [ ] Step 2: `go test ./pkg/ai/` → FAIL. Step 3: implement. Step 4: `go test -race ./pkg/ai/` → PASS; `golangci-lint run ./pkg/ai/...` → no depguard finding.

**Done when:** `cd server && go test -race ./pkg/ai/ -count=1` → `ok`. (`GATE_QUOTA_COMMAND`, which includes this ticket's `SpendCap|Breaker|KillSwitch` tests, is defined once in L1-14.)
