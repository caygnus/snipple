# Lane 3: Telegram + operator alerts Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

The file name says "legacy" because the lane once also imported the old bot's `data/savebench.db`. That import was dropped (README D3: there are no users to migrate), so this plan has no import work, even though `docs/roadmap.md` still lists it (README D3; architecture decision 23, "No legacy data migration from the Python bot"). The lane is now **Telegram + operator alerts**.

**Goal:** Port the Python bot (`savebench/bot.py`, with `tests/test_bot.py` as the behaviour spec) to a multi-user Go long-poller in the worker. Add Telegram account linking, the "ready" reply, `/remind`, `ports.TelegramSender`, and operator alerts.

**Architecture:** Every outgoing message goes through the generic block `pkg/notify/telegram`. It implements `notify.Sender` over the Bot API's `sendMessage`, and it imports nothing from snipple. The domain package `internal/telegram` holds three pieces. The first is a `Sender` adapter: `ports.TelegramSender` maps a user to their chat and clears the chat when the block reports `gone`. The second is a `Handler` that turns one incoming message into one reply, using `ports.ItemSaver`, `ports.Searcher` and two SECURITY DEFINER functions. The third is a `poller` (`app.Background`) that runs `go-telegram/bot`'s long-poll loop. It exists only in worker mode, which has exactly one replica. `internal/ops` is a 5-minute River periodic job. It reads River's job table and `app.ai_spend` and messages the operator's chat through the block directly.

**Tech Stack:** Go 1.27.1, `github.com/go-telegram/bot` v1.31.1, `github.com/riverqueue/river` v0.51.2 (+ `rivertest`), `go.uber.org/fx` v1.24.0, `go.uber.org/zap` v1.28.0, `github.com/danielgtaylor/huma/v2` v2.41.0 (`humatest`), pgx v5, sqlc, goose v3, stdlib (`crypto/rand`, `regexp`, `unicode/utf16`, `net/http/httptest`).

**Spec:** `savebench/bot.py`, `tests/test_bot.py`, `savebench/ingest.py` (reply wording); `docs/plans/phase-a-foundation.md` (A-02 config `telegram.*`, `search.default_mode`, `ai.daily_budget_usd`; A-03 `createTelegramLinkCode`, `unlinkTelegram`, `TelegramLinkCode`; A-04 `app.users.telegram_chat_id`, `app.telegram_link_codes`, `app.reminders`, `app.ai_spend`, SECURITY DEFINER rule; A-07 `jobs.TelegramItemReady`, `jobs.OpsAlerts`, `jobs.SendReminder`, `ports.*`, `pkg/notify`, `app.Background`; A-08 `pkg/sources`; "Block and package ownership"; item lifecycle contract); `docs/architecture.md` (Blocks and layers, Platform-neutral data layer, Worker, Telegram bot, Push notifications "Self-host", Logging, Infrastructure "Alerts"); `docs/roadmap.md` Lane 3; `docs/plans/phase-c-integrate-ship.md` C-01 Step 5, C-03 Path 3, C-04 Step 4, C-07.

## Global Constraints

- Directories: `server/pkg/notify/telegram/` (block, including `telegramtest/`), `server/internal/telegram/`, `server/internal/ops/`, migrations `server/internal/db/migrations/00300-00399`. Nothing else.
- Block rules (decision 33, enforced by `depguard`): `pkg/notify/telegram` never imports `internal/*` or Snipple types. Its only imports are the stdlib, `go-telegram/bot`, `fx` and the `pkg/notify` interface types. It has its own `Config`, `fx.Module`, README, and tests that need no database.
- Links: parse with `*sources.Registry.Parse` (`pkg/sources`, A-08). Platforms are free-text slugs, and no Lane 3 code branches on one. No reply shows the author, so the `ItemCard.author` object `{name, handle, url}` doesn't touch reply text.
- Link code: 8 characters from `[A-Z2-9]`, valid 15 min, single use (A-03).
- Reply cap: 4000 characters, as legacy `MAX_REPLY`. Counted in UTF-16 units, because Telegram's hard limit is 4096 UTF-16 units.
- One `worker` replica runs the long-poller (A-10). During a Kamal deploy (architecture decision 39) the old and new workers overlap briefly. The old one stops within Kamal's `stop_wait_time` of 120 s. Until then the new poller gets `409 Conflict`, backs off quietly and keeps trying (L3-07). Otherwise there is exactly one consumer per bot token (Phase C constraint).
- `TELEGRAM_BOT_TOKEN` empty means the bot is off. `OPERATOR_TELEGRAM_CHAT_ID=0` means alerts are only logged (A-02).
- `ops_alerts`: periodic 5 min, queue `periodic` (A-07). Each alert kind is deduplicated for 1 h in memory.
- Search from the bot uses `cfg.Search.DefaultMode` (`DEFAULT_SEARCH_MODE`, default `hybrid`).
- Saves use `ports.ItemSaver.SaveURL` with `ports.SaveRequest{Post: sources.SavedPost{URL: link}, Source: "telegram"}`. The lane never inserts items itself.
- Messages are sent as plain text. `parse_mode` is never set, because titles and summaries come from a model and must not be parsed as markup.
- Never log: message text, URLs, titles, chat ids, link codes, the bot token. Log `user_id`, `item_id`, counts and kinds.
- Ids are UUIDv7 (user decision D11). Rows get the DB default `app.uuid_v7()`: `app.reminders` here, and items and users in test fixtures. Go code that needs an id calls `uuid.NewV7()`, never `uuid.New()`. Link codes are not ids; they stay 8 characters from `crypto/rand`.
- Soft delete (decision 37): every read of `app.items` or `app.reminders` filters `record_status = 'active'`, which A-09's `TestQueriesFilterArchived` checks. Search and related go through `ports.Searcher`, which already filters. Each read path has a `TestArchived…` test.
- Analytics (decision 35, PostHog replaces Sentry): the only event this lane emits is `reminder_set {source: "telegram"}`, through `analytics.Track` (frozen list in `internal/analytics`). Errors go to `analytics.CaptureError` with tags only, never message text, URLs or chat ids. Nothing in this lane uses Sentry.
- Every user-scoped query runs inside `db.WithUser`. The only cross-user access is `app.user_for_telegram_chat` and `app.redeem_telegram_link_code`, both called inside `db.WithSystem`.

## Review Focus

1. **Group chats.** If someone links a group, everyone in the group acts on one account. If a linked user types `/find` in a group, the results go to the group. v1 acts only in private chats (`chat.type == "private"`, README D12). Tests: `TestGroupChatIgnored` in L3-05, `TestLoopIgnoresGroupChat` in L3-07.
2. **Emoji-heavy replies.** A reply of 4000 runes can be 8000 UTF-16 units, and Telegram answers 400 for anything over 4096. Test: `TestCapReplyUTF16` in L3-03.
3. **Markup in model output.** A title like `*Buy* <b>now</b>` must arrive exactly as written. Test: `TestSendIsPlainText` in L3-03 checks that the `sendMessage` request has no `parse_mode`.
4. **Token leaking through a non-`url.Error`.** The library masks the token only inside `*url.Error`. Any other error that carries the token would land in our logs. Test: `TestErrorsHandlerRedactsToken` in L3-07.
5. **Relinking a chat to a second account.** After the chat moves, the old account's queued "ready" replies, reminders and digests must not reach it. Test: `TestRelinkStopsOldAccountMessages` in L3-03.

## Feature coverage

