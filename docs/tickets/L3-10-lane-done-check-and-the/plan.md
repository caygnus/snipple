# L3-10: Lane done check and the C-07 cutover runbook Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Lane done check and the C-07 cutover runbook

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-3-telegram-legacy.md](../../plans/lane-3-telegram-legacy.md) ("Global Constraints" apply to this ticket).

---

### L3-10: Lane done check and the C-07 cutover runbook

Depends on: L3-02, L3-06, L3-07a, L3-07b, L3-08, L3-09 · Blocks: C-02, C-07 · Size: 1 h · Features: F01

Roadmap "done when", adjusted for D3: **the current bot's behaviour works against the Go server.**

- [ ] **Step 1: Parity check.** Every legacy test has a Go test that covers it:

  | `tests/test_bot.py` | Go test |
  |---|---|
  | `test_bot_ignores_other_users` | `TestStrangerGetsOnlyLinkText` (multi-user: strangers get linking text only) |
  | `test_bot_find_returns_top3_with_links`, `_no_results`, `_usage` | `TestFindReturnsTop3WithLinks`, `TestFindNoResults`, `TestFindUsage` |
  | `test_bot_help`, `test_bot_find_with_botname_and_unknown_commands` | `TestHelp`, `TestUnknownCommandsAndBotname`, `TestParseCommand` |
  | `test_bot_link_strips_trailing_punctuation`, `test_bot_link_inside_text_is_extracted` | `TestExtractURLsStripsTrailingPunctuation`, `TestExtractURLsOrderedUnique` |
  | `test_bot_plain_text_becomes_note_on_last_save`, `test_bot_note_without_saves` | `TestPlainTextBecomesNoteOnLastSave`, `TestNoteWithoutSaves` |
  | `test_bot_saves_every_link_in_a_message`, `test_bot_one_bad_link_does_not_stop_the_others` | `TestSavesEveryLinkInAMessage`, `TestOneBadLinkDoesNotStopTheOthers` |
  | `test_message_text_appends_hidden_links` | `TestMessageTextAppendsHiddenLinks` |
  | `test_backoff_doubles_caps_and_resets` | `TestPollRecoversAfterErrors` (library backoff, L3-07a) |
  | `test_token_redacted_from_logs`, `_from_update_traceback` | `TestErrorsHandlerRedactsToken`, `TestNoMessageTextInLogs` |
  | `test_loop_reports_errors_and_survives_failed_progress_note` | `TestLoopReportsErrorsAndContinues`, `TestLoopSurvivesFailedProgressNote` |
  | `test_loop_never_replies_to_strangers_even_on_error` | `TestLoopNeverRepliesToStrangersEvenOnError` |
  | `test_load_env_*` | Not ported: Viper config replaces `.env` loading (A-02) |
  | (reply cap `MAX_REPLY`) | `TestSendCapsLength`, `TestCapReplyUTF16` |

  Check that every Go test named in the table exists: from the repo root, `for t in TestStrangerGetsOnlyLinkText TestFindReturnsTop3WithLinks TestFindNoResults TestFindUsage TestHelp TestUnknownCommandsAndBotname TestParseCommand TestExtractURLsStripsTrailingPunctuation TestExtractURLsOrderedUnique TestPlainTextBecomesNoteOnLastSave TestNoteWithoutSaves TestSavesEveryLinkInAMessage TestOneBadLinkDoesNotStopTheOthers TestMessageTextAppendsHiddenLinks TestPollRecoversAfterErrors TestErrorsHandlerRedactsToken TestNoMessageTextInLogs TestLoopReportsErrorsAndContinues TestLoopSurvivesFailedProgressNote TestLoopNeverRepliesToStrangersEvenOnError TestSendCapsLength TestCapReplyUTF16; do grep -rqE "func $t\(" server/ || echo "missing $t"; done` prints nothing.

- [ ] **Step 2:** Run `cd server && go test ./pkg/notifications/telegram/... ./internal/service/telegram/... ./internal/service/ops/... -count=1 && go test ./cmd/snipple/ -run TestModesResolve && go test ./internal/... -run 'Isolation|Archived' -count=1 && go test ./internal/db/ -run 'TestQueriesFilterArchived|TestSecurityDefinerFunctionsLocked' -count=1 && golangci-lint run ./pkg/notifications/...` → all PASS. `TestSecurityDefinerFunctionsLocked` (A-09) proves L3-01's two functions are locked down. `TestWorkerPeriodicKinds` is not run here; it stays red until every lane merges (C-01 and C-02 run it).
- [ ] **Step 3: Manual smoke with a test bot.** Use a separate token from @BotFather, never the production one.
  - Run `SNIPPLE_TELEGRAM_BOT_TOKEN=<test> SNIPPLE_TELEGRAM_BOT_USERNAME=<test_bot> bun run up` (local Compose; every env name carries the `SNIPPLE_` prefix, A-02), then sign in on the local web app and call `POST /v1/telegram/link-code`.
  - Open the `deep_link` → "Linked…".
  - Send two links → "Saving..." and two "Saved:" lines.
  - Send `/find <word>`, a plain note, and `/remind 1` → each replies as specified.
  - With Lane 1 merged, wait for the "ready" reply; before that, the fake covers it.
  - Run `docker compose -f deploy/compose.yaml logs worker | grep -c '<test token>'` → `0` (local only; production uses Kamal, below).

