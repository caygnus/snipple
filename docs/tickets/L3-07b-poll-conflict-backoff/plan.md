# L3-07b: Poller backoff on 409 Conflict Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Poller backoff on 409 Conflict

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-3-telegram-legacy.md](../../plans/lane-3-telegram-legacy.md) ("Global Constraints" apply to this ticket).

---

### L3-07b: Poller backoff on 409 Conflict (split from L3-07)

Depends on: L3-07a · Blocks: L3-10 · Parallel with: L3-06, L3-08, L3-09 · Size: 1 h · Features: F01

**Files**
- Modify `server/internal/service/telegram/poller.go`, `server/internal/service/telegram/poller_test.go` (created in L3-07a).

**Interfaces** (consumes the poller, `newPollerWithURL` and `onError` from L3-07a)
- **409 Conflict** (another poller is active, normally the old worker during a Kamal deploy):
  - `const pollTimeout = time.Minute`, the library's default poll timeout (it asks Telegram for a long poll a little shorter than this).
  - `type conflictClient struct { inner *http.Client; base, cap time.Duration; mu sync.Mutex; delay time.Duration; waits []time.Duration; conflict atomic.Bool }` with `Do(req *http.Request) (*http.Response, error)`.
  - `newConflictClient() *conflictClient` returns `&conflictClient{inner: &http.Client{Timeout: pollTimeout + 5*time.Second}, base: 5*time.Second, cap: 60*time.Second}`.
  - The poller gets field `cc *conflictClient`; `newPollerWithURL` sets `cc: newConflictClient()`, and `Start` adds `bot.WithHTTPClient(pollTimeout, p.cc)` to the `bot.New` options. Tests overwrite `p.cc.base` and `p.cc.cap` before `Start`.
  - `Do` acts only on `getUpdates` (`strings.HasSuffix(req.URL.Path, "/getUpdates")`). Every other request (`sendMessage`, …) goes straight to `inner.Do` with no wait and no state change.
  - When a `getUpdates` response is 409, the wrapper sets an atomic `conflict` flag and raises its delay: 5 s, doubling, up to a 60 s cap, each with ±20 % jitter from `math/rand/v2`.
  - Delay steps: the first 409 sets `delay = base`, each further 409 sets `delay = min(2*delay, cap)`; the jittered value `delay * (0.8 + 0.4*rand.Float64())` is what is waited and appended to `waits`.
  - Before the next `getUpdates` it waits that delay in a `select` on the timer and `req.Context().Done()`; a cancelled context returns `req.Context().Err()` without sending.
  - Any non-409 `getUpdates` response resets `delay` to 0 and clears the flag.
  - Test fields: `base`, `cap`, and the `waits []time.Duration` recorder (read under `mu`).
  - The library's own ≤5 s backoff runs on top of this; that's harmless.
- `onError(err)`: when the wrapper's `conflict` flag is set, log `telegram_poll_conflict` at `warn` with `wait_ms`, and no `CaptureError`. An overlap during a deploy is expected, not a failure. Otherwise keep L3-07a's `telegram_poll_failed` path.

- [ ] **Step 1: proposed tests** (written only when asked, each justified in the PR) (`telegramtest` from L3-03a; set-up as in L3-07a):
  - `TestPollConflictBacksOffQuietly`: `FailNext("getUpdates", 409, "Conflict: terminated by other getUpdates request", 0)` three times, then one queued update; the test sets `p.cc.base = 10*time.Millisecond` and `p.cc.cap = 60*time.Millisecond` before `Start`.
    - The update's reply arrives.
    - The recorded `waits` are 3 values, each within ±20 % of 10, 20 and 40 ms.
    - There are 3 `telegram_poll_conflict` warn entries, 0 `error`-level entries, and `recTracker.Errors` is empty.
    - Pin the production defaults in the same test: `newConflictClient().base == 5*time.Second` and `.cap == 60*time.Second`.
- [ ] **Step 2:** `go test ./internal/service/telegram/ -run 'PollConflict' -count=1` → FAIL.
- [ ] **Step 3:** Implement. **Step 4:** PASS, and L3-07a's `go test ./internal/service/telegram/ -run 'Loop|PollRecovers|Stop|ErrorsHandler|NoMessageText|BotOff' -count=1` stays green.

**Done when:** `cd server && go test ./internal/service/telegram/ -run 'PollConflict' -count=1` passes.
