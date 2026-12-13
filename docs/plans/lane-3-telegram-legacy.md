# Lane 3: Telegram + operator alerts Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

The file name says "legacy" because the lane once also imported the old bot's `data/savebench.db`. That import was dropped (README D3: there are no users to migrate), so this plan has no import work, even though `docs/roadmap.md` still lists it (README D3; architecture decision 23, "No legacy data migration from the Python bot"). The lane is now **Telegram + operator alerts**.

**Goal:** Port the Python bot (`savebench/bot.py`, with `tests/test_bot.py` as the behaviour spec) to a multi-user Go long-poller in the worker. Add Telegram account linking, the "ready" reply, `/remind`, `ports.TelegramSender`, and operator alerts.

**Architecture:** Every outgoing message goes through the generic block `pkg/notifications/telegram`. It implements `notifications.Sender` over the Bot API's `sendMessage`, and it imports nothing from snipple. The domain package `internal/service/telegram` holds three pieces. The first is a `Sender` adapter: `ports.TelegramSender` maps a user to their chat and clears the chat when the block reports `gone`. The second is a `Handler` that turns one incoming message into one reply, using `ports.ItemSaver`, `ports.Searcher` and two SECURITY DEFINER functions. The third is a `poller` (`app.Background`) that runs `go-telegram/bot`'s long-poll loop. It exists only in worker mode, which has exactly one replica. `internal/service/ops` is a 5-minute River periodic job. It reads River's job table and `app.ai_spend` and messages the operator's chat through the block directly.

**Tech Stack:** Go 1.27.1, `github.com/go-telegram/bot` v1.31.1, `github.com/riverqueue/river` v0.51.2 (+ `rivertest`), `go.uber.org/fx` v1.24.0, `go.uber.org/zap` v1.28.0, `github.com/danielgtaylor/huma/v2` v2.41.0 (`humatest`), pgx v5, sqlc, goose v3, stdlib (`crypto/rand`, `regexp`, `unicode/utf16`, `net/http/httptest`).

**Spec:** `savebench/bot.py`, `tests/test_bot.py`, `savebench/ingest.py` (reply wording); `docs/plans/phase-a-foundation.md` (A-02 config `telegram.*`, `search.default_mode`, `ai.daily_budget_usd`; A-03 `createTelegramLinkCode`, `unlinkTelegram`, `TelegramLinkCode`; A-04 `app.users.telegram_chat_id`, `app.telegram_link_codes`, `app.reminders`, `app.ai_spend`, SECURITY DEFINER rule; A-07 `jobs.TelegramItemReady`, `jobs.OpsAlerts`, `jobs.SendReminder`, `ports.*`, `pkg/notifications`, `app.Background`; A-08 `pkg/sources`; "Block and package ownership"; item lifecycle contract); `docs/architecture.md` (Blocks and layers, Platform-neutral data layer, Worker, Telegram bot, Push notifications "Self-host", Logging, Infrastructure "Alerts"); `docs/roadmap.md` Lane 3; `docs/plans/phase-c-integrate-ship.md` C-01 Step 5, C-03 Path 3, C-04 Step 4, C-07.

## Global Constraints

