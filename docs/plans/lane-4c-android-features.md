# Lane 4c: Android features (second Android developer)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add the second Android developer the v1 additions need (D48, architecture decision 48). Lane 4c owns the browsing and organising screens of `apps/android` and two new features, Clean-up mode and folder outcomes; Lane 4a keeps the app's plumbing, first run, share sheet, item view, push, import and release.

**How it fits:** same app and Gradle project as Lane 4a, same libraries and patterns (see `lane-4a-android.md` "Tech Stack"). Lane 4c works in its own packages (`ui/find`, `ui/library`, `ui/folders`, `ui/cleanup`, `ui/digest`, `ui/settings`) on a branch cut from Lane 4a's branch once L4A-01 and L4A-02 are merged there (about 3.25 h into Phase B). Until then it builds screens against `FakeApiClient` from L4A-02's interface. Merges go through Lane 4a's branch; Lane 4a never edits these packages.

**Spec:** `docs/architecture.md` decisions 21, 47 and 48 and "Folders and auto-filing"; `docs/brand/journeys.md` (Find, Library, Folder, Digest, You); `docs/plans/phase-a-foundation.md` A-03 (`bulkItems`, `getFolderOutcome`).

## Tickets

Moved from Lane 4a (specs stay in `lane-4a-android.md`, owner changed): L4A-06 Find and Library (2.75 h), L4A-08 Ask as a mode of Find (0.75 h), L4A-09 Folders (1.5 h), L4A-10 Reminders and digest (0.75 h), L4A-13 Settings and You (2 h).

| Track | Tickets in order |
|---|---|
| Single session | L4A-06 → L4A-08 → L4A-09 → L4C-01 → L4C-02 → L4A-10 → L4A-13 → L4C-04 → L4C-03 |

Total ≈ 13.75 h.

---

### L4C-01: Clean-up mode

Depends on: L4A-02, L4A-06 · Blocks: L4C-03 · Size: 1.75 h · Features: backlog triage (D48)

**Files**
- Create: `apps/android/app/src/main/java/com/caygnus/snipple/ui/cleanup/CleanupScreen.kt`, `CleanupViewModel.kt`, `CleanupViewModelTest.kt`

**Behaviour**
- Entry: Library's menu "Clean up" and a Find card when the user has more than 50 saves older than 90 days that were never opened.
- One card at a time (quote-card style: thumbnail placeholder, title, summary, saved date, platform), oldest never-opened first (`listItems` sorted by `saved_at` asc, filtered to `opened_at is null` client-side).
- Swipe left: Archive. Swipe right: Keep. Buttons under the card: Remind (1 week), Move to folder (sheet from L4A-09). Every action calls `bulkItems` with one id.
- Undo: a snackbar for 5 s after each action, and an Undo button that reverts the last 20 actions in order (`restore`, move back, delete the created reminder).
- Progress line: "12 of 340 · 9 archived". Leaving keeps the position (DataStore).

- [ ] Step 1: failing tests in `CleanupViewModelTest`: archive then undo calls `bulkItems(archive)` then `bulkItems(restore)`; keep sends nothing; 21 actions → undo goes back 20; the queue skips already-opened items.
- [ ] Step 2: FAIL. Step 3: implement. Step 4: PASS.

**Done when:** `./gradlew :app:testDebugUnitTest --tests '*Cleanup*'` passes, and on a phone against staging, archiving 3 items and undoing 3 leaves Library unchanged.

---

### L4C-02: Folder outcomes (shopping list, map)

Depends on: L4A-02, L4A-09 · Blocks: L4C-03 · Size: 2 h · Features: folder outcomes (D48, paid)

**Files**
- Create: `apps/android/app/src/main/java/com/caygnus/snipple/ui/folders/OutcomeScreen.kt`, `OutcomeViewModel.kt`, `OutcomeViewModelTest.kt`

**Behaviour**
- A folder whose items include recipes shows "Shopping list"; one with places shows "Open on map". Both call `getFolderOutcome`.
- Shopping list: grouped rows with checkboxes (state kept locally), "Copy" and "Share" (plain text). Each row links to its source saves.
- Map: the places in order, "Open in Google Maps" per URL in `maps_urls` (an intent to Maps, or the browser), and "Copy list".
- 402 `paid_feature`: show what the outcome would contain in count only ("12 ingredients from 4 recipes") and the upgrade path (or "Paid plan coming soon" when upgrades are off, D34).

- [ ] Step 1: failing tests: grouped rows render from a fake response; 402 shows the counts and the upgrade state; `maps_urls` with 3 entries gives 3 buttons.
- [ ] Step 2: FAIL. Step 3: implement. Step 4: PASS.

**Done when:** `./gradlew :app:testDebugUnitTest --tests '*Outcome*'` passes, and on staging a folder with 2 recipes gives one merged list and a folder with 3 places opens Google Maps with 3 stops.

---

### L4C-04: Appearance: themes (D50)

Depends on: L4A-01 (Marker theme), L4A-13 · Blocks: L4C-03 · Size: 1.75 h · Features: themes (D50; free, Android only)

**Files**
- Create: `apps/android/app/src/main/java/com/caygnus/snipple/ui/theme/Themes.kt` (`enum class ThemeChoice { MARKER, LAMP, NIGHT, PERIWINKLE, INK_AND_SAGE, CLAY, ROSE }`, each with a light and dark `SnippleColors` from `docs/brand/colour.md` "Themes" → "Full tokens per theme"; in Night dark, `actionPrimaryBg` is the yellow mark and `highlightText` is the page colour, by design), `ThemeStore.kt` (DataStore key `theme`, default `MARKER`; an unknown stored name reads as `MARKER`), `ui/settings/AppearanceScreen.kt`, test `ThemesTest.kt`.
- Modify: `ui/theme/SnippleTheme.kt` (takes a `ThemeChoice`), `SnippleApplication`/`MainActivity` (collect `ThemeStore` and pass it in), You (L4A-13): an "Appearance" row.

**Behaviour**
- You → Appearance: one row per theme with its mark and highlight swatches and name; the chosen one is checked; tapping applies it at once. Light or dark still follows the system.
- All seven themes are free, hosted and self-host alike. The choice is kept on this device only (no server field); another device starts on Marker.
- Marker stays the brand everywhere else (icon, store, web, extension, share cards).

- [ ] Step 1: failing tests in `ThemesTest`: every `ThemeChoice` has light and dark colours with all 13 tokens set; `textPrimary` on `surfacePage` is at least 4.5:1 in every theme and mode (WCAG formula in the test); `ThemeStore` reads `MARKER` when empty and when the stored value is `"bogus"`.
- [ ] Step 2: FAIL. Step 3: implement. Step 4: PASS.

**Done when:** `./gradlew :app:testDebugUnitTest --tests '*Themes*'` passes, and on a phone picking Clay recolours Find and You at once and survives an app restart.

---

### L4C-03: Lane done check

Depends on: L4A-06, L4A-08, L4A-09, L4A-10, L4A-13, L4C-01, L4C-02, L4C-04 · Blocks: L4A-17 · Size: 0.5 h

- [ ] Run every Lane 4c test class; walk Find → Ask → Library → Clean up → Folder → Shopping list → You → Appearance on a phone against staging; note anything failing as a ticket for day 2.

**Done when:** every Lane 4c test passes and the phone walk-through completes.
