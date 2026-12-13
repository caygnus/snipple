---
id: A-07a
title: "Job kinds, ports, media and notifications"
lane: phase-a-foundation
size_h: 1.0
waits_for: [A-03, A-05]
blocks: [A-07b, A-14]
features: []
split_from: A-07
---

# A-07a: Job kinds, ports, media and notifications

## Why

Lanes need every shared type in place before they start: the job types they enqueue, the ports they call each other through, the fakes they test with, and the media and notify blocks. Then a lane fills only its own folder and never edits another lane's code. The wiring that puts these into the binary is A-07b.

## What it must do

- `internal/domain/jobs`: the 14 job types from the plan's table, with exact kinds, fields, queues, priorities and `MaxAttempts`. Every lane enqueues through these types only.
- Queues: `live` (8 workers), `bulk` (3), `fetch` (4), `periodic` (2). Priorities as named constants 1 to 4.
- Unique jobs are unique only among unfinished ones, so a completed job never blocks a re-run.
- The River logging middleware logs `job_started` / `job_finished` with `job_kind`, `job_id`, `attempt`, `duration_ms`, `user_id`, `outcome`. Errors and panics go to PostHog.
- `pkg/media` is complete. Writes are atomic, keys with `..` or a leading `/` are refused, and writes past `maxBytes` fail with `ErrTooLarge`. `media.Module` builds the store from a `media.Config{Dir}`.
- `pkg/notifications` is the interface only. Each block module provides its concrete type, never `notifications.Sender`. Empty `pkg/notifications/fcm` and `pkg/notifications/telegram` modules exist so A-07b can list them; L6-07 and L3-03a fill them.
- Empty skeletons (`module.go` + README) for `pkg/{ai,hybridsearch,fetch,mcpgw,payments}`.
- `internal/domain/ports` interfaces and errors exactly as the plan's code block. `SaveRequest` carries `CollectionID`.
- `portstest` fakes record every call and can be scripted, in one shape: `Calls` plus scripted results and errors (the plan lists each fake's fields). `FakeAI.Embed` is deterministic and unit length.

## Gives

- `jobs.<Type>` args types, `jobs.Queue*`, `jobs.PriorityLive` (1), `jobs.PriorityDeepen` (2), `jobs.PriorityImport` (3), `jobs.PriorityDigest` (4), `jobs.AllKinds()`, `jobs.LoggingMiddleware(an *analytics.Client, logger *zap.Logger)`.
- `media.New(dir) *media.Store` with `Put`, `Open`, `Path`, `Delete`, `Sweep`; `media.Config`, `media.Module`.
- `notifications.Recipient`, `notifications.Message`, `notifications.Outcome`, `notifications.Sender`; empty `fcm.Module` and `telegram.Module` in `pkg/notifications/{fcm,telegram}`.
- `ports.Quota`, `ports.AI`, `ports.Searcher`, `ports.ItemSaver`, `ports.BillingAccount`, `ports.TelegramSender`, their request/result types, `ErrAIDisabled`, `AIUnavailableError`, `ErrAIPermanent`.
- `portstest.FakeAI`, `FakeQuota`, `FakeSearcher`, `FakeSaver`, `FakeBilling`, `FakeTelegram` with the fields in the plan.
- Empty `Module`s for `pkg/{ai,hybridsearch,fetch,mcpgw,payments}`.

## Uses

- `dto.ItemCard` from A-03; `sources.SavedPost` from A-08.
- `analytics.Client` (`CaptureError`, `Nop()`) from A-02.
- River's tables (A-04's `db.Migrate`) and `testdb` from A-05, for `TestUniqueIgnoresCompleted`.

## Out of scope

- Registering workers, periodic jobs and modules in the binary: A-07b.
- Workers, real port bodies: the owning lanes.
- `pkg/notifications/fcm` and `pkg/notifications/telegram` bodies: L6-07, L3-03a.

## Done when

`cd server && go build ./... && go test ./internal/domain/jobs/ ./internal/domain/ports/... ./pkg/media/ -count=1` passes.

## Read first

- Lane overview: [docs/plans/phase-a-foundation.md](../../plans/phase-a-foundation.md) ("Item lifecycle contract", "Media volume")
- Plan: [plan.md](plan.md)
- Architecture: [docs/architecture.md](../../architecture.md) sections "Blocks and layers", "Worker (mode `worker`)", "Push notifications"; decisions 33, 37, 39.