**Verified later, not here:**
- C-01 Step 5: README path "Telegram link → save → ready reply with related saves → `/find`" on staging, with a test token.
- C-03 Path 3: the same path on production, plus `/remind 1` showing in the app.
- C-03 Path 6: the digest arrives on Telegram.
- C-04 Step 4: `ops_alerts` fires with `SNIPPLE_AI_DAILY_BUDGET_USD=0.000001`.
- C-07: the production cutover below.

**C-07 cutover runbook** (Lane 3 owner, after C-04). It expands C-07 Steps 1 and 2 and keeps C-07's numbering; C-07 Steps 3 and 4 follow unchanged. Production deploys with Kamal 2 (architecture decision 39); Compose and `infisical run` are for self-host and local only. `$TOKEN` below is the production bot token, held only in the operator's shell for this session.

- **C-07 Step 1: stop the Python bot.**
  - 1a. **Pre-flight.** C-01 Step 5 passed on staging with the test token. Only `SNIPPLE_TELEGRAM_BOT_TOKEN` is a secret: Infisical `prod` holds it and `config/deploy.yml` lists it under `env.secret` (A-10's `deploy/check-parity.ts` passes). `SNIPPLE_TELEGRAM_BOT_USERNAME` (api and worker; the api needs it for `deep_link` and `/v1/config`) and `SNIPPLE_OPERATOR_TELEGRAM_CHAT_ID` are plain values, and today `config/deploy.yml` carries neither: C-04a's `production` destination must set both under `env.clear`. Before going on, `kamal app exec -d production --roles=worker "printenv SNIPPLE_TELEGRAM_BOT_USERNAME"` prints the production bot's username (not the test bot's).
  - 1b. **Stop it** wherever it runs (`pkill -f savebench.bot`, or its systemd unit or tmux pane). `pgrep -f savebench.bot` prints nothing on every machine that ran it. Then check:
    - `curl -s https://api.telegram.org/bot$TOKEN/getWebhookInfo` → `"url":""`.
    - `curl -s "https://api.telegram.org/bot$TOKEN/getUpdates?timeout=0&limit=1"` → `"ok":true`. A `409 Conflict` means another poller is still running; find it before going on. Omitting `offset` leaves pending updates unconfirmed.
- **C-07 Step 2: start the Go poller.**
  - 2a. **Deploy.** `kamal deploy`. Then:
    - `kamal app details --roles=worker` shows exactly one running worker container.
    - `kamal app logs --roles=worker --grep telegram_poller_started` prints a line.
    - `kamal app logs --roles=worker --since 5m --grep telegram_poll_conflict` prints nothing after 2 min (the Python bot is stopped, so none should appear at all).
    - `/start` from an unlinked chat answers with `linkText`.
  - 2b. **Link the owner.** In the web app go to Settings → Telegram → Link Telegram and tap the link → "Linked to your Snipple account." Messages the owner sent while the bot was switching arrive now as an unlinked chat and get linking instructions; resend them. The old bot's data stays in `data/savebench.db` and is not imported (D3).
  - 2c. **Smoke.** Send a link → "Saving...", "Saved: …", and later the ready reply; the item shows in the web app. Then `/find`, a note, and `/remind 1`. `kamal app logs --roles=worker --since 2h | grep -c "$TOKEN"` → `0`.
  - 2d. **Rollback** (only if 2c fails):
    - Set `SNIPPLE_TELEGRAM_BOT_TOKEN` to an empty value in Infisical `prod`, then `kamal deploy --skip-push --version=<the sha kamal app version prints>` (`deploy/README.md`, "Change an env value": a redeploy re-reads the secrets) → `kamal app logs --roles=worker --grep telegram_bot_off` prints a line.
    - Restart the Python bot.
    - The Python bot's SQLite data was never touched.
- Then C-07 Step 3 (move the Python code to `legacy/python/`) and Step 4 (open the follow-up issue).

**Done when:** the Step 1 `grep` loop prints nothing, the Step 2 command passes, and the Step 3 smoke shows every reply with 0 token matches in the logs.
