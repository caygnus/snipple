---
id: L3-07b
title: "Poller backoff on 409 Conflict"
lane: lane-3-telegram-legacy
size_h: 1.0
waits_for: [L3-07a]
blocks: [L3-10]
features: [F01]
split_from: L3-07
---

# L3-07b: Poller backoff on 409 Conflict

## Why

During a Kamal deploy the old and new workers overlap for up to 120 s, and Telegram answers the second poller with `409 Conflict`. The new poller must wait quietly and take over when the old one stops, without paging anyone.

## What it must do

- The poller's HTTP client is a thin `conflictClient` wrapper around `*http.Client`, passed with `bot.WithHTTPClient(pollTimeout, p.cc)`. `const pollTimeout = time.Minute` (the library's default poll timeout); the inner client is `&http.Client{Timeout: pollTimeout + 5*time.Second}`, a margin over the long poll.
- The poller holds the wrapper in field `cc *conflictClient`, set by `newPollerWithURL` to `newConflictClient()`; tests overwrite `p.cc.base` and `p.cc.cap` before `Start`.
- Only `getUpdates` requests (`strings.HasSuffix(req.URL.Path, "/getUpdates")`) touch the delay; `sendMessage` and other calls pass straight through, with no wait.
- On a 409 from `getUpdates`, set an atomic `conflict` flag and raise the delay: 5 s, doubling, capped at 60 s, each with ±20 % jitter (`math/rand/v2`).
- Wait that delay before the next `getUpdates`, in a `select` on the timer and the request's context, so `Stop` still ends it at once.
- Any non-409 `getUpdates` response resets the delay and clears the flag.
- While the flag is set, `onError` logs `telegram_poll_conflict` at `warn` with `wait_ms`. No `error` log and no `CaptureError`.
- Other errors keep L3-07a's `telegram_poll_failed` path.
- The library's own backoff (≤5 s) still runs on top; that is fine.
- Test fields `base`, `cap` and a `waits` recorder. Production defaults: `base` 5 s, `cap` 60 s.

## Gives

- `conflictClient` and `newConflictClient()` inside `internal/service/telegram`. Nothing other tickets use.

## Uses

- The poller, `newPollerWithURL` and `onError` from L3-07a.
- `telegramtest` (`FailNext`, `QueueUpdates`) from L3-03a.

## Out of scope

- The poll loop, replies and other error handling: L3-07a.
- Kamal's `stop_wait_time` and deploy config: A-10.
- The production cutover checks for 409: L3-10 and C-07.

## Done when

`cd server && go test ./internal/service/telegram/ -run 'PollConflict' -count=1` passes.

## Read first

- Lane overview: [docs/plans/lane-3-telegram-legacy.md](../../plans/lane-3-telegram-legacy.md) ("Global Constraints": one worker replica, deploy overlap)
- Plan: [plan.md](plan.md)
- docs/architecture.md: "Deployment" (graceful deploys: the poller backs off on 409), "Logging".
- Decision 39 (Kamal 2 deploys).
