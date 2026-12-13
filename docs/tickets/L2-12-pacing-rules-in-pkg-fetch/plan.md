# L2-12: Pacing: rules in `pkg/fetch`, state in `app.fetch_pacing` Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Pacing: rules in `pkg/fetch`, state in `app.fetch_pacing`

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-2-fetcher-import.md](../../plans/lane-2-fetcher-import.md) ("Global Constraints" apply to this ticket).

---

### L2-12: Pacing: rules in `pkg/fetch`, state in `app.fetch_pacing`
Depends on: L2-07 · Blocks: L2-13a · Parallel with: L2-01…L2-06, L2-08…L2-11 · Size: 1 h · Features: F02

Architecture decision 39 (Kamal) means a redeploy can briefly run two workers. Pacing state therefore lives in Postgres, so two workers never double-hit a platform. The rules stay pure and generic in `pkg/fetch`; the store lives in the domain.

**Files** Create `server/pkg/fetch/{pacing.go,pacing_test.go}`, `server/internal/service/fetcher/{pacing.go,pacing_test.go}`, and add queries to `server/internal/repository/postgres/fetcher/queries.sql`.

**Interfaces:**

```go
// pkg/fetch: pure, no I/O
type Gap   struct{ Min, Max time.Duration; Serial bool } // Serial: one in flight
type State struct{ NextAllowedAt, PausedUntil time.Time; Backoff time.Duration }
func Acquire(s State, g Gap, now time.Time) (next State, wait time.Duration) // wait = max(NextAllowedAt, PausedUntil) − now; wait>0: refused, s unchanged
func Release(s State, g Gap, now time.Time, u float64) State                // u ∈ [0,1): NextAllowedAt = now + Min + u·(Max−Min)
func Block(s State, now time.Time) (next State, until time.Time)             // backoff 30m, x2, cap 24h
func OK(s State) State                                                       // Backoff = 0
const InFlightHold = 200 * time.Second // Serial acquire reserves now+InFlightHold+Max, so a crashed fetch frees itself

// internal/service/fetcher: the store over app.fetch_pacing (WithSystem)
type Pacing struct{ pool *pgxpool.Pool; now func() time.Time; live sync.Map /* key → liveWaitUntil time.Time */ }
func NewPacing(pool *pgxpool.Pool) *Pacing // now = time.Now; Release gets u from math/rand/v2's rand.Float64 (goroutine-safe), so Pacing holds no *rand.Rand
func (p *Pacing) Acquire(ctx context.Context, key string, g fetch.Gap, live bool) (release func(ok bool), wait time.Duration, err error)
func (p *Pacing) Block(ctx context.Context, key string) (until time.Time, backoff time.Duration, err error)
func (p *Pacing) Paused(ctx context.Context) (map[string]bool, error) // select platform from app.fetch_pacing where paused_until > now()
```

- **Store.** Each call is one short `db.WithSystem` tx:
  - `insert into app.fetch_pacing (platform) values ($1) on conflict do nothing`.
  - `select next_allowed_at, paused_until, backoff_seconds … where platform = $1 for update`.
  - Apply the pure rule and `update`.
  - The row lock is held only for that transaction, never while fetching.
  - Keys are `<slug>` and `<slug>:meta` in the `platform` column.
  - An unpaced `Gap` (zero) skips the table.
- **Serial.** A serial acquire sets `next_allowed_at = now + InFlightHold + Max`. `release` rewrites it to `now + uniform(Min, Max)`. A fetch cut off by a stop or crash frees the slot after 200 s plus the gap, without a busy flag.
- **Live before import.** A refused live call stores `liveWaitUntil = now + wait` for its key in `live`. A non-live call on that key with `now < liveWaitUntil + 5 s` returns `wait = liveWaitUntil + 5 s − now` (refused) without opening a tx; otherwise it runs the row rule as usual. Live calls never read the hint.
  - Known limit (state it in the PR): the live hint is per process, so during the minutes two workers overlap in a deploy, the other worker's imports may take one slot first. Upgrade to a column if overlap turns out to matter.

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR):
  - `pkg/fetch`:
    - `TestAcquireGap`: after `Release` with `Gap{20s,45s,true}` and `u` 0 then 0.999, the next wait is 20 s and just under 45 s.
    - `TestAcquireRespectsPause`: `State{PausedUntil: now+10m, NextAllowedAt: now+1m}` → refused, wait 10 m; `State{PausedUntil: now−1s, NextAllowedAt: now+1m}` → wait 1 m; both in the past → granted.
    - `TestSerialHold`: a second acquire before release is refused; with no release, it succeeds after `InFlightHold + Max`.
    - `TestBlockBackoff`: 30, 60, 120, 240, 480, 960, 1440, 1440 min; `OK` resets to 30.
    - `TestUnpaced`.
  - `internal/service/fetcher` (`testdb`):
    - `TestPacingSharedAcrossWorkers`: two `Pacing` values on two pools, 10 concurrent acquires of `instagram` → exactly 1 ok.
    - `TestPacingSurvivesRestart`: `Block` with store A; a new store B sees `Paused()["instagram"]` and refuses.
    - `TestLiveBeforeImport` (same process): a serial key held by an earlier acquire; a live acquire is refused with wait `w`; a non-live acquire right after is refused with wait ≥ `w + 5 s` and leaves the row unchanged; once the fake clock passes `liveWaitUntil + 5 s` and the row allows it, the non-live acquire succeeds.
    - `TestFetchPacingNoRLS`: `app_rw` can select and update without `WithUser`.
- [ ] Step 2: FAIL. **Step 3:** Implement. **Step 4:** PASS.

**Done when:** `cd server && go test ./pkg/fetch/ ./internal/service/fetcher/ -run 'AcquireGap|AcquireRespectsPause|SerialHold|Backoff|Unpaced|Pacing|LiveBefore' -count=1` → `ok`.
