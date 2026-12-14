---
id: L3-10
title: "Lane done check and the C-07 cutover runbook"
lane: lane-3-telegram-legacy
size_h: 1.0
waits_for: [L3-02, L3-06, L3-07a, L3-07b, L3-08, L3-09]
blocks: [C-02, C-07]
features: [F01]
---

# L3-10: Lane done check and the C-07 cutover runbook

## Why

The lane is done when the current bot's behaviour works against the Go server. This ticket proves it: every legacy bot test has a Go test, the whole lane's tests pass, a manual smoke with a test bot works, and the production cutover steps are written down for C-07.

## What it must do

- Check the parity table: each `tests/test_bot.py` test maps to a Go test. `test_load_env_*` is not ported (Viper replaces `.env` loading, A-02).
- Every Go test named in the parity table exists (the Step 1 `grep` loop prints nothing).
- Run the lane suite, isolation and archive tests, `TestModesResolve`, `TestQueriesFilterArchived`, `TestSecurityDefinerFunctionsLocked` and `golangci-lint run ./pkg/notifications/...`; all pass. `TestWorkerPeriodicKinds` is not run here (C-01 and C-02 run it).
- Manual smoke on local Compose (`bun run up` with `SNIPPLE_TELEGRAM_BOT_TOKEN` and `SNIPPLE_TELEGRAM_BOT_USERNAME`) with a separate test bot token from @BotFather, never the production one:
  - Link through the `deep_link` → "Linked…".
  - Two links → "Saving..." and two "Saved:" lines.
  - `/find <word>`, a plain note and `/remind 1` each reply as specified.
  - The "ready" reply once Lane 1 is merged (the fake covers it before).
  - `grep -c '<test token>'` over the worker logs gives `0`.
- Keep the C-07 cutover runbook as written in the plan. It uses Kamal 2 commands only (`kamal deploy`, `kamal app details`, `kamal app logs`, `kamal app exec`; decision 39) and the `SNIPPLE_*` env names, and it is laid out as C-07 Step 1 (pre-flight, stop the Python bot) and Step 2 (deploy, link the owner, smoke, rollback), so C-07 follows it without a second set of steps.

## Gives

- A lane sign-off for the C-01 merge and the C-02 final merge.
- The C-07 cutover runbook (in plan.md), used by C-07.

## Uses

- Every Lane 3 ticket: L3-01, L3-02, L3-03a, L3-03b, L3-04, L3-05a, L3-05b, L3-06, L3-07a, L3-07b, L3-08, L3-09.
- `TestQueriesFilterArchived` and `TestSecurityDefinerFunctionsLocked` from A-09; `TestModesResolve` from A-07; `bun run up`, `deploy/compose.yaml`, `config/deploy.yml` and `deploy/check-parity.ts` from A-10.

## Out of scope

- Staging and production path checks: C-01 Step 5, C-03 Paths 3 and 6.
- Firing `ops_alerts` in production: C-04 Step 4.
- Running the production cutover and moving the Python code to `legacy/python/`: C-07.

## Done when

The Step 1 `grep` loop prints nothing, the Step 2 command passes, and the Step 3 smoke shows every reply with 0 token matches in the logs.

## Read first

- Lane overview: [docs/plans/lane-3-telegram-legacy.md](../../plans/lane-3-telegram-legacy.md)
- Plan: [plan.md](plan.md)
- docs/architecture.md: "Telegram bot (inside the worker)", "Deployment", "Logging".
- Decisions 23 (no legacy data migration), 39 (Kamal 2 deploys); planning decision D3 in docs/plans/README.md.
