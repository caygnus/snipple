---
id: C-07
title: "Telegram cutover and legacy move"
lane: phase-c-integrate-ship
size_h: 0.75
waits_for: [C-04a, L3-10]
blocks: [C-09]
features: []
---

# C-07: Telegram cutover and legacy move

## Why

The production Telegram bot moves from the Python prototype to the Go worker without losing messages. Two consumers on one token get `409 Conflict` and drop updates, so the old bot stops first. The Python code then moves out of the way. Owner: the Lane 3 owner after C-02.

## What it must do

- Commands here win over L3-10's runbook steps 2–3, which were written for Compose; hosted runs Kamal. The Python bot's process is `python -m savebench.bot` (`pkill -f savebench.bot`), not `snipple.bot`.
- Stop the Python bot wherever it runs (`pkill -f savebench.bot`, or its systemd unit or tmux pane). Confirm both:
  - `curl https://api.telegram.org/bot<token>/getWebhookInfo` shows no webhook (`"url":""`);
  - `pgrep -f savebench.bot` prints nothing on every machine that ran it.
- Replace C-01's test bot: put the production `TELEGRAM_BOT_TOKEN` and `TELEGRAM_BOT_USERNAME` in Infisical `prod`, then redeploy with `kamal deploy --skip-push --version=<the sha kamal app version prints>` (`deploy/README.md` "Change an env value and redeploy").
- Worker logs (`kamal app logs --roles=worker`) show the poller started. `/start` from an unlinked chat answers with linking instructions.
- Move the Python bot under `legacy/python/` with `git mv`: package `savebench/` → `legacy/python/savebench`, plus `pyproject.toml` and `uv.lock`, and every file in `tests/` except the three bench tests (`test_metrics.py`, `test_bench_run.py`, `test_bench_export.py`). C-06b moves those to `bench/tests/`; if C-06b has already run they are gone.
- `legacy/python/README.md` starts with "Superseded by the Go server; deleted after a week of parity." followed by the old root README text:
  - if C-05 already wrote the file, add the line at its top;
  - otherwise create it from the current root `README.md`.
- `cd legacy/python && uv run pytest` still passes.
- Open a follow-up issue "Delete legacy/python after parity" dated one week out. No data to migrate (D3).

## Gives

- The production bot served by the Go worker.
- `legacy/python/` with the old bot, its tests and `README.md`.
- A follow-up issue to delete `legacy/python`.

## Uses

- The deployed worker, Infisical `prod` and `deploy/README.md` from C-01 and C-04a.
- The cutover runbook and the Telegram worker from L3-10 (Lane 3 done); this ticket's commands replace its Compose ones.
- `legacy/python/README.md` from C-05, if C-05 ran first.

## Out of scope

- The Telegram path with a test bot on staging: C-01. Full Telegram path on the deployed instance: C-03.
- Root `README.md` product text: C-05 and C-09.
- Moving the three bench tests: C-06b.

## Done when

- A link sent to the production bot from a linked chat becomes an item in the web app.
- `git ls-files savebench pyproject.toml uv.lock` prints nothing.
- `git ls-files tests` prints at most `tests/test_metrics.py`, `tests/test_bench_run.py` and `tests/test_bench_export.py`; nothing once C-06b has merged.
- `cd legacy/python && uv run pytest` passes.

## Read first

- Lane overview: [docs/plans/phase-c-integrate-ship.md](../../plans/phase-c-integrate-ship.md)
- Plan: [plan.md](plan.md)
- `docs/architecture.md`: Telegram bot (inside the worker); Deployment; Calls made for the builder (open to change) ("Legacy data")
- `docs/plans/README.md`: Decisions taken D3
- `docs/plans/lane-3-telegram-legacy.md` (cutover runbook from L3-10)
