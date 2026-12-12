---
id: L4A-16
title: "Day-2 checkpoint verification against staging"
lane: lane-4a-android
size_h: 0.75
waits_for: [C-01, L4A-03, L4A-04a, L4A-04b, L4A-04c, L4A-08, L4A-09, L4A-11, L4A-12, L4A-14, L4A-13a, L4A-13b]
blocks: [L4A-17]
features: []
---

# L4A-16: Day-2 checkpoint verification against staging

## Why

Until day 2 the app is tested against hand-written fixtures. On day 2 morning the C-01 staging server is up, and this ticket checks every screen against real responses, so contract mismatches surface before the final merge (D2).

## What it must do

- Use a debug build on a real phone, server URL = the C-01 staging domain, hosted Supabase.
- Read `docs/plans/checkpoint-day1.md` first: a lane not merged at C-01 keeps its screens on MockWebServer until C-02.
- Remove the debug `getConfig` 501 shortcut from `ServerConnection` and the `DEBUG_SUPABASE_*` fields once staging's `/v1/config` answers.
- Walk each screen and tick it when the real response decodes and the screen behaves:
  - Server, sign-in (Google + magic link): `getConfig`, Supabase Auth (Lane 1, C-04).
  - Share sheet, library, search (4 modes), item, transcribe, export, delete account: `createItem`, `listItems`, `search`, `getItem`, `openItem`, `updateItem`, `deleteItem`, `transcribeItems`, `exportData`, `getMe`, `updateMe`, `deleteMe` (Lane 1).
  - Import, platform names: `createImport`, `listImports`, `getImport`, `listPlatforms` (Lane 2).
  - Telegram link: `createTelegramLinkCode`, `unlinkTelegram` (Lane 3).
  - Ask, folders, reminders, digest, device registration: `ask`, collection ops, reminder ops, `getLatestDigest`, `markDigestOpened`, `registerDevice`, `unregisterDevice` (Lane 6).
  - Plan: `createCheckoutSession`, `createPortalSession` in Dodo test mode (Lane 7).
- On a decode failure or field mismatch: capture the response; fix the Kotlin class if the app misread `api/openapi.yaml`, else post a contract bug to the integration owner with the operationId; add the real response as a fixture so `ContractJsonTest` covers it.

## Gives

- A checked list of screens in the lane PR; new fixtures from real responses. Nothing other tickets use in code.

## Uses

- The staging server from C-01.
- Every screen it walks: L4A-03, L4A-04a/b/c, L4A-08, L4A-09, L4A-11, L4A-12, L4A-13, L4A-14 (and the screens under them).

## Out of scope

- End-to-end user paths: C-03. Real-phone share and FCM checks with the release APK: L4A-17.

## Done when

every row whose lane is merged at C-01 is ticked, and the rest are listed in the lane PR as "verified at C-02/C-03".

## Read first

- Lane overview: [docs/plans/lane-4a-android.md](../../plans/lane-4a-android.md)
- Plan: [plan.md](plan.md)
- `docs/plans/checkpoint-day1.md`; Lane 4a "What this lane needs from others".
- `docs/architecture.md`: "API server (`server/`, mode `api`)"; decision 29.
- `docs/plans/README.md`: D2.
