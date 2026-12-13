# L6-07: `pkg/notifications/fcm` block Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `pkg/notifications/fcm` block

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-6-find-resurface.md](../../plans/lane-6-find-resurface.md) ("Global Constraints" apply to this ticket).

---

### L6-07: `pkg/notifications/fcm` block
Depends on: A-GATE · Blocks: L6-08b · Parallel with: L6-01 … L6-06 · Size: 1.5 h · Features: F13

This block implements Phase A's `notifications.Sender` (`pkg/notifications`) for FCM HTTP v1. It imports `pkg/notifications` (its own block's interface package; Phase A's depguard allows imports inside one block), the stdlib and `golang.org/x/oauth2`. It knows nothing about digests or items, and it doesn't log.

**Files:** create `server/pkg/notifications/fcm/{fcm.go,module.go,README.md,fcm_test.go}`.

**Interfaces:**
```go
type Config struct {
    ProjectID          string        // empty = disabled: New returns (nil, nil)
    ServiceAccountJSON []byte
    BaseURL            string        // default https://fcm.googleapis.com
    Timeout            time.Duration // default 10 s
    HTTPClient         *http.Client  // tests only; when set, used as is and no credentials are built
}
func New(cfg Config) (*Sender, error)
func (s *Sender) Send(ctx context.Context, to notifications.Recipient, m notifications.Message) (notifications.Outcome, error)
func Module() fx.Option { return fx.Module("notifications/fcm", fx.Provide(New)) } // provides *fcm.Sender (never notifications.Sender); the caller supplies Config
```
- `New`: empty `ProjectID` → `(nil, nil)`. `HTTPClient` non-nil → used as is, `ServiceAccountJSON` ignored. Every send runs under `context.WithTimeout(ctx, Timeout)` (default 10 s), whichever client is used, so `TestTimeout` holds with an injected client. Otherwise `New` uses `google.CredentialsFromJSONWithType(context.Background(), cfg.ServiceAccountJSON, google.ServiceAccount, "https://www.googleapis.com/auth/firebase.messaging")`, then `oauth2.NewClient` with `Timeout`. The token source caches and refreshes the access token. Empty or bad JSON → an error at start. `New` takes no `context.Context` (fx provides none), so `fcm.Module` resolves under `TestModesResolve`; the token itself is fetched lazily on the first send.
- `Send` needs `to.Channel == "fcm"` (any other value is an error) and posts to `<BaseURL>/v1/projects/<ProjectID>/messages:send`:
  ```
  {"message":{"token":to.Address,
    "notification":{"title":m.Title,"body":m.Body},
    "android":{"priority":"high","notification":{"channel_id":m.AndroidChannel,"tag":m.ID}},
    "data":m.Data}}
  ```
  - **Idempotent by `Message.ID`:** `tag = m.ID`, so a repeated send replaces the shown notification instead of adding a second one. Title over 65 runes → first 64 runes + `…`; body over 200 runes → first 199 + `…`.
- Outcomes (`notifications.Outcome`):
  - 200 → `delivered`.
  - 404, or `details[].errorCode == "UNREGISTERED"` → `gone`.
  - 400 `INVALID_ARGUMENT` whose `error.message` contains `registration token` → `gone`.
  - Every other response or transport error → `failed`, with an error naming the HTTP status and FCM `status`, never the token. That includes other 400s, 401, 403, 429 and 5xx.
- [ ] **Step 1: proposed tests** (written only when asked, each justified in the PR) (`httptest`; `HTTPClient` injected, no Google credentials):
  - `TestPayloadGolden`: the server captures the body → JSON equals the golden above for `{ID: "reminder:r1", AndroidChannel: "reminders", Data: {"link":"snipple://item/x","notification_id":"reminder:r1","kind":"reminder"}}`; the path is `/v1/projects/p1/messages:send`. A 100-rune title arrives as 65 runes ending in `…`; a 300-rune body as 200 ending in `…`.
  - `TestOutcomes`: 200 → delivered. 404 `UNREGISTERED` → gone. 400 `"The registration token is not a valid FCM registration token"` → gone. 503 → failed with a non-nil error that doesn't contain the token.
  - `TestInvalidMessageIsNotGone`: 400 `INVALID_ARGUMENT` `"Invalid value at 'message.android.priority'"` → failed, not gone.
  - `TestTimeout`: `Timeout: 100ms` and the server sleeps 1 s → failed.
  - `TestDisabledWhenNoProject`: `New(Config{})` → `(nil, nil)`.
  - `TestNewNeedsCredentials`: `New(Config{ProjectID: "p1"})` → error; `New(Config{ProjectID: "p1", ServiceAccountJSON: []byte("{")})` → error; `New(Config{ProjectID: "p1", HTTPClient: srv.Client()})` → non-nil sender, nil error.
  - `TestRejectsOtherChannel`: `Recipient{Channel: "telegram"}` → error.
- [ ] **Step 2:** FAIL. **Step 3:** Implement and write the README. **Step 4:** `cd server && go test ./pkg/notifications/fcm/ -count=1` → PASS.

**Done when:** `cd server && go test ./pkg/notifications/fcm/ -count=1 && golangci-lint run ./pkg/notifications/...` → `ok` and no issues.
