# L3-03b: The `ports.TelegramSender` adapter Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** The `ports.TelegramSender` adapter

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-3-telegram-legacy.md](../../plans/lane-3-telegram-legacy.md) ("Global Constraints" apply to this ticket).

---

### L3-03b: The `ports.TelegramSender` adapter (split from L3-03)

Depends on: L3-01, L3-03a · Blocks: L3-07a, L3-08 · Parallel with: L3-02, L3-04, L3-05a, L3-05b · Size: 1 h · Features: F01, sender

**Files**
- Domain (create): `server/internal/service/telegram/sender.go`, `server/internal/service/telegram/sender_test.go`.
- Domain (modify): `server/internal/app/services.go`.

**Interfaces consumed from L3-03a:** `*tgnotify.Sender` (`Send`, `Enabled`), `tgnotify.New`, `tgnotify.Config` (already provided in `internal/app/services.go` by L3-03a), `telegramtest.New` (tests) (package `pkg/notifications/telegram`). From L3-01: `ChatForUser` (returns `pgtype.Int8`), `ClearChat`.

**Interfaces: the domain adapter** (`internal/service/telegram`)
- `type notifier interface{ Send(ctx context.Context, to notifications.Recipient, m notifications.Message) (notifications.Outcome, error); Enabled() bool }`.
- `NewSender(cfg *config.Configuration, pool *pgxpool.Pool, n *tgnotify.Sender, logger *zap.Logger) *Sender`. This is the frozen constructor name; its body is `return newSender(cfg, pool, n, logger)`.
- `newSender(cfg *config.Configuration, pool *pgxpool.Pool, n notifier, logger *zap.Logger) *Sender`. Tests call it with `fakeNotifier{enabled bool; outcome notifications.Outcome; err error; got []notifications.Recipient; msgs []notifications.Message}` (in `sender_test.go`).
- `(*Sender) SendToUser(ctx, userID uuid.UUID, text string) (sent bool, err error)`. It reads `ChatForUser` inside `WithUser(userID)`.
  - Not enabled, or `!chat.Valid` → `(false, nil)`.
  - Otherwise `Send(notifications.Recipient{Channel: "telegram", Address: strconv.FormatInt(chat.Int64, 10)}, notifications.Message{Body: text})`:
    - `delivered` → `(true, nil)`.
    - `gone` → `ClearChat`, log `telegram_chat_cleared` with `user_id` → `(false, nil)`.
    - `failed` → `(false, err)` so River retries.
- `(*Sender) SendToChat(ctx, chatID int64, text string) error`. Used for poller replies. `gone` and `failed` both return an error, which the poller logs.
- Module change: replace Phase A's stub provide `fx.Annotate(telegram.NewSender, fx.As(new(ports.TelegramSender)))` with `fx.Provide(fx.Annotate(NewSender, fx.As(fx.Self()), fx.As(new(ports.TelegramSender))))`, which also gives the poller `*Sender`. Do not add `tgnotify.Module()` (the A-07 mode list already has it; a second copy makes fx fail on a duplicate `*tgnotify.Sender`) or a `tgnotify.Config` provider (L3-03a added it).

- [ ] **Step 1: Failing adapter tests** (`internal/service/telegram/sender_test.go`, `testdb` plus `newSender` with `fakeNotifier`; `telegramtest` from L3-03a for `SendToChat`):
  - `TestSendToUserUnlinked` → `(false, nil)` and 0 sends.
  - `TestSendToUserBotOff` → `(false, nil)`.
  - `TestSendToUserSends` → `(true, nil)`; the recipient was `{telegram, "777"}` with `Body` equal to the text.
  - `TestSendToUserGoneClearsChat` → `(false, nil)` and `telegram_chat_id` is NULL.
  - `TestSendToUserFailedRetries` → an error, and the chat stays linked.
  - `TestRelinkStopsOldAccountMessages`: chat 777 moves from A to B via the redeem → `SendToUser(A) == (false, nil)` and `SendToUser(B) == (true, nil)`.
  - `TestSendToChatPostsToChatID` (the real block, not the fake notifier): `api := telegramtest.New(t, "123:T")`, `tgnotify.New(tgnotify.Config{Token: "123:T", ServerURL: api.URL()})`, `NewSender` with it → `SendToChat(ctx, 555, "hello")` returns nil and `api.Sent()` equals `[{ChatID: 555, Text: "hello", HasParseMode: false}]`. Then `api.FailNext("sendMessage", 403, "Forbidden: bot was blocked by the user", 0)` → `SendToChat(ctx, 555, "x")` returns a non-nil error (gone is an error here) and `api.Sent()` still has 1 entry.
- [ ] **Step 2:** `go test ./internal/service/telegram/ -run 'SendToUser|SendToChat|Relink' -count=1` → FAIL.
- [ ] **Step 3:** Implement. **Step 4:** PASS.

**Done when:** `cd server && go test ./internal/service/telegram/ -run 'SendToUser|SendToChat|Relink' -count=1 && go test ./cmd/snipple/ -run TestModesResolve` passes.
