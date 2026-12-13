# Lane 4c: Android features (second Android developer)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add the second Android developer the v1 additions need (D48, architecture decision 48). Lane 4c owns the browsing and organising screens of `apps/android` and two new features, Clean-up mode and folder outcomes; Lane 4a keeps the app's plumbing, first run, share sheet, item view, push, import and release.

**How it fits:** same app and Gradle project as Lane 4a, same libraries and patterns (see `lane-4a-android.md` "Tech Stack"). Lane 4c works in its own feature packages under `$P` (`item` for Library, `find`, `home`, `search`, `ask`, `platform`, `collection` for Folders and outcomes, `resurface`, `settings`, `telegram`, `billing`, `cleanup`; themes in `ui/theme`) on a branch cut from Lane 4a's branch once L4A-01 and L4A-02 are merged there (about 3.25 h into Phase B). Until then it builds screens against MockWebServer fixtures, as Lane 4a's view-model tests do. Merges go through Lane 4a's branch; Lane 4a edits these packages only in files its tickets name (L4A-07's item view in `item`, L4A-12's Find card in `find`/`home`, L4A-14's analytics calls).

**Spec:** `docs/architecture.md` decisions 21, 47 and 48 and "Folders and auto-filing"; `docs/brand/journeys.md` (Find, Library, Folder, Digest, You); `docs/plans/phase-a-foundation.md` A-03 (`bulkItems`, `getFolderOutcome`).


## Global Constraints

- Colours by token name only, Marker by default (`docs/brand/colour.md`, architecture decision 53). A destructive action always carries a word and a confirm step, never colour alone.

## Tickets

Moved from Lane 4a (specs stay in their L4A folders, owner changed): L4A-06a/b Find and Library (3.5 h), L4A-08 Ask as a mode of Find (0.75 h), L4A-09 Folders (1.75 h), L4A-10 Reminders and digest (1 h), L4A-13a/b You (2.75 h; L4A-13 split in two).

| Track | Tickets in order |
|---|---|
| Single session | L4A-06a → L4A-06b → L4A-08 → L4A-09 → L4A-10 → L4C-01 → L4C-02 → L4A-13a (after Lane 4a's L4A-11 and L4A-12) → L4A-13b → L4C-04 → L4C-03 |

Total ≈ 16.5 h (was ≈ 13.75 h; the 2026-12-13 review fixes added Library delete and the platform refresh, Find's home, Folders' item-view wiring, digest cards, the You rows moved from Lane 4a, Clean-up's Find card and resume, and the done-check walk).

Cross-lane wiring: every in-app "Upgrade" navigates to `HomeRoute(tab = HomeTab.YOU)` (L4A-06b), where L4A-13b shows the plan. L4A-09 adds "Move to folder" and folder removal to L4A-07's item view, so L4A-07 never waits for Folders. L4A-12 adds the waiting-for-import card to Find; L4A-14 adds analytics calls to `FindViewModel`, `AskViewModel`, `CollectionsViewModel` and `SettingsViewModel` through an appended `track` parameter.

Open owner question (folder outcomes, L4C-02): the 402 carries no counts and `Collection` has no structured kind, so the app offers "Shopping list" and "Open on map" on every folder and shows a generic paywall. Counts ("12 ingredients from 4 recipes") or hiding the buttons need a contract change in A-03 and L6-02b.

## Ticket table

Each ticket is its own folder under [docs/tickets/](../tickets/README.md): `spec.md` (what and why) and `plan.md` (build steps and proposed tests). The front-matter in each `spec.md` is the source for sizes and dependencies.

| Ticket | Title | Size | Waits for |
|---|---|---|---|
| [L4A-06a](../tickets/L4A-06a-library-browse-filters-transcribe/spec.md) | Library: browse, filters, \"transcribe these\ | 2.0 h | L4A-02 |
| [L4A-06b](../tickets/L4A-06b-find-search-home/spec.md) | Find: search-first home and search modes | 1.5 h | L4A-06a |
| [L4A-08](../tickets/L4A-08-ask/spec.md) | Ask | 0.75 h | L4A-07, L4A-06b |
| [L4A-09](../tickets/L4A-09-collections-and-public-links/spec.md) | Collections and public links | 1.75 h | L4A-07 |
| [L4A-10](../tickets/L4A-10-reminders-and-digest/spec.md) | Reminders and digest | 1.0 h | L4A-07 |
| [L4A-13a](../tickets/L4A-13a-you-account-usage-digest-notifications/spec.md) | You: account, usage, digest, notifications | 1.5 h | L4A-03, L4A-06b, L4A-10, L4A-11, L4A-12 |
| [L4A-13b](../tickets/L4A-13b-telegram-billing-export-account-deletion/spec.md) | You: Telegram, billing, export, account deletion | 1.25 h | L4A-13a |
| [L4C-01](../tickets/L4C-01-clean-up-mode/spec.md) | Clean-up mode | 2.25 h | L4A-02, L4A-06a, L4A-06b, L4A-09, L4A-10 |
| [L4C-02](../tickets/L4C-02-folder-outcomes-shopping-list-map/spec.md) | Folder outcomes (shopping list, map) | 2.0 h | L4A-02, L4A-09 |
| [L4C-03](../tickets/L4C-03-lane-done-check/spec.md) | Lane done check | 0.75 h | C-01, L4A-06a, L4A-06b, L4A-08, L4A-09, L4A-10, L4A-13a, L4A-13b, L4C-01, L4C-02, L4C-04 |
| [L4C-04](../tickets/L4C-04-appearance-themes-d50/spec.md) | Appearance: themes (D50) | 1.75 h | L4A-01, L4A-13a |
