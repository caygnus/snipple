---
id: L7-10
title: "Account (was L1-11) (getConfig, getMe, updateMe, deleteMe, assetlinks.json)"
lane: lane-7-billing
size_h: 2.0
waits_for: [A-GATE]
blocks: [L7-09]
features: []
---

# L7-10: Account (was L1-11) (getConfig, getMe, updateMe, deleteMe, assetlinks.json)

## Why

Every client needs the server's settings at start, the user's profile, usage and limits, and a way to change settings. Google Play requires in-app account deletion. Android App Links need `assetlinks.json`. This ticket serves all of these (moved from Lane 1 by D45).

## What it must do

- `getConfig` (no auth): `supabase_url`, `supabase_anon_key`, `web_app_url` (`cfg.WebAppURL()`), `billing_enabled`, `upgrade_enabled` (billing on and `billing.upgrade_enabled`), `push_enabled`, `telegram_bot_username` (only when set), `mcp_url` (`PUBLIC_URL + "/mcp"`), `version`, `posthog_key`/`posthog_host` (absent when `POSTHOG_KEY` is empty), and `play_url` from config `android.play_url` (env `SNIPPLE_ANDROID_PLAY_URL`; empty when unset).
- `GET /.well-known/assetlinks.json` (D41), raw route in the `routes` group: empty `ANDROID_CERT_SHA256` → 404; else 200 `application/json`, `Cache-Control: public, max-age=3600`, package `cfg.Android.PackageName`, fingerprints split on `,`, trimmed, uppercased. No auth.
- `getMe`: fills A-03's `dto.Me` exactly (`email` from `app.users.email`), plus `auto_file` (D46): this UTC month's usage (zeros when no row), `limits` from `cfg.PlanLimits(plan)` (free `100/3600/30`; `BILLING=off` → all `-1`), `telegram_linked`.
- `updateMe`: partial `timezone`, `digest`, `share_usage_data`, `auto_file` (D46). A timezone that fails `time.LoadLocation`, or is `""` or `Local` → 422 `bad_timezone`. Import `time/tzdata`.
- `deleteMe` (`confirm == "DELETE"`, else 422):
  1. List all item and import ids, archived included.
  2. `CancelSubscription` through the `ports.BillingAccount` fx param (never `*billing.Service`) (D16); error → 502 `upstream_failed`.
  3. `DELETE {SUPABASE_URL}/auth/v1/admin/users/{id}` with the secret key, 10 s timeout; 200/204/404 → ok, else 502 `upstream_failed`. Rows cascade (A-04's `on delete cascade` from `auth.users` to `app.users` to every user table). Then `verifier.Forget(userID)`.
  4. Delete `items/<id>/` and `imports/<id>/` media (errors logged). 204. Log `account_deleted` with `user_id`, `items`.
- Retrying `deleteMe` after a partial failure works (idempotent).
- Tests (deletion tests need the local Supabase and use `portstest.FakeBilling`): `TestGetConfigNoAuth` (with `play_url`), `TestAssetLinks`, `TestGetMeUsage`, `TestUpdateMe` (with `auto_file` round-trip), `TestDeleteMeLocal`, `TestDeleteMeBillingFails`, `TestDeleteMeAdminFails`, `TestIsolationAccount`.

## Gives

- Handlers for `getConfig`, `getMe`, `updateMe`, `deleteMe` (operations frozen in A-03), and the raw route `GET /.well-known/assetlinks.json`.
- Its own `GetMonthUsage` query in `server/internal/repository/postgres/account/queries.sql`.

## Uses

- `ports.BillingAccount` and `portstest.FakeBilling` from A-07 (the real `CancelSubscription` is L7-08's, bound by the Lane 7 module; this ticket does not wait for it).
- `cfg.PlanLimits`, `cfg.WebAppURL()`, `cfg.BillingEnabled()`, `cfg.PushEnabled()`, `cfg.Supabase`, `cfg.Android` (incl. `PlayURL`), `cfg.Telegram.BotUsername`, `cfg.Server.PublicURL` from A-02.
- Contract operations from A-03; `app.users`, `app.usage` from A-04; `WithUser`, `testdb` from A-05; `verifier.Forget`, 401 `account_deleted` from A-06; `*media.Store` (`Delete(prefix)`), the `routes` group from A-07.

## Out of scope

- Cancelling the Dodo subscription itself: L7-08.
- Cancelling jobs of an erased user: Lane 1 (L1-08b `TestErasedUserJobsCancel`).
- The delete screens in the apps: Lanes 4a and 4b.

## Done when

`cd server && go test ./internal/service/account/ -count=1` → `ok`.

## Read first

- Lane overview: [docs/plans/lane-7-billing.md](../../plans/lane-7-billing.md)
- Plan: [plan.md](plan.md)
- docs/architecture.md: "Account deletion", "Auth", "Naming (decided 2026-12-13)" (deep links row), "Product analytics, errors and flags (PostHog)"; decisions 12, 35, 37.
- docs/plans/README.md: D16, D41, D45, D46.
