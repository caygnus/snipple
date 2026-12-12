# C-07: Telegram cutover and legacy move Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Telegram cutover and legacy move

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/phase-c-integrate-ship.md](../../plans/phase-c-integrate-ship.md) ("Global Constraints" apply to this ticket).

---

### C-07: Telegram cutover and legacy move

Depends on: C-04a, L3-10 (Lane 3 done) · Blocks: C-09 · Size: 45 min · Owner: Lane 3 owner after C-02

These commands replace L3-10's runbook steps 2–3. Those were written for Compose (`infisical run --env=prod -- docker compose up -d api worker`) and named the process `snipple.bot`. Hosted runs Kamal, and the Python bot runs as `python -m savebench.bot`.

**Files:** Move (`git mv`): `savebench/` → `legacy/python/savebench/`; `pyproject.toml`, `uv.lock` → `legacy/python/`; `tests/*` except `test_metrics.py`, `test_bench_run.py` and `test_bench_export.py` → `legacy/python/tests/`. Create or modify: `legacy/python/README.md`.

- [ ] **Step 1: Stop the Python bot** wherever it runs (`pkill -f savebench.bot`, or its systemd unit or tmux pane). Confirm:
  - `curl -s https://api.telegram.org/bot<token>/getWebhookInfo` → `"url":""` (no webhook);
  - `pgrep -f savebench.bot` prints nothing on each machine that ran it.
- [ ] **Step 2: Start the Go poller on the production bot.**
  1. Replace C-01's test bot: put the production `TELEGRAM_BOT_TOKEN` and `TELEGRAM_BOT_USERNAME` in Infisical `prod`.
  2. Redeploy: `kamal deploy --skip-push --version=<the sha kamal app version prints>` (`deploy/README.md` "Change an env value and redeploy").
  3. `kamal app logs --roles=worker` shows the poller started, with no repeated 409 after the first minute.
  4. Send `/start` from an unlinked chat → linking instructions.
- [ ] **Step 3: Move the Python bot.**
  1. `mkdir -p legacy/python/tests`
  2. `git mv savebench legacy/python/savebench`
  3. `git mv pyproject.toml uv.lock legacy/python/`
  4. `for f in $(git ls-files tests); do case "$f" in tests/test_metrics.py|tests/test_bench_run.py|tests/test_bench_export.py) ;; *) git mv "$f" legacy/python/tests/ ;; esac; done`
     The three bench tests are C-06b's; if C-06b has already moved them, the loop finds none.
  5. `legacy/python/README.md`:
     - if C-05 already wrote it (`test -f legacy/python/README.md`), add "Superseded by the Go server; deleted after a week of parity." as its first line;
     - otherwise create it with that line followed by the current root `README.md` text (still the Python-bot text, because C-05 hasn't run).
  6. Check: `cd legacy/python && uv run pytest` passes.
- [ ] **Step 4:** Open a follow-up issue "Delete legacy/python after parity" dated one week out (D3: there is no data to migrate).

**Done when:**
- A link sent to the production bot from a linked chat becomes an item in the web app.
- `git ls-files savebench pyproject.toml uv.lock` prints nothing.
- `git ls-files tests` prints at most the three bench tests (nothing once C-06b has merged).
- `cd legacy/python && uv run pytest` passes.
