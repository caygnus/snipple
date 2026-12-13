---
id: L2-12
title: "Pacing: rules in `pkg/fetch`, state in `app.fetch_pacing`"
lane: lane-2-fetcher-import
size_h: 1.0
waits_for: [L2-07]
blocks: [L2-13a]
features: [F02]
---

# L2-12: Pacing: rules in `pkg/fetch`, state in `app.fetch_pacing`

## Why

All users share one server IP, so fetching too fast gets every user blocked by Instagram and others. This ticket spaces fetches per platform, pauses a platform after a block, and keeps that state in Postgres so two workers during a Kamal deploy (decision 39) never double-hit a platform. Live saves still go ahead of imports.

## What it must do

- Pure rules in `pkg/fetch` (no I/O): `Acquire`, `Release`, `Block`, `OK`.
- `Acquire` refuses while the key is paused or not yet allowed: `wait = max(NextAllowedAt, PausedUntil) − now`, refused when `wait > 0`.
- After a release the next fetch waits a random gap between the policy's min and max (Instagram 20-45 s; others 3-8 s, from L2-04). `Release` takes the random number as `u ∈ [0,1)`, and the store draws it from `math/rand/v2`'s top-level `Float64` (safe across goroutines).
- A serial key holds one fetch in flight. A serial acquire reserves `now + InFlightHold (200 s) + Max`, so a crashed fetch frees its slot without a busy flag; `release` rewrites it to `now + uniform(Min, Max)`.
- A block pauses the key for 30 min, doubling to 24 h (30, 60, 120, 240, 480, 960, 1440 min); a success resets it.
- A zero (unpaced) `Gap` skips the table.
- The store in `internal/service/fetcher` runs each call as one short `db.WithSystem` tx: insert the row if missing, `select … for update`, apply the rule, `update`. The row lock is never held while fetching.
- Keys are `<slug>` and `<slug>:meta`, stored in the `platform` column.
- A refused live call records a per-process hint `liveWaitUntil = now + wait` for that key; a non-live call on that key before `liveWaitUntil + 5 s` is refused with `wait = liveWaitUntil + 5 s − now` without touching the table; after that the row rule applies. Live calls ignore the hint. (Known shortcut: per process only.)
- Ten concurrent acquires from two pools → exactly one succeeds. A block survives a restart.

## Gives

- `pkg/fetch`: `Gap`, `State`, `Acquire`, `Release`, `Block`, `OK`, `InFlightHold`.
- `internal/service/fetcher`: `NewPacing(pool *pgxpool.Pool) *Pacing` (exported for L2-14's module and L2-15's lane test) and `Pacing` with `Acquire(ctx, key, g, live) (release func(ok bool), wait, err)`, `Block(ctx, key) (until, backoff, err)`, `Paused(ctx) (map[string]bool, error)`.

## Uses

- `app.fetch_pacing` table and its `app_rw` grants from L2-07.
- `db.WithSystem` and `testdb` from Phase A (A-05).

## Out of scope

- The per-platform `Pace()` values: L2-04 (`FetchPolicy`).
- Deciding keys, snoozing jobs and logging `fetch_paused`: L2-13a and L2-13b.
- The import tick reading paused keys: L2-14.

## Done when

`cd server && go test ./pkg/fetch/ ./internal/service/fetcher/ -run 'AcquireGap|AcquireRespectsPause|SerialHold|Backoff|Unpaced|Pacing|LiveBefore' -count=1` → `ok`.

## Read first

- Lane overview: [docs/plans/lane-2-fetcher-import.md](../../plans/lane-2-fetcher-import.md)
- Plan: [plan.md](plan.md)
- [docs/architecture.md](../../architecture.md): "Fetcher (mode `fetcher`, own image)", "Deployment"; decisions 1 and 39.
- `docs/research/instagram-fetching.md` (pacing and backoff values).
