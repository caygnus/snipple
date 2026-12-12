---
id: L4A-13a
title: "You: account, usage, digest, notifications"
lane: lane-4c-android-features
size_h: 1.5
waits_for: [L4A-03, L4A-06b, L4A-10, L4A-11, L4A-12]
blocks: [L4A-13b, L4A-16, L4C-03, L4C-04]
features: [F13]
split_from: L4A-13
---

# L4A-13a: You: account, usage, digest, notifications

## Why

You is where people manage their account. This part builds the You tab itself: who you are, plan usage, when the digest comes, notifications, the auto-file switch, import, server and sign-out. L4A-13b adds Telegram, billing, export and deletion.

## What it must do

- You fills `HomeTab.YOU` (L4A-06b's placeholder). Groups top to bottom (`docs/brand/journeys.md` You): header (email; "Free plan" or "Snipple Plus"); **Plan and usage**; **Notifications**; **Connect** (L4A-13b); **Your data**; **About**. L4C-04 adds an **Appearance** group after Connect.
- Plan and usage (hidden when `billing_enabled = false`): "Saves {used} of {limit}", "Audio minutes {used} of {limit}" (used = `audio_seconds` rounded up to whole minutes, limit = `limits.audio_seconds / 60`), "Questions {used} of {limit}"; a limit of `-1` shows "Unlimited". L4A-13b adds the Upgrade / Manage plan button here.
- Notifications: Digest on/off, day, hour, and the time zone line; rows "This week's digest" (→ `DigestRoute()`) and "Your reminders" (→ `RemindersRoute`), always shown. When `push_enabled`: the permission state ("On" / "Off"), "Notification settings" (opens `Settings.ACTION_APP_NOTIFICATION_SETTINGS`), "Turn on notifications" when off (asks again through L4A-11's `NotificationPermission.request()`), and in debug builds "Copy FCM token" (`PushRegistration.currentToken()` to the clipboard, never logged). When `push_enabled = false`, the note "Digests and reminders arrive on Telegram" replaces the permission rows.
- Digest day: the API's 0 is Sunday (`java.time` uses 1 = Monday). Day WEDNESDAY, hour 20 → `{"digest":{"day":3,"hour":20}}`; off → `{"digest":{"enabled":false}}`.
- Time zone: only IANA region ids (`GMT+05:30`, `Z`, unknown ids → null). Once per install, the first time Home opens signed in, if `me.timezone == "UTC"` and the device zone is a valid non-UTC IANA id, PATCH it; the DataStore flag `timezone_set` is then set whatever the outcome, so a later change is never overwritten. The time zone line offers "Use this phone's time zone ({id})" when the device's valid id differs from `me.timezone`.
- Your data: "Bring in my saves" (→ `ImportRoute`, L4A-12); "Auto-file new saves into folders" switch bound to `Me.auto_file` (`{"auto_file":false}`). L4A-13b adds Export and Delete account here; L4A-14 adds "Share usage data".
- About: Server (URL; "Change" → L4A-03's `ServerScreen`), "Version {versionName}", "Sign out" (`AuthRepository.signOut()`, then L4A-03's start destination).
- `Me` reloads on every resume of the tab.
- The app says "Folders", not "collections".

## Gives

- `MeApi` (`Me`, `DigestSettings`, `Usage`, `UsageLimits`, `MeUpdate`, `getMe`, `updateMe`), `DigestDay` (`toApi`, `fromApi`), `Timezones.iana`, `TimezoneSync`.
- `SettingsViewModel` (`state`, `load`, `setDigest`, `useDeviceZone`, `setAutoFile`), `SettingsState`, `UsageView`, `SettingsRoute` (the You tab composable), `SettingsScreen`.
- `ContractJsonTest.roundTrips_me`.

## Uses

- `AuthRepository`, `ServerConnection.config`, `ServerScreen` from L4A-03; `HomeTab`/`HomeScreen` from L4A-06b; `DigestRoute`, `RemindersRoute` from L4A-10.
- `NotificationPermission`, `PushRegistration.currentToken()` from L4A-11; `ImportRoute` from L4A-12; `me.json` from L4A-02.

## Out of scope

- Telegram, Upgrade/Manage plan, export and account deletion: L4A-13b. "Share usage data" and the debug "Crash test" row: L4A-14. Appearance: L4C-04.
- Server-side `getMe`/`updateMe`: Lane 7 (L7-10).

## Done when

`./gradlew testDebugUnitTest --tests '*DigestDay*' --tests '*Timezones*' --tests '*TimezoneSync*' --tests '*SettingsViewModel*' --tests '*ContractJsonTest*'` passes.

## Read first

- Lane overview: [docs/plans/lane-4a-android.md](../../plans/lane-4a-android.md)
- Plan: [plan.md](plan.md)
- Lane 4c overview: [docs/plans/lane-4c-android-features.md](../../plans/lane-4c-android-features.md); Lane 4a "Review Focus" item 5.
- `docs/architecture.md`: "Billing and quotas (hosted only)", "Folders and auto-filing", "Push notifications"; decisions 28, 47.
- `docs/plans/README.md`: D46, D47.
- `docs/brand/journeys.md` (J9; You in "Page map" → "Android"), `docs/brand/voice.md`, `docs/brand/colour.md`.
