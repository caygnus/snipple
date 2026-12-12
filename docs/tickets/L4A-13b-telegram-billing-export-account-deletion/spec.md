---
id: L4A-13b
title: "You: Telegram, billing, export, account deletion"
lane: lane-4c-android-features
size_h: 1.25
waits_for: [L4A-13a]
blocks: [L4A-14, L4A-16, L4C-03]
features: [F16, F01]
split_from: L4A-13
---

# L4A-13b: You: Telegram, billing, export, account deletion

## Why

Google Play requires in-app account deletion, and export before deletion is a trust promise of an open-source app. This part adds them to You, with Telegram linking and the plan buttons.

## What it must do

- Connect → Telegram: hidden without `telegram_bot_username`; linked → "Unlink" (asks "Unlink Telegram?" with "Unlink" / "Cancel", then `DELETE /v1/telegram/link` and reloads `Me`); else "Link Telegram" → `createTelegramLinkCode`, shows `code` and opens `deep_link` with `Links.open` (https only; `tg` goes through `https://t.me/...`).
- Plan and usage → plan button (hidden when `billing_enabled = false`): paid → "Manage plan" (`createPortalSession`); free with `upgrade_enabled` → "Upgrade" (`createCheckoutSession`); free with `upgrade_enabled = false`, or a checkout 409 `upgrade_unavailable` → a disabled "Paid plan coming soon" (D34). The URL opens with `Links.browse` in a Custom Tab; a non-https URL is refused with "Couldn't open that page". A portal 409 `no_customer` shows Upgrade (or Coming soon when upgrades are off). Every in-app "Upgrade" elsewhere lands on this tab (`HomeRoute(tab = HomeTab.YOU)`).
- Your data → Export: "Download my data (JSON)" and "Download my data (CSV)" open `CreateDocument` with `snipple-export.json` / `snipple-export.csv`; the response is streamed into the chosen file, then "Export saved".
- Your data → "Delete account" opens `DeleteAccountRoute`: lists what is deleted (every save, every folder, every reminder, the Telegram link, your account; your plan is cancelled), offers "Download my data first" (the JSON export), then "Delete my account" held for 2 s. Sends `{"confirm":"DELETE"}`. 204 → `push.forget()`, `auth.forgetLocally()`, back to sign-in with "Your account is deleted". 502 → "Couldn't finish deleting. Try again." and the session stays.
- The app says "Folders", not "collections".

## Gives

- `TelegramApi` (`TelegramLinkCode`, `createLinkCode`, `unlink`), `BillingApi` (`UrlResponse`, `checkout`, `portal`), `MeApi.delete`, `MeApi.export(format, sink)`, `ExportFormat`.
- `SettingsViewModel` gains `telegram`, `billing` (final constructor below), `PlanAction`, `TelegramState`, `SettingsEffect`; `AccountViewModel`, `DeleteAccountRoute`, `DeleteAccountScreen`, `ExportRow`.
- `ContractJsonTest.roundTrips_telegram_link_code`, `roundTrips_url_response`.

## Uses

- `SettingsViewModel`, `SettingsScreen`, `MeApi` from L4A-13a; `AuthRepository.forgetLocally` from L4A-03; `PushRegistration.forget()` from L4A-11 (through L4A-13a's wait); `Links` from L4A-01.
- Fixtures `telegram_link_code.json`, `url_response.json` from L4A-02.

## Out of scope

- Server-side deletion, checkout and portal: Lane 7 (L7-04, L7-08); export: L7-11. The `upgrade_tapped` and `export_downloaded` analytics calls: L4A-14.

## Done when

`./gradlew testDebugUnitTest --tests '*SettingsViewModel*' --tests '*AccountViewModel*' --tests '*ContractJsonTest*'` passes.

## Read first

- Lane overview: [docs/plans/lane-4a-android.md](../../plans/lane-4a-android.md)
- Plan: [plan.md](plan.md)
- Lane 4c overview: [docs/plans/lane-4c-android-features.md](../../plans/lane-4c-android-features.md); Lane 4a "Decisions (README)" (D34 note).
- `docs/architecture.md`: "Account deletion", "Billing and quotas (hosted only)", "Telegram bot (inside the worker)"; decisions 28, 36.
- `docs/plans/README.md`: D34.
- `docs/brand/journeys.md` (J12, J13; You and Plan in "Page map" → "Android"), `docs/brand/voice.md`, `docs/brand/colour.md`.