| Feature | Tickets |
|---|---|
| F01 Forward to Telegram (port) | L3-03, L3-04, L3-05, L3-07, L3-08, L3-10 |
| F13 `/remind <days>` (Telegram command only; Lane 6 owns reminders and sending) | L3-06 |
| F14 Related older saves shown on save (Telegram rendering only; Lane 1 owns `Related`) | L3-08 |
| Not a feature: Telegram account linking | L3-01, L3-02, L3-05 |
| Not a feature: operator alerts | L3-09 |
| Not a feature: block `pkg/notify/telegram` and `ports.TelegramSender` (Lane 6 digests and reminders, and the self-host channel when `PUSH=off`) | L3-03 |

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
| Contract types, `jobs`, `ports`, `db.WithUser`/`WithSystem`, `testdb`, `pkg/sources` (`*sources.Registry` from `sources.Module`), `pkg/notify` types, config, the `*river.Client[pgx.Tx]` in worker and api modes | Phase A | Present from A-GATE |

## Ticket graph

```mermaid
graph LR
  G[A-GATE] --> L01[L3-01 SQL functions]
  G --> L04[L3-04 text parsing]
  L01 --> L02[L3-02 link-code operations]
  L01 --> L03[L3-03 notify/telegram block + Sender]
  L01 --> L05[L3-05 message handler]
  L04 --> L05
  L05 --> L06[L3-06 /remind]
  L03 --> L07[L3-07 poller]
  L05 --> L07
  L03 --> L08[L3-08 ready reply worker]
  L03 --> L09[L3-09 ops alerts]
  L02 & L06 & L07 & L08 & L09 --> L10[L3-10 lane done check]
```

| Track | Tickets in order |
|---|---|
| A (DB and handler) | L3-01 → L3-02 → L3-05 (needs L3-04) → L3-06 → L3-07 (needs L3-03) |
| B (sending and jobs) | L3-04 → L3-03 (block part needs nothing; the adapter part needs L3-01) → L3-08 → L3-09 |
| Join | L3-10 |

Total: about 20.25 h.

---

### L3-01: SECURITY DEFINER functions for chat lookup and code redemption

Depends on: A-GATE · Blocks: L3-02, L3-03, L3-05 · Parallel with: L3-04 · Size: 1.5 h · Features: linking, F01

**Files**
- Create `server/internal/db/migrations/00300_telegram_functions.sql`.
- Modify `server/internal/telegram/queries.sql` (replace the `Ping` placeholder).
- Test `server/internal/telegram/sql_test.go`.

**Interfaces.** Produces these queries, generated into `internal/telegram/dbgen`:
- `UserForChat(ctx, chatID int64) (uuid.NullUUID, error)`: `select app.user_for_telegram_chat($1)`.
- `RedeemLinkCode(ctx, code string, chatID int64) (uuid.NullUUID, error)`: `select app.redeem_telegram_link_code($1, $2)`.
- `ChatForUser(ctx, id uuid.UUID) (*int64, error)`: `select telegram_chat_id from app.users where id = $1`.
- `ClearChat(ctx, id uuid.UUID) error`.
- `DeleteMyLinkCodes(ctx, userID uuid.UUID) error`.
- `InsertLinkCode(ctx, code string, userID uuid.UUID, expiresAt time.Time) error`.

```sql
-- +goose Up
-- +goose StatementBegin
create function app.user_for_telegram_chat(p_chat_id bigint) returns uuid
language sql stable security definer set search_path = app, pg_temp
as $$ select id from app.users where telegram_chat_id = p_chat_id $$;

create function app.redeem_telegram_link_code(p_code text, p_chat_id bigint) returns uuid
language plpgsql security definer set search_path = app, pg_temp
as $$
declare v_user uuid;
begin
  delete from app.telegram_link_codes where expires_at <= now();          -- housekeeping
  delete from app.telegram_link_codes where code = upper(p_code)
    returning user_id into v_user;                                         -- single use
  if v_user is null then return null; end if;
  update app.users set telegram_chat_id = null
    where telegram_chat_id = p_chat_id and id <> v_user;                   -- chat moves (unique column)
  update app.users set telegram_chat_id = p_chat_id where id = v_user;
  return v_user;
end $$;
-- +goose StatementEnd
revoke execute on function app.user_for_telegram_chat(bigint) from public, anon, authenticated;
revoke execute on function app.redeem_telegram_link_code(text, bigint) from public, anon, authenticated;
grant execute on function app.user_for_telegram_chat(bigint) to app_rw;
grant execute on function app.redeem_telegram_link_code(text, bigint) to app_rw;
-- +goose Down
drop function app.redeem_telegram_link_code(text, bigint);
drop function app.user_for_telegram_chat(bigint);
```

- [ ] **Step 1: Failing tests** (`testdb.New`, two users A and B; codes inserted through `WithUser`):
  - `TestRedeemLinksChat`: redeem A's live code with chat 777 → returns A; `UserForChat(777)` = A.
  - `TestRedeemSingleUse`: a second redeem of the same code → NULL.
  - `TestRedeemExpired`: a code with `expires_at = now() - 1s` → NULL.
  - `TestRedeemLowercase`: redeeming `"abcd2345"` finds code `ABCD2345`.
  - `TestRedeemMovesChat`: chat 777 linked to A, then B redeems with 777 → `UserForChat(777)` = B and A's `telegram_chat_id` is NULL.
  - `TestUserForUnknownChat` → NULL.
  - `TestIsolationClearChatOnlyMine`: `ClearChat(B)` run inside `WithUser(A)` affects 0 rows.
- [ ] **Step 2:** `bun run db:reset && cd server && go test ./internal/telegram/ -run 'Redeem|UserFor|Isolation' -count=1` → FAIL.
- [ ] **Step 3:** Write the migration and the queries, then `bun run gen`.
- [ ] **Step 4:** PASS. Also run A-09's `TestSecurityDefinerFunctionsLocked`, which covers both new functions with no edits.

**Done when:** `cd server && go test ./internal/telegram/ ./internal/db/ -run 'Redeem|UserFor|Isolation|SecurityDefiner' -count=1` passes.

---

### L3-02: `createTelegramLinkCode` and `unlinkTelegram`

Depends on: L3-01 · Blocks: L3-10 · Parallel with: L3-03, L3-04 · Size: 1.5 h · Features: linking

**Files**
- Create `server/internal/telegram/linkcode.go`, `server/internal/telegram/linkcode_test.go`.
- Modify `server/internal/telegram/module.go`.

**Interfaces**
- Consumes: `contract.CreateTelegramLinkCodeInput/Output`, `contract.UnlinkTelegramInput/Output`, `auth.UserID(ctx)`, `db.WithUser`.
- Produces: `newHandlers(cfg *config.Configuration, pool *pgxpool.Pool, logger *zap.Logger) contract.Handlers`. It sets only `CreateTelegramLinkCode` and `UnlinkTelegram` and goes into group `"handlers"`.
- `newCode() (string, error)`: 8 characters, each drawn with `crypto/rand.Int(rand.Reader, big.NewInt(34))` from `ABCDEFGHIJKLMNOPQRSTUVWXYZ23456789`.

- [ ] **Step 1: Failing tests** (`humatest` with `auth.WithUserID`, plus `testdb`):
  - `TestLinkCodeShape`: 201; `code` matches `^[A-Z2-9]{8}$`; `deep_link == "https://t.me/snipple_test_bot?start=" + code` (`TELEGRAM_BOT_USERNAME=snipple_test_bot`); `expires_at` is within 1 s of now + 15 min.
  - `TestNewCodeReplacesOld`: two calls → only the second code exists in `app.telegram_link_codes` for that user.
  - `TestLinkCodeBotOff`: `TELEGRAM_BOT_USERNAME=""` → 404 with code `telegram_disabled`.
  - `TestUnlink`: after a redeem, `DELETE /v1/telegram/link` → 204 and `telegram_chat_id` is NULL. A second call is still 204.
  - `TestIsolationLinkCodeNotRedeemableAsOther`: a code created by A and redeemed by chat 9 links A, never the caller of any later request.
