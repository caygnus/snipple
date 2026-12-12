---
id: L4A-14
title: "PostHog analytics, errors and the 'Share usage data' switch"
lane: lane-4a-android
size_h: 0.75
waits_for: [L4A-03, L4A-13b]
blocks: [L4A-16]
features: []
---

# L4A-14: PostHog analytics, errors and the "Share usage data" switch

## Why

The team needs to see which screens people use and which crashes happen, without ever seeing what people save. This ticket wires PostHog in one place with no user content, and gives people a switch to turn it off (architecture decision 35).

## What it must do

- All PostHog calls go through `analytics/Analytics.kt`; nothing else calls the SDK.
- Set up once per process when the saved config has `posthog_key` (with `posthog_host`); absent key = off. A new key takes effect at the next app start.
- SDK settings: session replay off, automatic screen views off, deep-link capture off, person profiles for identified users only, exception autocapture on.
- `identify` with the Supabase user UUID after sign-in, no person properties; `reset()` on sign-out and after deletion.
- Screen views by route name without arguments (`item/{id}` → `item`; null → `unknown`), sent on each destination change.
- Taps are `AnalyticsEvent` values with no properties (`share_saved`, `search_mode_changed`, `ask_sent`, `collection_published`, `import_started`, `export_downloaded`, `upgrade_tapped`, `push_permission_answered`).
- The release log tree sends errors with `captureError(t, "source" to tag)`, never the message.
- Settings → Account: "Share usage data" (on by default, from `Me.share_usage_data`), detail "Anonymous screen views and crash reports. Never what you save." Toggling sends `{"share_usage_data": <value>}` and calls `optOut(!value)`.
- After sign-in, `share_usage_data == false` opts out before any event.

## Gives

- `Analytics` (`setup`, `screen`, `track`, `identify`, `captureError`, `optOut`, `reset`), `AnalyticsEvent`, `ScreenNames.of`.
- `Me.share_usage_data` and the Settings switch.

## Uses

- `ServerConnection`, `AuthRepository` from L4A-03; `MeApi`, `SettingsViewModel`, `SettingsScreen` from L4A-13; `Logger` and `SnippleApplication` from L4A-01.

## Out of scope

- Core product events: sent by the server. Web analytics: L4B-14.

## Done when

the Step 2 command passes and Step 5 shows the events in PostHog.

## Read first

- Lane overview: [docs/plans/lane-4a-android.md](../../plans/lane-4a-android.md)
- Plan: [plan.md](plan.md)
- Lane 4a "Global Constraints" (PostHog, logging).
- `docs/architecture.md`: "Product analytics, errors and flags (PostHog)", "Logging"; decision 35.
