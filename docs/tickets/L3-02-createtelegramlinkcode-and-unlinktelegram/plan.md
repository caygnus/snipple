# L3-02: `createTelegramLinkCode` and `unlinkTelegram` Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `createTelegramLinkCode` and `unlinkTelegram`

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-3-telegram-legacy.md](../../plans/lane-3-telegram-legacy.md) ("Global Constraints" apply to this ticket).

---

### L3-02: `createTelegramLinkCode` and `unlinkTelegram`

Depends on: L3-01 · Blocks: L3-10 · Parallel with: L3-03a, L3-03b, L3-04 · Size: 1.5 h · Features: linking

**Files**
- Create `server/internal/service/telegram/linkcode.go`, `server/internal/service/telegram/linkcode_test.go`.
- Modify `server/internal/app/services.go`.

**Interfaces**
- Consumes: `dto.CreateTelegramLinkCodeInput/Output`, `dto.UnlinkTelegramInput/Output`, `auth.UserID(ctx)`, `db.WithUser`.
- Produces: `newHandlers(cfg *config.Configuration, pool *pgxpool.Pool, logger *zap.Logger) api.Handlers`. It sets only `CreateTelegramLinkCode` and `UnlinkTelegram` and returned from `provideHandlers` (`internal/app/services.go`).
- `newCode() (string, error)`: 8 characters, each drawn with `crypto/rand.Int(rand.Reader, big.NewInt(34))` from `ABCDEFGHIJKLMNOPQRSTUVWXYZ23456789`.

- [ ] **Step 1: proposed tests** (written only when asked, each justified in the PR) (`humatest` with `auth.WithUserID`, plus `testdb`):
  - Tests build the config directly, not from env: `cfg := &config.Configuration{}; cfg.Telegram.BotUsername = "snipple_test_bot"`, passed to `newHandlers`.
  - `TestLinkCodeShape`: 201; `code` matches `^[A-Z2-9]{8}$`; `deep_link == "https://t.me/snipple_test_bot?start=" + code`; `expires_at` is within 1 s of now + 15 min.
  - `TestNewCodeReplacesOld`: two calls → only the second code exists in `app.telegram_link_codes` for that user.
  - `TestLinkCodeBotOff`: `cfg.Telegram.BotUsername = ""` → 404 with code `telegram_disabled`.
  - `TestUnlink`: after a redeem, `DELETE /v1/telegram/link` → 204 and `telegram_chat_id` is NULL. A second call is still 204.
  - `TestIsolationLinkCodeNotRedeemableAsOther`: a code created by A and redeemed by chat 9 links A, never the caller of any later request.
- [ ] **Step 2:** `go test ./internal/service/telegram/ -run 'LinkCode|Unlink' -count=1` → FAIL.
- [ ] **Step 3:** Implement. Each attempt is one `WithUser`: `newCode()`, `DeleteMyLinkCodes`, then `InsertLinkCode` with `ExpiresAt` = now + 15 min. A primary-key conflict (`*pgconn.PgError` with `Code == "23505"`) aborts that transaction, so the next attempt opens a fresh `WithUser` with a new code. At most 3 attempts; after the 3rd conflict return the wrapped error (Huma answers 500 `internal_error`). When `cfg.Telegram.BotUsername == ""`, return `ierr.New(ierr.CodeTelegramDisabled, "Telegram is not set up on this server")`. This mirrors Lane 7's `billing_disabled`; the code is a string, so the contract does not change. Log `telegram_link_code_created` and `telegram_unlinked`, each with `user_id` only.
- [ ] **Step 4:** PASS.

**Done when:** `cd server && go test ./internal/service/telegram/ -run 'LinkCode|Unlink' -count=1` passes.