- [ ] **Step 2:** `go test ./internal/telegram/ -run 'LinkCode|Unlink' -count=1` → FAIL.
- [ ] **Step 3:** Implement. In one `WithUser`: `DeleteMyLinkCodes`, then `InsertLinkCode`. Retry up to 3 times on a primary-key conflict (`23505`). When `cfg.Telegram.BotUsername == ""`, return `contract.Err(404, "telegram_disabled", "Telegram is not set up on this server")`. This mirrors Lane 7's `billing_disabled`; the code is a string, so the contract does not change. Log `telegram_link_code_created` and `telegram_unlinked`, each with `user_id` only.
- [ ] **Step 4:** PASS.

**Done when:** `cd server && go test ./internal/telegram/ -run 'LinkCode|Unlink' -count=1` passes.

---

### L3-03: Block `pkg/notify/telegram` and the `ports.TelegramSender` adapter

Depends on: A-GATE (block part), L3-01 (adapter part) · Blocks: L3-07, L3-08, L3-09 · Parallel with: L3-02, L3-04, L3-05 · Size: 3 h · Features: F01, sender

**Files**
- Block (create): `server/pkg/notify/telegram/{telegram.go,module.go,README.md,telegram_test.go}` and `server/pkg/notify/telegram/telegramtest/fakeapi.go`.
- Domain (create): `server/internal/telegram/sender.go`, `server/internal/telegram/sender_test.go`.
- Domain (modify): `server/internal/telegram/module.go`.

**Interfaces: the block** (package `telegram`; domain code imports it as `tgnotify`; no Snipple imports):
- `type Config struct{ Token, ServerURL string }`. An empty `Token` means disabled. An empty `ServerURL` means the library default, `https://api.telegram.org`.
- `New(c Config) (*Sender, error)`. Builds a `*bot.Bot` with `bot.New(c.Token, bot.WithSkipGetMe(), [bot.WithServerURL(c.ServerURL) when set])`, so it never needs the network at start. With no token it returns a disabled `*Sender`.
- `(*Sender) Enabled() bool`.
- `(*Sender) Send(ctx context.Context, to notify.Recipient, m notify.Message) (notify.Outcome, error)`. This implements `notify.Sender`.
  - `to.Channel` must be `"telegram"` and `to.Address` must parse as an int64 chat id. Otherwise → `(failed, error)` and nothing is sent.
  - Disabled → `(failed, ErrDisabled)`.
  - The text is `m.Title + "\n\n" + m.Body` when `Title` is set, else `m.Body`, cut with `CapText`. It goes through `SendMessage` with no `ParseMode`. `Data`, `AndroidChannel` and `ID` are ignored.
  - Success → `delivered`.
  - `errors.Is(err, bot.ErrorForbidden)` → `(gone, nil)`. In a private chat every 403 is permanent until the user acts; that includes "bot was blocked by the user" and "user is deactivated".
  - Anything else (429, 5xx, transport) → `(failed, err)`. The error text has the token replaced by `<token>`, because the library masks the token only inside `*url.Error`.