- Directories: `server/pkg/notifications/telegram/` (block, including `telegramtest/`), `server/internal/service/telegram/`, `server/internal/service/ops/`, migrations `server/internal/db/migrations/00300-00399`. Nothing else.
- Block rules (decision 33, enforced by `depguard`): `pkg/notifications/telegram` never imports `internal/*` or Snipple types. Its only imports are the stdlib, `go-telegram/bot`, `fx` and the `pkg/notifications` interface types. It has its own `Config`, `fx.Module`, README, and tests that need no database.
- Links: parse with `*sources.Registry.Parse` (`pkg/sources`, A-08; the registry comes from `builtin.Module()`). Platforms are free-text slugs, and no Lane 3 code branches on one. No reply shows the author, so the `ItemCard.author` object `{name, handle, url}` doesn't touch reply text.
- Link code: 8 characters from `[A-Z2-9]`, valid 15 min, single use (A-03).
- Reply cap: 4000 characters, as legacy `MAX_REPLY`. Counted in UTF-16 units, because Telegram's hard limit is 4096 UTF-16 units.
- One `worker` replica runs the long-poller (A-10). During a Kamal deploy (architecture decision 39) the old and new workers overlap briefly. The old one stops within Kamal's `stop_wait_time` of 120 s. Until then the new poller gets `409 Conflict`, backs off quietly and keeps trying (L3-07a/b). Otherwise there is exactly one consumer per bot token (Phase C constraint).
- `TELEGRAM_BOT_TOKEN` empty means the bot is off. `OPERATOR_TELEGRAM_CHAT_ID=0` means alerts are only logged (A-02). Env names in this plan omit the `SNIPPLE_` prefix, as A-02's table does; the real variables are `SNIPPLE_TELEGRAM_BOT_TOKEN` and so on, and code reads them as `cfg.Telegram.BotToken`, `cfg.Telegram.BotUsername`, `cfg.Telegram.OperatorChatID`, `cfg.AI.DailyBudgetUSD`.
- Wiring: the A-07 mode list owns `tgnotify.Module()`; `internal/app/services.go` provides `tgnotify.Config` (L3-03a), `*Sender` (L3-03b), `*Handler` (L3-05a), the poller (L3-07a) and the ready worker (L3-08).
- Test fakes: A-07's `portstest.FakeSaver{Calls; ErrFor; PanicOn}` and `FakeSearcher{Calls; Results; Err}`. Where a test needs more (a scripted `SaveResult`, `Related` results), it uses a small local stub in its own `_test.go`.
- `ops_alerts`: periodic 5 min, queue `periodic` (A-07). Each alert kind is deduplicated for 1 h in memory.
- Search from the bot uses `cfg.Search.DefaultMode` (`DEFAULT_SEARCH_MODE`, default `hybrid`).
- Saves use `ports.ItemSaver.SaveURL` with `ports.SaveRequest{Post: sources.SavedPost{URL: link}, Source: "telegram"}`. The lane never inserts items itself.
- Messages are sent as plain text. `parse_mode` is never set, because titles and summaries come from a model and must not be parsed as markup.
- Never log: message text, URLs, titles, chat ids, link codes, the bot token. Log `user_id`, `item_id`, counts and kinds.
- Entity ids are `<prefix>_<ulid>` strings (D11, decision 55). There is no database default: `app.reminders` (`rem_`) gets its id from Go, and test fixtures set item (`itm_`) ids themselves; users keep Supabase uuids. Go code that needs an id calls `types.GenerateUIDWithPrefix(types.Prefix<Kind>)`, never `uuid.New*`. Link codes are not ids; they stay 8 characters from `crypto/rand`.
- Soft delete (decision 37): every read of `app.items` or `app.reminders` filters `record_status = 'active'`, which A-09's `TestQueriesFilterArchived` checks. Search and related go through `ports.Searcher`, which already filters. Each read path has a `TestArchived…` test.
- Analytics (decision 35, PostHog replaces Sentry): the only event this lane emits is `reminder_set {source: "telegram"}`, through `analytics.Track` (frozen list in `internal/analytics`). Errors go to `analytics.CaptureError` with tags only, never message text, URLs or chat ids. Nothing in this lane uses Sentry.
- Every user-scoped query runs inside `db.WithUser`. The only cross-user access is `app.user_for_telegram_chat` and `app.redeem_telegram_link_code`, both called inside `db.WithSystem`.

## Review Focus

