# Lane 4c: Android features (second Android developer)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add the second Android developer the v1 additions need (D48, architecture decision 48). Lane 4c owns the browsing and organising screens of `apps/android` and two new features, Clean-up mode and folder outcomes; Lane 4a keeps the app's plumbing, first run, share sheet, item view, push, import and release.

**How it fits:** same app and Gradle project as Lane 4a, same libraries and patterns (see `lane-4a-android.md` "Tech Stack"). Lane 4c works in its own feature packages under `$P` (`item` for Library, `find`, `home`, `search`, `ask`, `platform`, `collection` for Folders and outcomes, `resurface`, `settings`, `telegram`, `billing`, `cleanup`; themes in `ui/theme`). Lane 4a edits these packages only where its work reaches them: the item view in `item`, the waiting-for-import card in `find`/`home`, and L4A-14's analytics calls.

**Spec:** `docs/architecture.md` decisions 21, 47 and 48 and "Folders and auto-filing"; `docs/brand/journeys.md` (Find, Library, Folder, Digest, You); `api/openapi.yaml` (`bulkItems`, `getFolderOutcome`).

## Global Constraints

- Colours by token name only, Marker by default (`docs/brand/colour.md`, architecture decision 53). A destructive action always carries a word and a confirm step, never colour alone.

## Tickets

Lane 4c owns Find and Library, Ask as a mode of Find, Folders, Reminders and digest, and the You screen (moved from Lane 4a; their specs keep L4A ids), plus Clean-up mode and folder outcomes. Still open: L4A-13b, You: Telegram, billing, export, account deletion (its row is in [lane-4a-android.md](lane-4a-android.md)'s ticket table), then L4C-04 and L4C-03.

| Track | Tickets in order |
|---|---|
| Single session | L4A-13b → L4C-04 → L4C-03 |

Cross-lane wiring: every in-app "Upgrade" navigates to `HomeRoute(tab = HomeTab.YOU)`, where L4A-13b shows the plan. The item view carries "Move to folder" and folder removal, and Find shows the waiting-for-import card. L4A-14 adds analytics calls to `FindViewModel`, `AskViewModel`, `CollectionsViewModel` and `SettingsViewModel` through an appended `track` parameter.

Open owner question (folder outcomes): the 402 carries no counts and `Collection` has no structured kind, so the app offers "Shopping list" and "Open on map" on every folder and shows a generic paywall. Counts ("12 ingredients from 4 recipes") or hiding the buttons need a change to the API contract and the server's folder outcomes.

## Ticket table

Each ticket is its own folder under [docs/tickets/](../tickets/README.md): `spec.md` (what and why) and `plan.md` (build steps and proposed tests). The front-matter in each `spec.md` is the source for sizes and dependencies.

| Ticket | Title | Size | Waits for |
|---|---|---|---|
| [L4C-03](../tickets/L4C-03-lane-done-check/spec.md) | Lane done check | 0.75 h | C-01, L4A-13b, L4C-04 |
| [L4C-04](../tickets/L4C-04-appearance-themes-d50/spec.md) | Appearance: themes (D50) | 1.75 h | nothing |
