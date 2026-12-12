---
id: L4A-10
title: "Reminders and digest"
lane: lane-4c-android-features
size_h: 1.0
waits_for: [L4A-07]
blocks: [L4A-11, L4A-13a, L4C-01, L4C-03]
features: [F13]
---

# L4A-10: Reminders and digest

## Why

Snipple brings forgotten saves back: a calm weekly five, and reminders the person set. This ticket builds the screens that list reminders and show the latest digest, which push notifications open.

## What it must do

- Reminders screen (`RemindersRoute`): reminders in the server's order (unsent, by `due_at`), each an `ItemCardView` with "Due {d MMMM}" (`due_at` in the device zone, `Locale.ENGLISH`) and a "Delete" button. Delete asks "Delete this reminder?" ("Delete" / "Cancel"), then sends `DELETE /v1/reminders/<id>` and removes the row. Empty: "No reminders yet" / "Tap Remind on any save to bring it back later."
- Digest screen (`DigestRoute(id)`): `DigestViewModel(linkId: String?)` loads `getLatestDigest`; the heading "This week" with `sent_at` as `d MMMM`; at most 5 `ItemCardView`s (the first 5 of `items`), each with "Remind me" (`createReminder(item, days = 7)`, snackbar "We'll remind you in a week"). Tapping a card opens `ItemRoute(id)`.
- It marks the digest opened exactly once per view model: the `linkId` when opened from a link, else the latest digest's id (`POST /v1/digests/<id>/opened`).
- 404 → the empty state "Your first digest comes on your digest day." (fixed text; no `Me` call: this ticket comes before L4A-13a); no POST.
- Both screens open from You → Notifications rows "Your reminders" and "This week's digest" (the rows are added by L4A-13a); `DigestRoute` also opens from push (L4A-11). No tab of their own (tabs are Find · Library · You).

## Gives

- `ResurfaceApi` additions: `Digest`, `listReminders`, `deleteReminder`, `getLatestDigest`, `markDigestOpened`.
- `RemindersViewModel`, `DigestViewModel`, `ResurfaceRoute.kt` (`RemindersRoute`, `DigestRoute(id: String? = null)`), `RemindersScreen`, `DigestScreen`.
- `ContractJsonTest.roundTrips_digest`.

## Uses

- `ResurfaceApi`, `Reminder`, `createReminder` from L4A-02; `ItemCardView`, `ItemRoute` from L4A-06a; the item screen from L4A-07.
- `reminder.json`, `digest.json` fixtures from L4A-02.

## Out of scope

- Setting a reminder on an item: L4A-07. Push and deep links into the digest: L4A-11.
- Digest day and hour settings and the You rows: L4A-13a. Sending digests: Lane 6 (L6-09).
- Past weeks' digests: the contract has only `getLatestDigest`.

## Done when

`./gradlew testDebugUnitTest --tests '*RemindersViewModel*' --tests '*DigestViewModel*' --tests '*ContractJsonTest*'` passes.

## Read first

- Lane overview: [docs/plans/lane-4a-android.md](../../plans/lane-4a-android.md)
- Plan: [plan.md](plan.md)
- Lane 4c overview: [docs/plans/lane-4c-android-features.md](../../plans/lane-4c-android-features.md).
- `docs/architecture.md`: "Resurfacing", "Push notifications"; decision 20.
- `docs/plans/README.md`: D47.
- `docs/brand/journeys.md` (J7; Digest in "Page map" → "Android"), `docs/brand/voice.md` ("Empty states"), `docs/brand/colour.md`.