1. **Group chats.** If someone links a group, everyone in the group acts on one account. If a linked user types `/find` in a group, the results go to the group. v1 acts only in private chats (`chat.type == "private"`, README D12). Tests: `TestGroupChatIgnored` in L3-05a/b, `TestLoopIgnoresGroupChat` in L3-07a/b.
2. **Emoji-heavy replies.** A reply of 4000 runes can be 8000 UTF-16 units, and Telegram answers 400 for anything over 4096. Test: `TestCapReplyUTF16` in L3-03a/b.
3. **Markup in model output.** A title like `*Buy* <b>now</b>` must arrive exactly as written. Test: `TestSendIsPlainText` in L3-03a/b checks that the `sendMessage` request has no `parse_mode`.
4. **Token leaking through a non-`url.Error`.** The library masks the token only inside `*url.Error`. Any other error that carries the token would land in our logs. Test: `TestErrorsHandlerRedactsToken` in L3-07a/b.
5. **Relinking a chat to a second account.** After the chat moves, the old account's queued "ready" replies, reminders and digests must not reach it. Test: `TestRelinkStopsOldAccountMessages` in L3-03a/b.

## Feature coverage

| Feature | Tickets |
|---|---|
| F01 Forward to Telegram (port) | L3-03a/b, L3-04, L3-05a/b, L3-07a/b, L3-08, L3-10 |
| F13 `/remind <days>` (Telegram command only; Lane 6 owns reminders and sending) | L3-06 |
| F14 Related older saves shown on save (Telegram rendering only; Lane 1 owns `Related`) | L3-08 |
| Not a feature: Telegram account linking | L3-01, L3-02, L3-05a/b |
| Not a feature: operator alerts | L3-09 |
| Not a feature: block `pkg/notifications/telegram` and `ports.TelegramSender` (Lane 6 digests and reminders, and the self-host channel when `PUSH=off`) | L3-03a/b |

## What this lane needs from others

| Need | From | Until then |
|---|---|---|
| `ports.ItemSaver.SaveURL` | Lane 1 `items` | `portstest.FakeSaver`, configured per test with a `SaveResult` or an error |
| `ports.Searcher.Search` and `.Related` | Lane 1 `search` | `portstest.FakeSearcher` |
| Enqueuing `telegram_item_ready` after a final status for `source = telegram` | Lane 1 `pipeline`; Lane 2 `fetch_item` for `failed` and text-less `blocked` | Tests call the worker's `Work` directly with `jobs.TelegramItemReady` args and an item row inserted through `testdb` |
| Rows in `app.ai_spend` | Lane 1 `ai` | Tests upsert today's row through `Env.Owner` |
| `send_reminder` worker, which delivers what `/remind` schedules | Lane 6 | The test asserts the River job row and its `scheduled_at` |
| Lane 6 calling `SendToUser` for digests and reminders | Lane 6 (they use `portstest.FakeTelegram`) | Nothing needed. The real path is checked in C-03 Path 6 |
| Settings screen: "Link Telegram" (calls `createTelegramLinkCode`, opens `deep_link`) and "Unlink" | Lane 4a/4b | `humatest` |
| `ServerConfig.telegram_bot_username`, `Me.telegram_linked` | Lane 1 (`getConfig`, `getMe`) | Not needed by this lane |
| Contract types, `jobs`, `ports`, `db.WithUser`/`WithSystem`, `testdb`, `pkg/sources` (`*sources.Registry` from `builtin.Module()` in `pkg/sources/builtin`), `pkg/notifications` types, config, the `*river.Client[pgx.Tx]` in worker and api modes | Phase A | Present from A-GATE |

## Ticket graph

```mermaid
graph LR
  G[A-GATE] --> L01[L3-01 SQL functions]
  G --> L04[L3-04 text parsing]
  L01 --> L02[L3-02 link-code operations]
  L01 --> L03[L3-03a/b notifications/telegram block + Sender]
  L01 --> L05[L3-05a/b message handler]
  L04 --> L05
  L05 --> L06[L3-06 /remind]
  L03 --> L07[L3-07a/b poller]
  L05 --> L07
  L03 --> L08[L3-08 ready reply worker]
  L03 --> L09[L3-09 ops alerts]
  L02 & L06 & L07 & L08 & L09 --> L10[L3-10 lane done check]
```

| Track | Tickets in order |
|---|---|
| A (DB and handler) | L3-01 → L3-02 → L3-05a/b (needs L3-04) → L3-06 → L3-07a/b (needs L3-03a/b) |
| B (sending and jobs) | L3-04 → L3-03a/b (block part needs nothing; the adapter part needs L3-01) → L3-08 → L3-09 |
| Join | L3-10 (also holds the C-07 cutover runbook, in its `plan.md`) |

