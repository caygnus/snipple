---
id: L1-03b
title: "`pkg/ai` block: spend cap, kill switch, breaker"
lane: lane-1-server-core
size_h: 1.0
waits_for: [L1-03a]
blocks: [L1-04, L1-14]
features: []
split_from: L1-03
---

# L1-03b: `pkg/ai` block: spend cap, kill switch, breaker

## Why

One Gateway key pays for every user, so a bug or an outage must not burn money or retries. This ticket adds the three guards the AI client runs before every call: a kill switch, a global daily spend cap and a circuit breaker.

## What it must do

- Before every call, in this order:
  - `Enabled == false` → `ErrDisabled`; no SDK set up, no request sent.
  - Breaker open (`now < openUntil`) → `&UnavailableError{openUntil, "circuit_open"}`.
  - Today's spend `>= DailyBudgetUSD * 1e6` micros → `&UnavailableError{next UTC midnight, "spend_cap"}`. Yesterday's spend does not count.
- After every call with usage, add its cost to today's spend.
- Breaker, one per `Client` behind a mutex:
  - each transient error a method returns adds one: a `Complete` or `Understand` call counts once, after the SDK's own retry (L1-03a sets 1), not once per HTTP request; at `BreakerFailures` (default 5) it opens for `BreakerOpen` (default 3 minutes);
  - a success resets the count; permanent errors and refusals change nothing;
  - after the open time passes, calls go through; the first transient failure reopens it at once, the first success closes it.
- Calls already in flight when the cap is reached finish and are counted (accepted overshoot).

## Gives

- The guard behaviour of `Complete`, `Understand`, `Embed` and `Transcribe`: `ErrDisabled` and `*UnavailableError` with `Reason` `"spend_cap"` or `"circuit_open"` and `RetryAt`.
- Its `SpendCap`, `Breaker` and `KillSwitch` tests are part of `GATE_QUOTA_COMMAND`, defined once in L1-14.

## Uses

- `Config`, `SpendStore`, `ErrDisabled`, `UnavailableError`, the four methods and their error classes from L1-03a.

## Out of scope

- Mapping these errors to `ports` errors, alert logs and the `app.ai_spend` store (L1-04).
- Snoozing jobs on these errors (L1-08b, L1-13).

## Done when

`cd server && go test -race ./pkg/ai/ -count=1` → `ok`.

## Read first

- Lane overview: [docs/plans/lane-1-server-core.md](../../plans/lane-1-server-core.md)
- Plan: [plan.md](plan.md)
- Architecture ([docs/architecture.md](../../architecture.md)): "AI failure handling", "Blocks and layers"; decisions 9, 10, 33.
- Planning decisions ([docs/plans/README.md](../../plans/README.md)): D17.