- `CapText(s string) string` and `const MaxText = 4000`. Cuts at 4000 UTF-16 units without splitting a rune (count with `utf16.RuneLen`), matching legacy `MAX_REPLY` and staying under Telegram's 4096-unit limit.
- `var Module = fx.Module("notify-telegram", fx.Provide(New))`. Per the Phase A rule, it provides only the concrete `*telegram.Sender` and never `notify.Sender`, so fx never sees two providers of one interface (Lane 6's block provides `*fcm.Sender`). Consumers take `*tgnotify.Sender` and keep it behind their own local interfaces. The caller supplies `Config`.
- `telegramtest.New(t testing.TB, token string) *API` is an `httptest.Server` serving `/bot<token>/<method>`, exported so `internal/telegram` reuses it.
  - `getUpdates` returns updates queued with `QueueUpdates(...models.Update)` once. When the queue is empty, it waits 50 ms and returns `[]`.
  - `sendMessage` records `Sent{ChatID int64; Text string; HasParseMode bool}`. The body is read with `r.FormValue`; if v1.31.1 posts JSON, decode JSON instead.
  - Also: `FailNext(method string, status int, description string, retryAfter int)` (call it n times to fail the next n calls), `HoldPolls(d time.Duration)` (an empty `getUpdates` blocks for `d` or until the request is cancelled, like a real long poll), `Sent() []Sent`, `Calls(method string) int` and `URL() string`.
- README: what the block does, `Config`, outcomes, and how to run its tests.

**Interfaces: the domain adapter** (`internal/telegram`)
- `NewSender(cfg *config.Configuration, pool *pgxpool.Pool, n *tgnotify.Sender, logger *zap.Logger) *Sender`. This is the frozen constructor name. It stores `n` behind a local interface `notifier{ Send(...) (notify.Outcome, error); Enabled() bool }` so tests can pass a fake.
- `(*Sender) SendToUser(ctx, userID uuid.UUID, text string) (sent bool, err error)`. It reads `ChatForUser` inside `WithUser(userID)`.
  - Not enabled, or chat NULL → `(false, nil)`.
  - Otherwise `Send(notify.Recipient{Channel: "telegram", Address: strconv.FormatInt(chat, 10)}, notify.Message{Body: text})`:
    - `delivered` → `(true, nil)`.
    - `gone` → `ClearChat`, log `telegram_chat_cleared` with `user_id` → `(false, nil)`.
    - `failed` → `(false, err)` so River retries.
- `(*Sender) SendToChat(ctx, chatID int64, text string) error`. Used for poller replies. `gone` and `failed` both return an error, which the poller logs.
- Module additions:
  - `tgnotify.Module`.
  - `fx.Provide(func(cfg *config.Configuration) tgnotify.Config { return tgnotify.Config{Token: cfg.Telegram.BotToken} })`.
  - `fx.Provide(fx.Annotate(NewSender, fx.As(fx.Self()), fx.As(new(ports.TelegramSender))))`, which gives the poller `*Sender`. If Phase A's mode list already includes `notify/telegram`'s module, don't add `tgnotify.Module` a second time.

- [ ] **Step 1: Failing block tests** (`pkg/notify/telegram/telegram_test.go`, `telegramtest` only, no database):
  - `TestSendDelivered`: `{telegram, "777"}` with body `hi` → `delivered`; the fake saw chat 777 and `hi`.
  - `TestSendTitleAndBody`: title `Digest`, body `x` → text `"Digest\n\nx"`.
  - `TestSendIsPlainText`: `*Buy* <b>now</b>` arrives byte-equal and `HasParseMode == false`.
  - `TestCapReplyUTF16`: 3000 × `"😀"` (6000 UTF-16 units) → 2000 runes. 5000 × `"a"` → 4000. A 10-character string is unchanged.
  - `TestSendCapsLength`: a 5000-character body arrives as 4000 UTF-16 units.
  - `TestSendBlockedIsGone`: a 403 `Forbidden: bot was blocked by the user` → `(gone, nil)`.
  - `TestSend429Failed`: a 429 with `retry_after: 5` → `failed` and a non-nil error.
  - `TestSendErrorRedactsToken`: token `123:SECRET`, server URL pointing at a closed port → `failed`, and the error text has no `SECRET`.
  - `TestSendRejectsBadRecipient`: channel `fcm`, or address `abc` → `failed`, an error, and 0 calls.
  - `TestDisabled`: `Config{}` → `Enabled() == false`; `Send` → `(failed, ErrDisabled)` with 0 calls.
- [ ] **Step 2: Failing adapter tests** (`internal/telegram/sender_test.go`, `testdb` plus a fake notifier):
  - `TestSendToUserUnlinked` → `(false, nil)` and 0 sends.
  - `TestSendToUserBotOff` → `(false, nil)`.
  - `TestSendToUserSends` → `(true, nil)`; the recipient was `{telegram, "777"}` with `Body` equal to the text.
  - `TestSendToUserGoneClearsChat` → `(false, nil)` and `telegram_chat_id` is NULL.
  - `TestSendToUserFailedRetries` → an error, and the chat stays linked.
  - `TestRelinkStopsOldAccountMessages`: chat 777 moves from A to B via the redeem → `SendToUser(A) == (false, nil)` and `SendToUser(B) == (true, nil)`.
- [ ] **Step 3:** `go test ./pkg/notify/telegram/... ./internal/telegram/ -run 'Send|CapReply|Disabled|Relink' -count=1` → FAIL.
- [ ] **Step 4:** Implement. **Step 5:** PASS, and `golangci-lint run ./pkg/notify/...` reports no `depguard` finding.

**Done when:** `cd server && go test ./pkg/notify/telegram/... ./internal/telegram/ -run 'Send|CapReply|Disabled|Relink' -count=1 && golangci-lint run ./pkg/notify/...` passes.

---

### L3-04: Text parsing (port of `message_text`, `URL_RE`, command split)

Depends on: A-GATE · Blocks: L3-05 · Parallel with: L3-01, L3-02, L3-03 · Size: 1.25 h · Features: F01

**Files:** Create `server/internal/telegram/text.go`, `server/internal/telegram/text_test.go`.

**Interfaces** (pure functions, no I/O):
- `messageText(m *models.Message) string`. Uses `Text`, or `Caption` when `Text` is empty. Appends the `URL` of every entity of type `text_link` from `Entities`, or from `CaptionEntities` when `Entities` is empty. Joins with a space and trims.
- `extractURLs(text string) []string`. Applies regexp `https?://\S+`, then `strings.TrimRight(u, ".,);]>'\"")`. Keeps first-seen order and drops repeats.
- `parseCommand(text string) (cmd, arg string, ok bool)`. `ok` is true when the text starts with `/`. `cmd` is the first field, lowercased, with any `@botname` removed. `arg` is the rest, trimmed, split with `strings.Fields` semantics, so `/find\nstripe` works.
- Constants:
  - `helpText` = `"Forward me a post or send a link and I will save it.\nPlain text adds a note to the last save.\n/find <query> searches your saves.\n/remind <days> reminds you about the last save."` The first three lines are copied verbatim from legacy `HELP`.

- [ ] **Step 1: Failing table tests,** ported from `tests/test_bot.py`:
  - `TestMessageTextAppendsHiddenLinks`: `{"see this", text_link https://a.com/p, bold}` → `"see this https://a.com/p"`. A caption `"pic"` with a caption `text_link` `https://b.com` → `"pic https://b.com"`. A sticker-only message → `""`.
  - `TestExtractURLsStripsTrailingPunctuation`: each of `see https://a.com/p.`, `(https://a.com/p)`, `https://a.com/p, nice`, `'https://a.com/p'` → `["https://a.com/p"]`.
  - `TestExtractURLsOrderedUnique`: `"https://a.com/1\nhttps://b.com/2 and https://a.com/1 again, https://c.com/3."` → `[a.com/1, b.com/2, c.com/3]` (full URLs).
  - `TestParseCommand`: `/find@snipple_bot stripe` → `("/find", "stripe")`. `/find\nstripe` → `("/find", "stripe")`. `/settings` → `("/settings", "")`. `hello` → `ok=false`.
- [ ] **Step 2:** FAIL. **Step 3:** Implement. **Step 4:** PASS.

**Done when:** `cd server && go test ./internal/telegram/ -run 'MessageText|ExtractURLs|ParseCommand'` passes.

---

### L3-05: Message handler (linking, strangers, saves, notes, `/find`, help)

Depends on: L3-01, L3-04 · Blocks: L3-06, L3-07 · Parallel with: L3-03, L3-08 · Size: 3 h · Features: F01, linking

**Files**
- Create `server/internal/telegram/handler.go`, `server/internal/telegram/handler_test.go`.
- Modify `server/internal/telegram/queries.sql` (add `LastItem` and `AppendNote`).

**Interfaces**
- `type Incoming struct { ChatID, FromID int64; Private bool; Text string }`. `Text` is already `messageText`.
- `NewHandler(cfg *config.Configuration, pool *pgxpool.Pool, reg *sources.Registry, saver ports.ItemSaver, searcher ports.Searcher, rc *river.Client[pgx.Tx], an *analytics.Client, logger *zap.Logger) *Handler`. `an` is stored behind a local interface `tracker{ Track(...); CaptureError(...) }` so tests can record calls.
- `(*Handler) Handle(ctx context.Context, in Incoming, progress func()) string`. An empty return means send nothing. `progress` is called once, before saving, only for a linked chat whose text has a URL and is not a command.
- Queries:
  - `LastItem :one`: `select id, coalesce(title, url) as title from app.items where record_status = 'active' order by saved_at desc, id desc limit 1`. This is the user's newest active save from any source, matching legacy `last_id` (README D12). An archived item is never a target.
  - `AppendNote :exec`: `update app.items set note = case when coalesce(note,'') = '' then $2 else note || E'\n' || $2 end, updated_at = now() where id = $1 and record_status = 'active'`.

**Decision order** in `Handle`:
1. `!in.Private` → `""`. Group chats are ignored: no reply, no save, no link (README D12).
2. `/start <code>` → `RedeemLinkCode` in `WithSystem`.
   - A user returned → `"Linked to your snipple account.\n\n" + helpText`, and log `telegram_linked` with `user_id`.
   - NULL → `"That code is wrong or expired. Get a new one in snipple: Settings → Telegram."`
3. `UserForChat(in.ChatID)` in `WithSystem`. When NULL → `linkText` = `"This chat isn't linked to a snipple account yet.\nOpen snipple → Settings → Telegram → Link Telegram, then tap the link or send me the code.\n" + cfg.WebAppURL()`. That covers every input, links included. Nothing is saved for strangers.
4. A command:
   - `/find` with no argument → `"Usage: /find <what you remember>"`.
   - `/find <q>` → `searcher.Search(ctx, uid, ports.SearchParams{Query: q, Mode: cfg.Search.DefaultMode, Limit: 3})`. Each result renders as `"n. <title or url>\n<url>"`, joined with `\n`. No results → `"Nothing found"`.
   - `/remind` → L3-06.
   - Anything else, including `/start` with no code → `helpText`.
   - A command never becomes a note.
5. URLs present → call `progress()`, then for each URL in order:
   - `reg.Parse(u)` (`*sources.Registry`, A-08) fails → `"Can't save that link: <url>"`. The platform and canonical form are `SaveURL`'s job; the handler only screens out links that can't be saved.
   - Otherwise `saver.SaveURL(ctx, uid, ports.SaveRequest{Post: sources.SavedPost{URL: u}, Source: "telegram"})`. The reply is:
     - `Duplicate && !Requeued` → `"Already saved: <Title or url>"`.
     - `Requeued` → `"Trying again: <url>"`.
     - New → `"Saved: <url>"`.
     - Error → `"Something went wrong saving <url>, try again"`, logged as `telegram_save_failed` with `user_id` and the redacted error. One bad link never loses the rest.
   - Replies are joined with `"\n\n"`.
6. Plain text → `LastItem`.
   - None → `"No saves yet. Send me a link first."`
   - Otherwise `AppendNote`, and in the same transaction `rc.InsertTx(ctx, tx, jobs.Reembed{UserID: uid, ItemIDs: []uuid.UUID{id}}, nil)`, because the note is part of the embedded text (architecture pipeline step 5). Reply `"Note added to: <title>"`.
7. A `recover` around steps 3-6 turns a panic into `"Something went wrong saving that, try again"`, but only once the chat resolved to a user. Strangers never get it. Log `telegram_update_failed`, and call `CaptureError(ctx, err, {"component": "telegram_handler"})`.

Every call logs one `telegram_update` event with `user_id` (when linked), `kind` (`start|find|remind|links|note|help|unlinked|ignored`), `links` (count) and `duration_ms`.

- [ ] **Step 1: Failing tests** (`testdb`, `portstest.FakeSaver`, `portstest.FakeSearcher`; user A linked to chat 42). Ported cases keep the legacy names:
  - `TestStrangerGetsOnlyLinkText`: an unlinked chat sending `https://x.com/a/status/1` → reply starts `"This chat isn't linked"`; the saver has 0 calls; `progress` was not called.
  - `TestStartWithCodeLinks` and `TestStartBadCode`, with the exact replies above.
  - `TestGroupChatIgnored` (table): `Private:false` from linked user 42 with each of `/find x`, `https://a.com/1`, `a plain note`, `/start ABCD2345` (a live code), and `/remind 1` → every reply is `""`. The saver and searcher have 0 calls, no note is written, no reminder exists, `progress` was not called, and the code is still unredeemed.
  - `TestFindReturnsTop3WithLinks`: the fake returns 5 items titled `Stripe pricing i` → 6 lines. `lines[0]` starts `"1. Stripe pricing"`, `lines[1]` starts `"https://example.com/"`. The searcher got `Mode == "hybrid"` and `Limit == 3`.
  - `TestFindNoResults` → `"Nothing found"`. `TestFindUsage`: the reply contains `/find`.
  - `TestHelp`: `/start` → `helpText`. `TestUnknownCommandsAndBotname`: `/find@snipple_bot stripe` → starts `"1. "`; `/settings` → `helpText`; `/settings` leaves the note unchanged.
  - `TestSavesEveryLinkInAMessage`: the saver records `Post.URL` values `[a.com/1, b.com/2, c.com/3]`, each with `Source == "telegram"` and every other `Post` field empty; the reply is `"Saved: https://a.com/1\n\nSaved: https://b.com/2\n\nSaved: https://c.com/3"`; `progress` was called once.
  - `TestDuplicateReply`: `SaveResult{Duplicate: true, Title: "Thing"}` → `"Already saved: Thing"`.
  - `TestOneBadLinkDoesNotStopTheOthers`: the saver errors for `bad.com` → `"Something went wrong saving https://bad.com/x, try again\n\nSaved: https://good.com/y"`.
  - `TestUnsaveableLink`: `http://localhost:8080/x` → `"Can't save that link: http://localhost:8080/x"` and 0 saver calls.
  - `TestPlainTextBecomesNoteOnLastSave`: an item titled `Thing` → `"Note added to: Thing"`. The note is `"from the podcast"`; a second note gives `"from the podcast\nsecond"`; a `reembed` job is inserted.
  - `TestNoteWithoutSaves` → contains `"No saves yet"`.
  - `TestPanicRepliesOnlyToLinked`: a saver that panics → linked chat gets `"Something went wrong saving that, try again"`; an unlinked chat gets `linkText`.
  - `TestIsolationNoteOnlyOwnItems`: B has a newer item than A → A's note lands on A's item.
  - `TestArchivedNewestItemSkippedForNote`: A has item `Old` (active) and a newer item `New` (archived) → `"Note added to: Old"`, and `New`'s note is unchanged. If every item is archived → `"No saves yet. Send me a link first."`
- [ ] **Step 2:** `go test ./internal/telegram/ -run 'Stranger|Start|Group|Find|Help|Unknown|Saves|Duplicate|Bad|Unsaveable|Note|Panic|Isolation|Archived' -count=1` → FAIL.
- [ ] **Step 3:** Implement. **Step 4:** PASS.

**Done when:** the Step 2 command passes.

---

### L3-06: `/remind <days>`

Depends on: L3-05 · Blocks: L3-10 · Parallel with: L3-07, L3-08 · Size: 1.5 h · Features: F13

**Files**
- Create `server/internal/telegram/remind.go`, `server/internal/telegram/remind_test.go`.
- Modify `server/internal/telegram/queries.sql` (`InsertReminder :one` returning `id, due_at`; `UserTimezone :one`).

**Interfaces:** `(*Handler) remind(ctx, uid uuid.UUID, arg string) string`, called from `Handle` for `/remind`.
- `arg` must parse as an integer from 1 to 365, the same range as `createReminder`. Otherwise reply `"Usage: /remind <days> (1-365)"`.
- In one `WithUser` transaction:
  - `LastItem`. None → `"No saves yet. Send me a link first."`
  - `InsertReminder(user_id, item_id, due_at = now() + days × 24h)`.
  - `rc.InsertTx(ctx, tx, jobs.SendReminder{UserID: uid, ReminderID: id}, &river.InsertOpts{ScheduledAt: dueAt})`.
- After the commit: `Track(ctx, uid, "reminder_set", map[string]any{"source": "telegram"})`.
- Reply `"I'll remind you about <title> on <Mon 2 Jan>."`. The date is formatted in `users.timezone` (`time.LoadLocation`, UTC if loading fails). Lane 6 does the sending.

- [ ] **Step 1: Failing tests:**
  - `TestRemindCreatesReminderAndJob`: `/remind 3` → one `app.reminders` row for A's last item, with `due_at` within 2 s of now + 72 h. A `river.river_job` row exists with `kind = 'send_reminder'`; decoding its args into `jobs.SendReminder` gives that `ReminderID`; `scheduled_at == due_at`. The tracker recorded exactly one `reminder_set` with props `{source: telegram}`.
  - `TestArchivedNewestItemSkippedForRemind`: the newest item is archived → the reminder's `item_id` is the newest active item.
  - `TestRemindUsageTracksNothing`: a usage error → 0 `Track` calls.
  - `TestRemindUsage`: `/remind`, `/remind 0`, `/remind 366`, `/remind soon` → the usage text, and no rows.
  - `TestRemindNoSaves` → `"No saves yet. Send me a link first."`
  - `TestRemindDateInUserTimezone`: user timezone `Asia/Kolkata`, clock fixed at `2026-12-13T20:00:00Z`, `/remind 1` → the reply contains `"Tue 15 Dec"`. In Kolkata the due time is 01:30 on the 15th. The clock comes from `h.now`.
- [ ] **Step 2:** FAIL. **Step 3:** Implement. **Step 4:** PASS.

**Done when:** `cd server && go test ./internal/telegram/ -run Remind -count=1` passes.

---

### L3-07: Long-poller (`app.Background`) and end-to-end bot tests

Depends on: L3-03, L3-05 · Blocks: L3-10 · Parallel with: L3-06, L3-08, L3-09 · Size: 3 h · Features: F01

**Files**
- Create `server/internal/telegram/poller.go`, `server/internal/telegram/poller_test.go`.
- Modify `server/internal/telegram/module.go`.

**Interfaces**
- `newPoller(cfg *config.Configuration, h *Handler, s *Sender, logger *zap.Logger) app.Background`. Provided into group `"background"`. Only `app.WorkerModule` consumes that group, so fx never builds the poller in api mode. Tests use `newPollerWithURL(..., serverURL string)`.
- `Start(ctx)`:
  - Token empty → log `telegram_bot_off` and return nil.
  - Otherwise build a receive-only `bot.New(token, bot.WithSkipGetMe(), [bot.WithServerURL(url) when set], bot.WithDefaultHandler(p.onUpdate), bot.WithErrorsHandler(p.onError), bot.WithAllowedUpdates(bot.AllowedUpdates{"message"}), bot.WithNotAsyncHandlers())`. Receiving is snipple-specific, so it stays in the domain package; every reply goes out through `*Sender` and the block.
  - Start `go b.Start(pollCtx)`. `pollCtx` comes from `context.Background()` with its own cancel, not from fx's start context, which has a timeout.
  - Log `telegram_poller_started`.
  - `WithNotAsyncHandlers` keeps updates in order, so a note typed right after a link lands on that link, as the legacy single loop did. Saves are a DB insert plus an enqueue, so this is fast. **shortcut:** a slow `/find` (rerank) delays other chats' updates by a few seconds. Switch to per-chat ordering if there are more than ~50 active chats.
- `Stop(ctx)`: cancel `pollCtx` at once. Every request and every backoff wait uses that context, so the open long poll aborts at once instead of running out its timeout, and the deploy overlap stays short. Then wait for the `b.Start` goroutine or for `ctx` to end.
- `onUpdate(ctx, b, u)`:
  - Skip when `u.Message == nil`, `From == nil`, or `messageText == ""`.
  - Build `Incoming{ChatID: m.Chat.ID, FromID: m.From.ID, Private: m.Chat.Type == models.ChatTypePrivate, Text}`.
  - `reply := h.Handle(ctx, in, func(){ _ = s.SendToChat(ctx, chat, "Saving...") })`. A failed progress note is logged as `telegram_send_failed` and ignored: the save matters more.
  - If `reply != ""`, send it. A send failure is logged with the redacted error.
- **409 Conflict** (another poller is active, normally the old worker during a Kamal deploy):
  - The poller passes `bot.WithHTTPClient(pollTimeout, &conflictClient{...})`. That is a thin wrapper around `*http.Client`, with `Do(*http.Request) (*http.Response, error)`.
  - When a `getUpdates` response is 409, the wrapper sets an atomic `conflict` flag and raises its delay: 5 s, doubling, up to a 60 s cap, each with ±20 % jitter from `math/rand/v2`.
  - Before the next `getUpdates` it waits that delay in a `select` on the timer and `req.Context().Done()`.
  - Any non-409 response resets the delay and clears the flag.
  - Test fields: `base`, `cap`, and a `waits []time.Duration` recorder.
  - The library's own ≤5 s backoff runs on top of this; that's harmless.
- `onError(err)`: when the wrapper's `conflict` flag is set, log `telegram_poll_conflict` at `warn` with `wait_ms`, and no `CaptureError`. An overlap during a deploy is expected, not a failure. Otherwise log `telegram_poll_failed` at `error` level with `error = strings.ReplaceAll(err.Error(), token, "<token>")`. Also `CaptureError` the redacted error with `{"component": "telegram_poller"}`, at most once per minute so an outage doesn't flood PostHog. A redaction test asserts the captured error has no token either.
- **Backoff:** v1.31.1's `getUpdates` loop already backs off, from 100 ms doubling to a 5 s cap, honours `retry_after` on a 429, and resets after a good batch. We rely on that instead of porting legacy `_loop`'s 2 s → 60 s schedule. At most 12 calls a minute during an outage is harmless, and the tests below pin recovery instead of exact sleeps.

- [ ] **Step 1: Failing tests** (`telegramtest` from L3-03, serving both the poller and the block's `Config.ServerURL`; the poller is started and stopped in each test; `testdb` user linked to chat 1, `FakeSaver`). Ported from the `_loop` tests:
  - `TestLoopSendsProgressThenReply`: update `https://a.com/ok` → the fake's `Sent()` texts are `["Saving...", "Saved: https://a.com/ok"]`, in order.
  - `TestLoopSurvivesFailedProgressNote`: `FailNext("sendMessage", 500, "", 0)` → sent is `["Saved: https://a.com/ok"]` and the saver has 1 call.
  - `TestLoopReportsErrorsAndContinues`: two updates; the saver panics on `boom` → sent is `["Saving...", "Something went wrong saving that, try again", "Saving...", "Saved: https://a.com/ok"]`.
  - `TestLoopNeverRepliesToStrangersEvenOnError`: from an unlinked chat 999 with a panicking saver → sent is exactly `[linkText]`, and no error text.
  - `TestPollConflictBacksOffQuietly`: `FailNext("getUpdates", 409, "Conflict: terminated by other getUpdates request", 0)` three times, then one queued update; the wrapper uses `base` 10 ms and `cap` 60 ms.
    - The update's reply arrives.
    - The recorded `waits` are 3 values, each within ±20 % of 10, 20 and 40 ms.
    - There are 3 `telegram_poll_conflict` warn entries, 0 `error`-level entries, and 0 `CaptureError` calls.
    - Pin the production defaults in the same test: `newConflictClient().base == 5*time.Second` and `.cap == 60*time.Second`.
  - `TestStopCancelsLongPollAtOnce`: `HoldPolls(30*time.Second)`; start the poller, wait for the first `getUpdates`, then `Stop` → it returns within 1 s, and the fake saw the request's context cancelled.
  - `TestPollRecoversAfterErrors`: `getUpdates` fails 3 times with 502, then returns one update → its reply arrives within 3 s, and there are 3 `telegram_poll_failed` log entries (zap `observer`).
  - `TestErrorsHandlerRedactsToken`: `p.onError(fmt.Errorf("x https://api.telegram.org/bot%s/getUpdates", tok))` → the log entry contains `<token>` and not `tok`. Also run with the server URL pointing at a closed port: no log entry contains the token.
  - `TestNoMessageTextInLogs`: after a link update and a note update, no log field contains `a.com` or the note text.
  - `TestLoopIgnoresGroupChat`: an update with `chat.type = "group"` from linked user 1 containing `https://a.com/x` → the fake's `Sent()` is empty and the saver has 0 calls.
  - `TestBotOffStartsNothing`: token `""` → `Start` returns nil and the fake got 0 requests.
- [ ] **Step 2:** `go test ./internal/telegram/ -run 'Loop|Poll|Stop|ErrorsHandler|NoMessageText|BotOff' -count=1` → FAIL.
- [ ] **Step 3:** Implement. **Step 4:** PASS. `go test ./cmd/snipple/ -run TestModesResolve` stays green.

**Done when:** both commands pass.

---

### L3-08: `telegram_item_ready` worker ("ready" reply with related saves)

Depends on: L3-03 · Blocks: L3-10 · Parallel with: L3-05, L3-06, L3-07, L3-09 · Size: 2 h · Features: F01, F14

**Files**
- Create `server/internal/telegram/ready.go`, `server/internal/telegram/ready_test.go`.
- Modify `server/internal/telegram/queries.sql` (`ItemForReply :one`: `select id, url, title, summary, tags, status, error, processed_at from app.items where id = $1 and record_status = 'active'`).
- Modify `server/internal/telegram/module.go` (an `app.WorkerReg` into group `"workers"`).

**Interfaces**
- `type readyWorker struct { river.WorkerDefaults[jobs.TelegramItemReady]; ... }`.
- `Work(ctx, job *river.Job[jobs.TelegramItemReady]) error`:
  - `ItemForReply` inside `WithUser(args.UserID)`. No row (deleted, or another user's id) → return nil.
  - Build the text with `readyText`, then `SendToUser`.
  - `sent == false` → nil.
  - An error → return it. River retries, and `jobs.TelegramItemReady` already sets `MaxAttempts` 5 (A-07), so a stale "ready" reply is dropped without extra code.
- `readyText(it dbgen.ItemForReplyRow, related []contract.ItemCard) string`. Every link comes from DB rows, never from model text.
  - `ready`: `<title or url>\n<summary>\n#tag1 #tag2`. Empty lines are dropped; spaces in tags become `_`. Then, when `related` is not empty, add `"\n\nRelated:\n" + "n. <title or url>\n<url>"` lines. `related = searcher.Related(ctx, uid, itemID, 3)`. When `Related` errors, the reply goes without the related part and `telegram_related_failed` is logged.
  - `blocked`: the `ready` body when a title exists, else `<url>` alone (Lane 2 enqueues this job for a text-less block too), then `"\n\nCouldn't download the post itself, so it's searchable by its link and caption. Reply with a note to add context."`
  - `failed` with `processed_at` NULL (Lane 2 ended it at fetch: gone, private, unsupported URL, or 3 attempts used; Lane 2 enqueues this job): `"Couldn't fetch <url>: <error, first 200 runes>. The post may be deleted, private or unsupported. The link is kept; reply with a note to add context."`
  - `failed` after processing (Lane 1): `"Saved <url>, but could not read it: <error, first 200 runes>. To add context, reply with a note."` This is legacy's wording plus the URL, since the reply now arrives later.
  - `over_quota`: `"Saved <url>, but you've used this month's processing allowance, so it isn't summarised yet. It will be when your allowance resets or you upgrade."`
  - `needs_retry` (Lane 1 enqueues this job for it too): `"Saved <url>, but couldn't summarise it yet. It's searchable by its caption; send it again to retry."` Sending the same link again requeues it, per the lifecycle row `failed`/`needs_retry`/`blocked` → `queued`.
  - Any other status (`queued`, `fetching`, `processing`) → no message, return nil.

- [ ] **Step 1: Failing tests** (`testdb` items inserted as owner, `FakeSearcher`, `telegramtest`):
  - `TestReadyReplyFormat`: title `T`, summary `S`, tags `{recipe, quick dinner}`, 2 related cards → exactly `"T\nS\n#recipe #quick_dinner\n\nRelated:\n1. R1\nhttps://r/1\n2. R2\nhttps://r/2"`.
  - `TestReadyNoRelated`: no `Related:` section.
  - `TestReadyBlocked`, `TestReadyBlockedNoText` (no title → `"<url>\n\nCouldn't download…"`), `TestReadyFailed`, `TestReadyFetchFailed` (`processed_at` NULL, error `gone` → the "Couldn't fetch" text containing `gone`), `TestReadyOverQuota`, `TestReadyNeedsRetry`: exact texts as above.
  - `TestReadyProcessingSendsNothing`: status `processing` → 0 sends, nil error.
  - `TestReadyUnlinkedUserNoError`: nil error and 0 requests.
  - `TestReadySendErrorRetries`: the fake returns 500 → `Work` returns a non-nil error.
  - `TestIsolationReadyOtherUsersItem`: args `{UserID: A, ItemID: B's item}` → 0 sends, nil error.
  - `TestArchivedItemNoReadyReply`: a `ready` item archived before the job runs → 0 sends, nil error.
- [ ] **Step 2:** `go test ./internal/telegram/ -run 'Ready|Isolation|Archived' -count=1` → FAIL.
- [ ] **Step 3:** Implement. **Step 4:** PASS.

**Done when:** the Step 2 command passes.

---

### L3-09: `ops_alerts` periodic job

Depends on: L3-03 · Blocks: L3-10 · Parallel with: L3-05 … L3-08 · Size: 2.5 h · Features: operator alerts

**Files**
- Create `server/internal/ops/alerts.go`, `server/internal/ops/alerts_test.go`.
- Modify `server/internal/ops/queries.sql` (`SpendToday :one`: `select coalesce((select usd_micros from app.ai_spend where day = (now() at time zone 'utc')::date), 0)::bigint`).
- Modify `server/internal/ops/module.go`.

**Interfaces**
- `type metrics struct { Available int64; Finished, Discarded int64; SpendMicros int64 }`.
- `readMetrics(ctx, pool) (metrics, error)`. It runs inside `db.WithSystem`, with the River counts as raw `tx.QueryRow`. River's tables are created by `rivermigrate`, not goose, so sqlc can't see them.
  ```sql
  select count(*) filter (where state = 'available'),
         count(*) filter (where state in ('completed','discarded') and finalized_at > now() - interval '1 hour'),
         count(*) filter (where state = 'discarded' and finalized_at > now() - interval '1 hour')
  from river.river_job
  ```
- `evaluate(m metrics, budgetUSD float64) []alert`, with `type alert struct{ Kind, Text string }`. Thresholds (planner's choice):

  | Kind | Fires when | Text |
  |---|---|---|
  | `queue_depth` | `Available > 500` | `snipple alert: 812 jobs waiting (threshold 500)` |
  | `failure_rate` | `Finished >= 20 && Discarded*10 > Finished` (over 10 %) | `snipple alert: 7 of 50 jobs failed in the last hour (14%)` |
  | `spend_80` | `SpendMicros >= 0.8 × budget × 1e6` and below 100 % | `snipple alert: AI spend today $4.10 of $5.00 (82%)` |
  | `spend_100` | `SpendMicros >= budget × 1e6` | `snipple alert: AI spend today $5.02 reached the $5.00 budget; AI jobs wait until 00:00 UTC` |

  Why these numbers: imports enter River only a few at a time through `import_tick`, so more than 500 available jobs means the workers are stuck, not busy. "Failed" means discarded after all retries. The 20-job floor stops one failure in a quiet hour from paging.
- `type alerter struct { n notifier; chatID int64; last map[string]time.Time; mu sync.Mutex; now func() time.Time; ... }`, where `notifier interface{ Send(context.Context, notify.Recipient, notify.Message) (notify.Outcome, error); Enabled() bool }`. fx supplies the block's `*tgnotify.Sender` (`pkg/notify/telegram`), so `ops` never imports `internal/telegram`.
- `type opsWorker struct{ river.WorkerDefaults[jobs.OpsAlerts]; a *alerter; pool *pgxpool.Pool; cfg *config.Configuration }`. `Work`:
  1. `readMetrics`, then `evaluate(m, cfg.AI.DailyBudgetUSD)`.
  2. For each alert not sent within the last 1 h: always log `ops_alert` (warn) with `kind` and the numbers, and `CaptureError(ctx, fmt.Errorf("ops alert %s", kind), {"kind": kind})`. That way PostHog also sees it when no chat is set.
  3. Then, if `chatID != 0 && n.Enabled()`, call `n.Send(ctx, notify.Recipient{Channel: "telegram", Address: strconv.FormatInt(chatID, 10)}, notify.Message{Body: text})`; any outcome other than `delivered` counts as a failed send. Record `last[kind]` only after a successful send, or after logging when sending is off, so a failed send is tried again next run.
  4. A send failure or a `readMetrics` error is logged and goes to `CaptureError` with `{"component": "ops_alerts"}`. The job returns nil, so a periodic job never piles up retries.
- Module: `WorkerReg` for `opsWorker`, plus `[]*river.PeriodicJob{river.NewPeriodicJob(river.PeriodicInterval(5*time.Minute), func() (river.JobArgs, *river.InsertOpts) { return jobs.OpsAlerts{}, nil }, &river.PeriodicJobOpts{RunOnStart: true})}`, provided with `fx.ResultTags(`group:"periodic,flatten"`)`. Without `flatten`, the slice is silently ignored. Phase A's `TestWorkerPeriodicKinds` checks that `ops_alerts` is registered.

- [ ] **Step 1: Failing tests:**
  - `TestEvaluateThresholds` (table): `Available` 500 → none; 501 → `queue_depth`. `Finished` 19 with `Discarded` 19 → none; 50/5 → none; 50/6 → `failure_rate`. Budget 5 with spend $3.99 → none; $4.00 → `spend_80`; $5.00 → `spend_100` only. The exact text for 812 jobs is as in the table.
  - `TestAlertDedupeOneHour` (fake sender, fake clock): the same kind at t0, t0 + 59 min and t0 + 61 min → 2 sends.
  - `TestAlertRetriesAfterFailedSend`: the first send errors → the next run sends again.
  - `TestAlertLogOnlyWhenChatZero`: `chatID = 0` → 0 sends and 1 `ops_alert` log entry.
  - `TestReadMetricsDeltas` (`testdb`): insert 3 available jobs with an insert-only River client, mark 2 as `discarded` with `finalized_at = now()` through `Env.Owner`, and upsert +1,000,000 µ$ into today's `ai_spend` → `Available` grew by ≥ 1, `Discarded` by ≥ 2, and `SpendMicros` by ≥ 1,000,000. Deltas are used because the database is shared with other tests.
- [ ] **Step 2:** `go test ./internal/ops/ -count=1` → FAIL.
- [ ] **Step 3:** Implement. **Step 4:** PASS. `TestModesResolve` stays green.

**Done when:** `cd server && go test ./internal/ops/ ./cmd/snipple/ -count=1` passes.

---

### L3-10: Lane done check and the C-07 cutover runbook

Depends on: L3-02, L3-06, L3-07, L3-08, L3-09 · Blocks: C-01 (merge), C-07 · Size: 1 h · Features: F01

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
  | `test_backoff_doubles_caps_and_resets` | `TestPollRecoversAfterErrors` (library backoff, L3-07) |
  | `test_token_redacted_from_logs`, `_from_update_traceback` | `TestErrorsHandlerRedactsToken`, `TestNoMessageTextInLogs` |
  | `test_loop_reports_errors_and_survives_failed_progress_note` | `TestLoopReportsErrorsAndContinues`, `TestLoopSurvivesFailedProgressNote` |
  | `test_loop_never_replies_to_strangers_even_on_error` | `TestLoopNeverRepliesToStrangersEvenOnError` |
  | `test_load_env_*` | Not ported: Viper config replaces `.env` loading (A-02) |
  | (reply cap `MAX_REPLY`) | `TestSendCapsLength`, `TestCapReplyUTF16` |

- [ ] **Step 2:** Run `cd server && go test ./pkg/notify/telegram/... ./internal/telegram/... ./internal/ops/... -count=1 && go test ./cmd/snipple/ -run TestModesResolve && go test ./internal/... -run 'Isolation|Archived' -count=1 && go test ./internal/db/ -run TestQueriesFilterArchived && golangci-lint run ./pkg/notify/...` → all PASS.
- [ ] **Step 3: Manual smoke with a test bot.** Use a separate token from @BotFather, never the production one.
  - Run `TELEGRAM_BOT_TOKEN=<test> TELEGRAM_BOT_USERNAME=<test_bot> bun run up`, then sign in on the local web app and call `POST /v1/telegram/link-code`.
  - Open the `deep_link` → "Linked…".
  - Send two links → "Saving..." and two "Saved:" lines.
  - Send `/find <word>`, a plain note, and `/remind 1` → each replies as specified.
  - With Lane 1 merged, wait for the "ready" reply; before that, the fake covers it.
  - Run `docker compose -f deploy/compose.yaml logs worker | grep -c '<test token>'` → `0`.

**Verified later, not here:**
- C-01 Step 5: README path "Telegram link → save → ready reply with related saves → `/find`" on staging, with a test token.
- C-03 Path 3: the same path on production, plus `/remind 1` showing in the app.
- C-03 Path 6: the digest arrives on Telegram.
- C-04 Step 4: `ops_alerts` fires with `AI_DAILY_BUDGET_USD=0.000001`.
- C-07: the production cutover below.

**C-07 cutover steps** (Lane 3 owner, after C-04):
1. **Pre-flight.** C-01 Step 5 passed on staging with the test token. Infisical `prod` has `TELEGRAM_BOT_TOKEN` (worker), `TELEGRAM_BOT_USERNAME` (api and worker; the api needs it for `deep_link` and `/v1/config`), and `OPERATOR_TELEGRAM_CHAT_ID`.
2. **Stop the Python bot** wherever it runs (`pkill -f snipple.bot`, or its systemd unit or tmux pane). Then check:
   - `curl -s https://api.telegram.org/bot$TOKEN/getWebhookInfo` → `"url":""`.
   - `curl -s "https://api.telegram.org/bot$TOKEN/getUpdates?timeout=0&limit=1"` → `"ok":true`. A `409 Conflict` means another poller is still running; find it before going on. Omitting `offset` leaves pending updates unconfirmed.
3. **Start the Go poller.** Run `infisical run --env=prod -- docker compose up -d api worker`. Then:
   - `docker compose ps worker` shows exactly one container.
   - `docker compose logs worker | grep telegram_poller_started` matches.
   - `telegram_poll_conflict` lines stop within 2 min (the Python bot is stopped, so none should appear at all).
4. **Link the owner.** In the web app go to Settings → Telegram → Link Telegram and tap the link → "Linked to your Snipple account." Messages the owner sent while the bot was switching arrive now as an unlinked chat and get linking instructions; resend them. The old bot's data stays in `data/savebench.db` and is not imported (D3).
5. **Smoke.** Send a link → "Saving...", "Saved: …", and later the ready reply; the item shows in the web app. Then `/find`, a note, and `/remind 1`. Confirm `grep -c "$TOKEN"` over the worker logs is 0.
6. **Rollback** (only if step 5 fails):
   - Set `TELEGRAM_BOT_TOKEN=` (empty) for the worker; `docker compose up -d worker` logs `telegram_bot_off`.
   - Restart the Python bot.
   - The Python bot's SQLite data was never touched.
7. Then continue with C-07 Steps 3-4 (move the Python code to `legacy/python/`, open the follow-up issue).

**Done when:** the Step 2 command passes, and the Step 3 smoke shows every reply with 0 token matches in the logs.

## Contract changes requested

None. Notes on the edges:
- The Bot API base URL is injected only in tests, through unexported constructors, so it is not a config key.
- `telegram_disabled` is an error-code string passed through `contract.Err`.
- `fx.As(fx.Self())` is added inside Lane 3's own module.

## Decisions (README D12)

The user chose both of these on 2026-12-13.

1. **Notes and `/remind` attach to the newest save from any source,** by `saved_at` (legacy `last_id`). The reply names the title, so a wrong target is visible. Only active items count (decision 37). Pinned by `TestPlainTextBecomesNoteOnLastSave`, `TestIsolationNoteOnlyOwnItems`, `TestArchivedNewestItemSkippedForNote`, `TestRemindCreatesReminderAndJob` and `TestArchivedNewestItemSkippedForRemind`.
2. **Private chats only.** In a group the bot replies nothing and saves nothing. That covers `/start <code>`, `/find@botname`, links and plain text, even from a linked user. Pinned by `TestGroupChatIgnored` (L3-05) and `TestLoopIgnoresGroupChat` (L3-07).
