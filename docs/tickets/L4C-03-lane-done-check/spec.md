---
id: L4C-03
title: "Lane done check"
lane: lane-4c-android-features
size_h: 0.75
waits_for: [C-01, L4A-06a, L4A-06b, L4A-08, L4A-09, L4A-10, L4A-13a, L4A-13b, L4C-01, L4C-02, L4C-04]
blocks: [L4A-17]
features: []
---

# L4C-03: Lane done check

## Why

Lane 4c's screens merge through Lane 4a's branch. This check proves they all pass their tests and work together on a real phone against staging before Lane 4a's own done check.

## What it must do

- Step 1: run every Lane 4c test class with one command (the plan's): Library and Find, Ask, Folders, Reminders and Digest, You (settings, account, time zones), Clean-up, outcomes, themes, and the contract round-trips. Pass = `BUILD SUCCESSFUL` with no test skipped.
- Step 2: on a phone, debug build against the C-01 staging server, walk each screen and tick its expected result in the lane PR: Find (a query returns results), Ask (a question gives an answer with numbered saves), Library (filters narrow the list; select 2 → Transcribe shows the counts), Clean up (archive then Undo restores the card), Folder (create, add a save, publish shows a link, unpublish), Shopping list and map (a list or the paywall, by plan), Reminders and digest (a reminder set on an item is listed and deletes; the digest screen opens), You (digest day saved; Telegram link code shown; export JSON saves a file), Appearance (Clay recolours at once).
- A screen whose server lane is not merged at C-01 (see `docs/plans/checkpoint-day1.md`) is ticked from its MockWebServer tests and listed for C-03.
- Anything failing becomes a ticket for day 2.

## Gives

- A green Lane 4c, ready for L4A-17. Nothing other tickets use in code.

## Uses

- The screens from L4A-06a, L4A-06b, L4A-08, L4A-09, L4A-10, L4A-13a, L4A-13b, L4C-01, L4C-02, L4C-04.
- The staging server and `docs/plans/checkpoint-day1.md` from C-01.

## Out of scope

- Lane 4a's screens, account deletion end to end, release and real-phone share and push checks: L4A-16, L4A-17.

## Done when

the Step 1 command ends `BUILD SUCCESSFUL` and every Step 2 row is ticked in the lane PR (or listed for C-03).

## Read first

- Lane overview: [docs/plans/lane-4c-android-features.md](../../plans/lane-4c-android-features.md)
- Plan: [plan.md](plan.md)
- `docs/architecture.md`: "Android app (`apps/android`, Kotlin + Jetpack Compose)"; decisions 47, 48, 49.
- `docs/brand/journeys.md` ("Page map" → "Android").
