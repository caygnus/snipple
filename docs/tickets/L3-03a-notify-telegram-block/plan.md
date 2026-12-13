# L3-03a: Block `pkg/notifications/telegram` Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Block `pkg/notifications/telegram`

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-3-telegram-legacy.md](../../plans/lane-3-telegram-legacy.md) ("Global Constraints" apply to this ticket).

---

### L3-03a: Block `pkg/notifications/telegram` (split from L3-03)

Depends on: A-GATE · Blocks: L3-03b, L3-07a, L3-08, L3-09 · Parallel with: L3-01, L3-02, L3-04, L3-05a · Size: 2 h · Features: F01, sender

**Files**
- Block (create): `server/pkg/notifications/telegram/{telegram.go,README.md,telegram_test.go}` and `server/pkg/notifications/telegram/telegramtest/{fakeapi.go,fakeapi_test.go}`.
- Block (modify): `server/pkg/notifications/telegram/module.go`, A-07's empty skeleton that `cmd/snipple/modes.go` already lists in api and worker modes (as `notifications/fcm` is for L6-07).
- Domain (modify): `server/internal/service/telegram/module.go`, one provide for `tgnotify.Config`.

**Interfaces: the block** (package `telegram`; domain code imports it as `tgnotify`; no Snipple imports):
- `type Config struct{ Token, ServerURL string }`. An empty `Token` means disabled. An empty `ServerURL` means the library default, `https://api.telegram.org`.
- `New(c Config) (*Sender, error)`. Builds a `*bot.Bot` with `bot.New(c.Token, bot.WithSkipGetMe(), [bot.WithServerURL(c.ServerURL) when set])`, so it never needs the network at start. With no token it returns a disabled `*Sender`.
- `(*Sender) Enabled() bool`.
- `(*Sender) Send(ctx context.Context, to notifications.Recipient, m notifications.Message) (notifications.Outcome, error)`. This implements `notifications.Sender`.
  - `to.Channel` must be `"telegram"` and `to.Address` must parse as an int64 chat id. Otherwise → `(failed, error)` and nothing is sent.
  - Disabled → `(failed, ErrDisabled)`.
  - The text is `m.Title + "\n\n" + m.Body` when `Title` is set, else `m.Body`, cut with `CapText`. It goes through `SendMessage` with no `ParseMode`. `Data`, `AndroidChannel` and `ID` are ignored.
  - Outcomes: A-07 defines `type Outcome string` with no named constants, so the code returns the untyped strings `"delivered"`, `"gone"` and `"failed"`, which convert to `notifications.Outcome`.
  - Success → `delivered`.
  - `errors.Is(err, bot.ErrorForbidden)` → `(gone, nil)`. In a private chat every 403 is permanent until the user acts; that includes "bot was blocked by the user" and "user is deactivated".
  - Anything else (429, 5xx, transport) → `(failed, err)`. The error text has the token replaced by `<token>`, because the library masks the token only inside `*url.Error`.
- `CapText(s string) string` and `const MaxText = 4000`. Cuts at 4000 UTF-16 units without splitting a rune (count with `utf16.RuneLen`), matching legacy `MAX_REPLY` and staying under Telegram's 4096-unit limit.
- `var Module = fx.Module("notify-telegram", fx.Provide(New))`. Per the Phase A rule, it provides only the concrete `*telegram.Sender` and never `notifications.Sender`, so fx never sees two providers of one interface (Lane 6's block provides `*fcm.Sender`). Consumers take `*tgnotify.Sender` and keep it behind their own local interfaces. The mode list (A-07) owns `Module`; no Lane 3 module adds it a second time, or fx fails on a duplicate `*tgnotify.Sender`.
- The caller supplies `Config`: add `fx.Provide(func(cfg *config.Configuration) tgnotify.Config { return tgnotify.Config{Token: cfg.Telegram.BotToken} })` to `internal/service/telegram/module.go`. It lands here, not in L3-03b, because L3-09's `ops` also takes `*tgnotify.Sender` and waits only for this ticket.
- `golangci-lint`: A-01's `depguard` rule forbids one block importing another, but packages inside one block are fine (its plan names `pkg/notifications/fcm` → `pkg/notifications`), so `pkg/notifications/telegram` → `pkg/notifications` needs no exception.
- `telegramtest.New(t testing.TB, token string) *API` is an `httptest.Server` serving `/bot<token>/<method>`, exported so `internal/service/telegram` reuses it.
  - `getUpdates` returns updates queued with `QueueUpdates(...models.Update)` once. When the queue is empty, it waits 50 ms and returns `[]`.
  - `sendMessage` records `Sent{ChatID int64; Text string; HasParseMode bool}`. The body is read by `Content-Type`: `multipart/form-data` (what go-telegram/bot v1.31.1 sends) and `application/x-www-form-urlencoded` through `r.FormValue("chat_id")` / `r.FormValue("text")`, with `HasParseMode` true when the form has a `parse_mode` key; `application/json` by decoding `{chat_id int64; text string; parse_mode string}`, with `HasParseMode` true when `parse_mode != ""`.
  - Also: `FailNext(method string, status int, description string, retryAfter int)` (call it n times to fail the next n calls; a failed call is not recorded in `Sent()`), `HoldPolls(d time.Duration)` (an empty `getUpdates` waits in `select` on `time.After(d)` and `r.Context().Done()`, like a real long poll), `PollsCancelled() int` (how many held `getUpdates` ended because `r.Context().Done()` fired; an atomic counter), `Sent() []Sent`, `Calls(method string) int` and `URL() string`.
- README: what the block does, `Config`, outcomes, and how to run its tests.

- [ ] **Step 1: Failing block tests** (`pkg/notifications/telegram/telegram_test.go`, `telegramtest` only, no database):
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
  - `TestPollsCancelledCounts` (`telegramtest/fakeapi_test.go`): `HoldPolls(30*time.Second)`; a `GET <URL>/bot<token>/getUpdates` with a context cancelled after 50 ms returns a context error within 1 s, and `PollsCancelled() == 1`.
- [ ] **Step 2:** `go test ./pkg/notifications/telegram/... -run 'Send|CapReply|Disabled|PollsCancelled' -count=1` → FAIL.
- [ ] **Step 3:** Implement. **Step 4:** PASS, `golangci-lint run ./pkg/notifications/...` reports no `depguard` finding, and `go test ./cmd/snipple/ -run TestModesResolve` stays green.

**Done when:** `cd server && go test ./pkg/notifications/telegram/... -run 'Send|CapReply|Disabled|PollsCancelled' -count=1 && golangci-lint run ./pkg/notifications/... && go test ./cmd/snipple/ -run TestModesResolve` passes.
