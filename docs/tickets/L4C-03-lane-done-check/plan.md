# L4C-03: Lane done check Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Lane done check

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-4a-android.md](../../plans/lane-4a-android.md) ("Global Constraints" apply to this ticket), plus the Lane 4c line in [docs/plans/lane-4c-android-features.md](../../plans/lane-4c-android-features.md) "Global Constraints".

---

### L4C-03: Lane done check

Depends on: C-01, L4A-06a, L4A-06b, L4A-08, L4A-09, L4A-10, L4A-13a, L4A-13b, L4C-01, L4C-02, L4C-04 · Blocks: L4A-17 · Size: 0.75 h

- [ ] Step 1: `cd apps/android && ./gradlew :app:testDebugUnitTest --tests '*LibraryViewModel*' --tests '*FiltersTest*' --tests '*ThumbTest*' --tests '*PlatformsRepository*' --tests '*PlatformIcons*' --tests '*FindViewModel*' --tests '*AskViewModel*' --tests '*AskOffer*' --tests '*CollectionsViewModel*' --tests '*RemindersViewModel*' --tests '*DigestViewModel*' --tests '*DigestDay*' --tests '*Timezones*' --tests '*TimezoneSync*' --tests '*SettingsViewModel*' --tests '*AccountViewModel*' --tests '*Cleanup*' --tests '*Outcome*' --tests '*Themes*' --tests '*ContractJsonTest*'` → `BUILD SUCCESSFUL`, 0 skipped.
- [ ] Step 2: Debug build on a phone, server URL = the C-01 staging domain, signed in with a test account that has at least 10 saves (2 of them recipes, 3 with places). Tick each row in the lane PR:

| Screen | Do | Expect |
|---|---|---|
| Find | type a word from one save | that save in the results |
| Ask | "which recipes did I save?" → Ask your saves | an answer with `[1]` markers and numbered cards that open the right items |
| Library | App chip, then select 2 → Transcribe | the list narrows; "… queued to transcribe · … skipped" |
| Clean up | Library menu → Clean up; swipe left, Undo | the card comes back; Library unchanged |
| Folder | Library → Folders → new folder; add 2 saves; Publish → Unpublish | the warning first; `public_url` shown, then cleared |
| Shopping list, map | on the folder: Shopping list, Open on map | a merged list and 1 Maps button (paid or self-host), or the paywall (free on hosted) |
| Reminders, digest | Item → Remind 1 day; You → Your reminders; delete it; You → This week's digest | listed, deleted after the confirm; digest or "Your first digest comes on your digest day." |
| You | change digest day; Link Telegram; Download my data (JSON) | the day sticks after reopening; a code is shown; a file is saved |
| Appearance | You → Appearance → Clay; restart the app | Find and You recolour at once and stay Clay |

A screen whose server lane is not merged at C-01 (`docs/plans/checkpoint-day1.md`) is ticked from its Step 1 tests and listed for C-03.
- [ ] Step 3: Anything failing becomes a day-2 ticket named in the lane PR.

**Done when:** the Step 1 command ends `BUILD SUCCESSFUL` and every Step 2 row is ticked in the lane PR (or listed for C-03).
