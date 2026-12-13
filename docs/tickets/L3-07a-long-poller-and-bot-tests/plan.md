# L3-07a: Long-poller (`app.Background`) and end-to-end bot tests Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Long-poller (`app.Background`) and end-to-end bot tests

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-3-telegram-legacy.md](../../plans/lane-3-telegram-legacy.md) ("Global Constraints" apply to this ticket).

---

### L3-07a: Long-poller (`app.Background`) and end-to-end bot tests (split from L3-07)

Depends on: L3-03a, L3-03b, L3-05a, L3-05b · Blocks: L3-07b, L3-10 · Parallel with: L3-06, L3-08, L3-09 · Size: 2 h · Features: F01

**Files**
- Create `server/internal/service/telegram/poller.go`, `server/internal/service/telegram/poller_test.go`.
- Modify `server/internal/app/services.go`.

**Interfaces**
- `newPoller(cfg *config.Configuration, h *Handler, s *Sender, an *analytics.Client, logger *zap.Logger) app.Background` returns `newPollerWithURL(cfg, h, s, an, logger, "")`. Provided with adding `newPoller` to `provideBackground` (`internal/app/services.go`). Only `app.WorkerModule` consumes that group, so fx never builds the poller in api mode. `*Handler` (L3-05a) and `*Sender` (L3-03b) are already provided there.
- `newPollerWithURL(cfg *config.Configuration, h *Handler, s *Sender, an *analytics.Client, logger *zap.Logger, serverURL string) *poller`. `""` means the library default URL. Tests call it with `api.URL()` and get the concrete `*poller`, so they can overwrite fields before `Start`.
- `type poller struct { cfg *config.Configuration; h *Handler; s *Sender; tr tracker; logger *zap.Logger; serverURL string; now func() time.Time; mu sync.Mutex; lastCapture time.Time; cancel context.CancelFunc; done chan struct{} }`. `tr` holds `an` behind L3-05a's `tracker` interface; `now` defaults to `time.Now`.
- `Start(ctx)`:
  - Token empty → log `telegram_bot_off` and return nil.
  - Otherwise build a receive-only `bot.New(token, bot.WithSkipGetMe(), [bot.WithServerURL(url) when set], bot.WithDefaultHandler(p.onUpdate), bot.WithErrorsHandler(p.onError), bot.WithAllowedUpdates(bot.AllowedUpdates{"message"}), bot.WithNotAsyncHandlers())`. Receiving is snipple-specific, so it stays in the domain package; every reply goes out through `*Sender` and the block.
  - Start `go b.Start(pollCtx)`. `pollCtx` comes from `context.Background()` with its own cancel, not from fx's start context, which has a timeout.
  - Log `telegram_poller_started`.
  - `WithNotAsyncHandlers` keeps updates in order, so a note typed right after a link lands on that link, as the legacy single loop did. Saves are a DB insert plus an enqueue, so this is fast. **Known limit (state it in the PR):** a slow `/find` (rerank) delays other chats' updates by a few seconds. Switch to per-chat ordering if there are more than ~50 active chats.
- `Stop(ctx)`: cancel `pollCtx` at once. Every request and every backoff wait uses that context, so the open long poll aborts at once instead of running out its timeout, and the deploy overlap stays short. Then wait for the `b.Start` goroutine or for `ctx` to end.
- `onUpdate(ctx, b, u)`:
  - Skip when `u.Message == nil`, `From == nil`, or `messageText == ""`.
  - Build `Incoming{ChatID: m.Chat.ID, FromID: m.From.ID, Private: m.Chat.Type == models.ChatTypePrivate, Text}`.
  - `reply := h.Handle(ctx, in, func(){ _ = s.SendToChat(ctx, chat, "Saving...") })`. A failed progress note is logged as `telegram_send_failed` and ignored: the save matters more.
  - If `reply != ""`, send it. A send failure is logged with the redacted error.