Total: about 20.25 h.

## Tickets

Each ticket is its own folder under [docs/tickets/](../tickets/README.md): `spec.md` (what and why) and `plan.md` (build steps and proposed tests). The front-matter in each `spec.md` is the source for sizes and dependencies; IDs in the graph above that end in a letter range (for example `L1-08a–c`) were split.

| Ticket | Title | Size | Waits for |
|---|---|---|---|
| [L3-01](../tickets/L3-01-security-definer-functions-for-chat/spec.md) | SECURITY DEFINER functions for chat lookup and code redemption | 1.5 h | A-GATE |
| [L3-02](../tickets/L3-02-createtelegramlinkcode-and-unlinktelegram/spec.md) | `createTelegramLinkCode` and `unlinkTelegram` | 1.5 h | L3-01 |
| [L3-03a](../tickets/L3-03a-notify-telegram-block/spec.md) | Block `pkg/notifications/telegram` | 2.0 h | A-GATE |
| [L3-03b](../tickets/L3-03b-telegram-sender-adapter/spec.md) | The `ports.TelegramSender` adapter | 1.0 h | L3-01, L3-03a |
| [L3-04](../tickets/L3-04-text-parsing-port-of-message/spec.md) | Text parsing (port of `message_text`, `URL_RE`, command split) | 1.25 h | A-GATE |
| [L3-05a](../tickets/L3-05a-handler-linking-find-help/spec.md) | Message handler: linking, strangers, groups, `/find`, help | 1.5 h | L3-01, L3-04 |
| [L3-05b](../tickets/L3-05b-handler-saves-and-notes/spec.md) | Message handler: saves, notes, panic recovery | 1.5 h | L3-04, L3-05a |
| [L3-06](../tickets/L3-06-remind-days/spec.md) | `/remind <days>` | 1.5 h | L3-05a, L3-05b |
| [L3-07a](../tickets/L3-07a-long-poller-and-bot-tests/spec.md) | Long-poller (`app.Background`) and end-to-end bot tests | 2.0 h | L3-03a, L3-03b, L3-05a, L3-05b |
| [L3-07b](../tickets/L3-07b-poll-conflict-backoff/spec.md) | Poller backoff on 409 Conflict | 1.0 h | L3-07a |
| [L3-08](../tickets/L3-08-telegram-item-ready-worker-ready/spec.md) | `telegram_item_ready` worker ('ready' reply with related saves) | 2.0 h | L3-03a, L3-03b |
| [L3-09](../tickets/L3-09-ops-alerts-periodic-job/spec.md) | `ops_alerts` periodic job | 2.5 h | L3-03a |
| [L3-10](../tickets/L3-10-lane-done-check-and-the/spec.md) | Lane done check and the C-07 cutover runbook | 1.0 h | L3-02, L3-06, L3-07a, L3-07b, L3-08, L3-09 |

## Contract changes requested

None. Notes on the edges:
- The Bot API base URL is injected only in tests, through unexported constructors, so it is not a config key.
- `telegram_disabled` is an error-code string passed through `ierr.New`.
- `fx.As(fx.Self())` is added inside Lane 3's own module.

## Decisions (README D12)

The user chose both of these on 2026-12-13.

1. **Notes and `/remind` attach to the newest save from any source,** by `saved_at` (legacy `last_id`). The reply names the title, so a wrong target is visible. Only active items count (decision 37). Pinned by `TestPlainTextBecomesNoteOnLastSave`, `TestIsolationNoteOnlyOwnItems`, `TestArchivedNewestItemSkippedForNote`, `TestRemindCreatesReminderAndJob` and `TestArchivedNewestItemSkippedForRemind`.
2. **Private chats only.** In a group the bot replies nothing and saves nothing. That covers `/start <code>`, `/find@botname`, links and plain text, even from a linked user. Pinned by `TestGroupChatIgnored` (L3-05a/b) and `TestLoopIgnoresGroupChat` (L3-07a/b).
