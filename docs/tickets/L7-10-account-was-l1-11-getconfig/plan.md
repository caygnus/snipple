# L7-10: Account (was L1-11) (getConfig, getMe, updateMe, deleteMe, assetlinks.json) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Account (was L1-11) (getConfig, getMe, updateMe, deleteMe, assetlinks.json)

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-7-billing.md](../../plans/lane-7-billing.md) ("Global Constraints" apply to this ticket).

---

### L7-10: Account (was L1-11) (getConfig, getMe, updateMe, deleteMe, assetlinks.json)

Depends on: A-GATE · Blocks: L7-09 · Parallel with: L7-01…L7-08, L7-11, L7-12 · Size: 2.0 h · Features: account deletion

**Files**
- Create: `server/internal/service/account/assetlinks.go`, `server/internal/service/account/config.go`, `server/internal/service/account/me.go`, `server/internal/service/account/delete.go`, `server/internal/service/account/account_test.go`, `server/internal/service/account/isolation_test.go`
- Modify: `server/internal/repository/postgres/account/queries.sql`, `server/internal/app/services.go`

**Interfaces**
- Consumes: `cfg.PlanLimits(plan)` (Phase A, A-02; the same function Lane 1's `quota` uses), its own `GetMonthUsage` query on `app.usage`, `ports.BillingAccount` (A-07) as an fx param of the account constructor, never `*billing.Service` (the Lane 7 module binds `*billing.Service` to the port; until L7-08 its `CancelSubscription` is L7-03's nil stub), `*media.Store` (A-07 `pkg/media`: `Delete(prefix string) error` removes a key or a key prefix such as `items/<id>/`), `cfg.Supabase`, `cfg.Telegram.BotUsername`, `cfg.Server.PublicURL`.
- `getConfig` (no auth): `{supabase_url, supabase_anon_key, web_app_url: cfg.WebAppURL(), billing_enabled: cfg.BillingEnabled(), upgrade_enabled: cfg.BillingEnabled() && cfg.Billing.UpgradeEnabled, push_enabled: cfg.PushEnabled(), telegram_bot_username (when `telegram.bot_username` is set; the api has no bot token in production), mcp_url: PUBLIC_URL + "/mcp", version: debug.ReadBuildInfo().Main.Version, posthog_key, posthog_host, play_url: cfg.Android.PlayURL}` (the PostHog fields absent when `POSTHOG_KEY` is empty; `play_url` from config `android.play_url`, env `SNIPPLE_ANDROID_PLAY_URL`, empty when unset, A-02/A-03).
- Raw route `GET /.well-known/assetlinks.json` (D41), contributed to `provideRoutes`: empty `cfg.Android.CertSHA256` → 404; else 200 `application/json`, `Cache-Control: public, max-age=3600`, body `[{"relation":["delegate_permission/common.handle_all_urls"],"target":{"namespace":"android_app","package_name":cfg.Android.PackageName,"sha256_cert_fingerprints":[…split on ",", trimmed, uppercased]}}]`.
- `getMe`: fills A-03's `dto.Me` exactly: `id`, `email` (from `app.users.email`, omitted when NULL), `timezone`, `digest{enabled: digest_enabled, day: digest_dow, hour: digest_hour}`, `plan`, `usage` (`Usage{month: "YYYY-MM" of the current UTC month, saves, audio_seconds, asks, ai_tokens}`, zeros when no row, `limits` from `cfg.PlanLimits(plan)`), `telegram_linked = telegram_chat_id is not null`, `share_usage_data`, and `auto_file` (D46).
- `updateMe`: partial (`timezone`, `digest`, `share_usage_data`); `timezone` must load with `time.LoadLocation` and not be `""` or `Local` (422 `bad_timezone`); `import _ "time/tzdata"` in `me.go` (the distroless image has no zoneinfo).
- `deleteMe` (`confirm == "DELETE"`, else 422):
  1. `WithUser`: list all the user's item ids and import ids, archived included (`-- reads-archived: account deletion removes media of every row`).
  2. `CancelSubscription(ctx, user)` (L7-08; D16: Dodo subscription cancels at period end, no refund); error → 502 `upstream_failed`.
  3. `DELETE {SUPABASE_URL}/auth/v1/admin/users/{id}` with headers `apikey: <SUPABASE_SECRET_KEY>` and `Authorization: Bearer <SUPABASE_SECRET_KEY>`, 10 s timeout; 200/204 or 404 (already gone: retry after a partial failure) → ok; else 502 `upstream_failed`. Rows cascade (A-04: `app.users.id references auth.users(id) on delete cascade`; every user table `references app.users(id) on delete cascade`; `item_embeddings` cascades from `items`), and Supabase drops the user's sessions and OAuth grants. Then `verifier.Forget(userID)` so this process's `EnsureUser` cache drops the user; later requests with the old token get 401 `account_deleted` (A-06).
  4. (Hard erase: archived rows go too, through the cascade.) `store.Delete("items/<id>/")` and `store.Delete("imports/<id>/")` (`pkg/media`, A-07) for the listed ids (errors logged, not returned). 204. Log `account_deleted` with `user_id`, `items`.

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR):
  - `TestGetConfigNoAuth`: no token → 200, `web_app_url` equals `PUBLIC_URL` when `WEB_APP_URL` is empty, `billing_enabled = false`, `mcp_url` ends `/mcp`, no `telegram_bot_username` when `TELEGRAM_BOT_USERNAME` is empty and present when it is set (no bot token needed); no `posthog_key`/`posthog_host` keys when `POSTHOG_KEY` is empty, both present when set; `play_url` empty when `SNIPPLE_ANDROID_PLAY_URL` is unset and equal to `https://play.google.com/store/apps/details?id=com.caygnus.snipple` when set to it.
  - `TestAssetLinks`: `ANDROID_CERT_SHA256` empty → 404; `"aa:bb, CC:DD"` → 200, JSON parses, `package_name == "com.caygnus.snipple"`, fingerprints `["AA:BB","CC:DD"]`, no auth needed.
  - `TestGetMeUsage`: after inserting a `usage` row with `saves = 2` (owner pool) → `usage.saves = 2`; free plan limits `100/3600/30`; `BILLING=off` → all `-1`.
  - `TestUpdateMe`: `Asia/Kolkata` ok; `Mars/Base` → 422; `digest.day = 7` → 422 (Huma tag); partial update keeps other fields; `share_usage_data: false` round-trips through `getMe`.
  Deletion tests need the local Supabase running (`testdb` skips without it, fails when `CI=true`). The test config's `supabase.url` and secret key come from the same `supabase status -o env` output `testdb.New` reads (`API_URL`; `SECRET_KEY`, else `SERVICE_ROLE_KEY`). Billing is `portstest.FakeBilling{Calls []uuid.UUID; Err error}` (A-07; it records the user id of each call and returns `Err`); the real cancel against `dodotest` is L7-08's test.
  - `TestDeleteMeLocal` (local Supabase admin API): `env.NewUser(t)` with 2 items, media dirs `items/<id>/`, one `app.item_embeddings` row (owner insert, `array_fill(0, array[1024])::extensions.vector`), a usage row → 204; `auth.users`, `app.users`, items, embeddings, usage gone (owner pool); dirs gone; `FakeBilling.Calls == [user.ID]`; the old token on `GET /v1/me` → 401 `account_deleted`.
  - `TestDeleteMeBillingFails`: `FakeBilling.Err = errors.New("provider down")` → 502 `upstream_failed`, user and rows intact; set `Err = nil` and call again → 204 (idempotent).
  - `TestDeleteMeAdminFails`: admin URL pointed at an `httptest` 500 → 502, rows intact; `httptest` 404 → 204.
  - `TestIsolationAccount`: A's `getMe` shows only A's usage; A's `deleteMe` leaves B's auth user, rows and media.
- [ ] Step 2: FAIL. Step 3: implement. Step 4: PASS.

**Folders (D46):** `getMe` returns `auto_file`; `updateMe` accepts it. Test: `auto_file: false` round-trips through `getMe`.

**Done when:** `cd server && go test ./internal/service/account/ -count=1` → `ok`.

Note: Lane 7 owns `server/internal/service/account/` from A-GATE (Phase A module table updated). The "jobs of an erased user cancel" test lives in Lane 1 (L1-08b `TestErasedUserJobsCancel`).