- `onError(err)`: log `telegram_poll_failed` at `error` level with `error = strings.ReplaceAll(err.Error(), token, "<token>")`. Also `p.tr.CaptureError` the redacted error (`errors.New(redacted)`) with `{"component": "telegram_poller"}`, but only when `p.now().Sub(p.lastCapture) >= time.Minute` (then set `lastCapture`, under `mu`), so an outage doesn't flood PostHog. A redaction test asserts the captured error has no token either. (The 409 branch, `telegram_poll_conflict`, is L3-07b.)
- **Backoff:** v1.31.1's `getUpdates` loop already backs off, from 100 ms doubling to a 5 s cap, honours `retry_after` on a 429, and resets after a good batch. We rely on that instead of porting legacy `_loop`'s 2 s → 60 s schedule. At most 12 calls a minute during an outage is harmless, and the tests below pin recovery instead of exact sleeps.

- [ ] **Step 1: proposed tests** (written only when asked, each justified in the PR) (`telegramtest` from L3-03a, serving both the poller and the block's `Config.ServerURL`; `s := NewSender(cfg, pool, tgSender, logger)` with `tgSender` from `tgnotify.New(tgnotify.Config{Token: tok, ServerURL: api.URL()})`; `p := newPollerWithURL(cfg, h, s, analytics.Nop(), logger, api.URL())`, then `p.tr = &recTracker{}`; the poller is started and stopped in each test; `testdb` user linked to chat 1, `FakeSaver` with `PanicOn: "https://a.com/boom"` where a test needs a panic). Ported from the `_loop` tests:
  - `TestLoopSendsProgressThenReply`: update `https://a.com/ok` → the fake's `Sent()` texts are `["Saving...", "Saved: https://a.com/ok"]`, in order.
  - `TestLoopSurvivesFailedProgressNote`: `FailNext("sendMessage", 500, "", 0)` → sent is `["Saved: https://a.com/ok"]` and the saver has 1 call.
  - `TestLoopReportsErrorsAndContinues`: two updates, `https://a.com/boom` then `https://a.com/ok`; the saver panics on the first → sent is `["Saving...", "Something went wrong saving that, try again", "Saving...", "Saved: https://a.com/ok"]`.
  - `TestLoopNeverRepliesToStrangersEvenOnError`: from an unlinked chat 999 with a panicking saver → sent is exactly `[linkText]`, and no error text.
  - `TestStopCancelsLongPollAtOnce`: `HoldPolls(30*time.Second)`; start the poller, wait for the first `getUpdates`, then `Stop` → it returns within 1 s, and `api.PollsCancelled() >= 1` within that second.
  - `TestPollRecoversAfterErrors`: `getUpdates` fails 3 times with 502, then returns one update → its reply arrives within 3 s, there are 3 `telegram_poll_failed` log entries (zap `observer`), and `recTracker.Errors` has exactly 1 entry `{"component": "telegram_poller"}` (the once-a-minute limit).
  - `TestErrorsHandlerRedactsToken`: `p.onError(fmt.Errorf("x https://api.telegram.org/bot%s/getUpdates", tok))` → the log entry contains `<token>` and not `tok`. Also run with the server URL pointing at a closed port: no log entry contains the token.
  - `TestNoMessageTextInLogs`: after a link update and a note update, no log field contains `a.com` or the note text.
  - `TestLoopIgnoresGroupChat`: an update with `chat.type = "group"` from linked user 1 containing `https://a.com/x` → the fake's `Sent()` is empty and the saver has 0 calls.
  - `TestBotOffStartsNothing`: token `""` → `Start` returns nil and the fake got 0 requests.
- [ ] **Step 2:** `go test ./internal/service/telegram/ -run 'Loop|PollRecovers|Stop|ErrorsHandler|NoMessageText|BotOff' -count=1` → FAIL.
- [ ] **Step 3:** Implement. **Step 4:** PASS. `go test ./cmd/snipple/ -run TestModesResolve` stays green.

**Done when:** `cd server && go test ./internal/service/telegram/ -run 'Loop|PollRecovers|Stop|ErrorsHandler|NoMessageText|BotOff' -count=1 && go test ./cmd/snipple/ -run TestModesResolve` passes.
