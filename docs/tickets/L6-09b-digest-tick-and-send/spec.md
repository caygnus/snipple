---
id: L6-09b
title: "Digest tick and send"
lane: lane-6-find-resurface
size_h: 1.75
waits_for: [L6-09a, L6-08b]
blocks: [L6-11]
features: [F13]
split_from: L6-09
---

# L6-09b: Digest tick and send

## Why

Once a week, at the hour each user chose in their own timezone, Snipple sends "5 things you saved and forgot" by push and Telegram. This ticket runs the hourly tick that finds who is due and the per-user worker that picks the items and sends them exactly once, even on retry.

## What it must do

- An hourly periodic job (`hourly.Next` = next full hour) enqueues `jobs.DigestTick`. It is provided as a `[]*river.PeriodicJob` returned from `providePeriodic`; anything else is silently ignored.
- `DigestTickWorker`: inside `db.WithSystem`, call `app.users_due_for_digest($1)` with `p_now` from its injectable clock `now func() time.Time` (default `time.Now`); insert one `jobs.WeeklyDigest{UserID}` per user with `UniqueOpts{ByArgs: true, ByPeriod: time.Hour}`, using `river.ClientFromContext`. These opts replace A-07's `ByState` default on purpose: a completed digest job also blocks a second insert in the same hour. Log `digest_tick` with `due`.
- `WeeklyDigestWorker` (same injectable `now`). No network call runs inside a transaction, and each state change commits before the next send:
  1. `WithUser` tx 1 (commits): reuse a `digest_events` row sent in the last 6 days (retry path); otherwise `DigestCandidates`, then `pick(…, parseWeights(an.FlagString(…"digest_weights"…)), seedFor(now, userID), 5)`. 0 picks → log `digest_skipped`, return nil. Else insert `digest_events(item_ids)`. Load the picked items' `title` and `url` in `item_ids` order.
  2. If `push` isn't in `channels`: push `pushMessage("digest", digestID, "<n> things you saved and forgot", body, "snipple://digest/<digest_id>")`. At least one delivery → add `push` to `channels` in its own `WithUser`. A push error is kept, not returned yet.
  3. If `telegram` isn't in `channels`: send Telegram (still sent after a push error); on `sent` add `telegram` in its own `WithUser`.
  4. If push or Telegram errored, return that error so River retries; on the last attempt (5) log `digest_send_failed` and return nil, as L6-08b does.
  5. Track `digest_sent {item_count, channels}` once, on the run that first makes `channels` non-empty. A user with no device and no linked Telegram keeps the row with `channels = {}` (the app's digest screen still shows it, L6-09c) and no `digest_sent` event. Log `digest_sent` with `digest_id`, `items`, `push_delivered`, `telegram`.
- Copy (`voice.md` "Weekly digest subject line"): push title and Telegram heading `"<n> things you saved and forgot"` (`"1 thing you saved and forgot"` when n = 1); push body `"<first title> and <n−1> more"`, or just `"<first title>"` when n = 1; a null title reads `A saved post`.
- Links in messages come from `items.url`, never from model output.
- Tests: `TestDigestFiresEndToEnd`, `TestWeeklyDigestRetryNoSecondTelegram`, `TestDigestNoChannels`, `TestDigestTickUniquePerHour`, `TestHourlyNext`. `TestModesResolve` stays green. `TestWorkerPeriodicKinds` is not run here: it stays red until every lane merges (C-01 and C-02 run it).

## Gives

- `hourly` schedule, `DigestTickWorker`, `WeeklyDigestWorker`, and their registration plus the periodic job in `internal/app/services.go`.

## Uses

- `pick`, `parseWeights`, `seedFor`, `DigestCandidates` from L6-09a.
- `pushAll`, `pushMessage`, the notifier (with its `*analytics.Client`) and the give-up pattern from L6-08b.
- `app.users_due_for_digest` from L6-01; `*fcm.Sender` from L6-07.
- `jobs.DigestTick`, `jobs.WeeklyDigest`, `app.WorkerReg`, `providePeriodic` (A-07); `db.WithSystem` (A-05); `an.FlagString` (A-02); `ports.TelegramSender` (L3-03b, `FakeTelegram` until then).

## Out of scope

- Choosing items: L6-09a. Reading the digest and marking it opened: L6-09c.
- The digest screen and settings: L4A-10, L4B-08.

## Done when

`cd server && go test ./internal/service/resurface/ -run 'DigestFiresEndToEnd|WeeklyDigestRetryNoSecondTelegram|DigestNoChannels|DigestTickUniquePerHour|HourlyNext' -count=1` → `ok`.

## Read first

- Lane overview: [docs/plans/lane-6-find-resurface.md](../../plans/lane-6-find-resurface.md) ("Review Focus" 5)
- Plan: [plan.md](plan.md)
- [docs/architecture.md](../../architecture.md): "Resurfacing", "Push notifications", "Worker (mode `worker`)", "Telegram bot (inside the worker)", "Logging"; decisions 20, 35.
- [docs/plans/phase-a-foundation.md](../../plans/phase-a-foundation.md): "A-07: Job kinds, ports, lane modules, HTTP and worker wiring" (periodic group), "Item lifecycle contract (Lanes 1, 2, 3, 6, 7 build against this)" (Push payload).
- Message copy: [docs/brand/voice.md](../../brand/voice.md) ("Weekly digest subject line").
