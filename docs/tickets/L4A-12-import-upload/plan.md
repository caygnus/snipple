# L4A-12: Import upload Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Import upload

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-4a-android.md](../../plans/lane-4a-android.md) ("Global Constraints" apply to this ticket).

---

### L4A-12: Import upload

Depends on: L4A-06a, L4A-06b, L4A-11 · Blocks: L4A-16 · Parallel with: L4A-07 … L4A-10 · Size: 1 h · Features: F02

**Files** Create `$P/imports/ImportsApi.kt` (`Import` with `platform: String` and `format`; `create(resolver, uri)` streaming multipart through `ApiClient.send`, `list`, `get`), `$P/imports/ContentBody.kt` (an OkHttp `RequestBody` writing from `ContentResolver.openInputStream`, never reading the file into memory), `$P/imports/ImportViewModel.kt`, `$P/imports/ui/ImportScreen.kt` (no platform picker: the server detects the export; "Choose export file" via `ActivityResultContracts.OpenDocument` with `*/*`, since the server sniffs bytes and phones label CSV and NDJSON inconsistently; past imports with progress, platform shown through `PlatformsRepository.info`, `snipple` = "Snipple file"). Test: `$T/imports/ImportViewModelTest.kt`.

Copy: every string verbatim from `docs/plans/lane-2-fetcher-import.md` "Import screen copy" (title, intro, how it works, the four per-app steps, the Instagram **All time** warning shown always, the pace note), into `strings.xml` unchanged. Progress line "{searchable} of {total} searchable · {waiting} waiting · {failed} couldn't be fetched"; done "Done. {searchable} saves are searchable."; total 0 "Nothing new: everything in this file was already saved."; errors by response: 413 "That file is over 100 MB. Export only Saved (Instagram) or playlists (YouTube) and try again.", 415 `unsupported_file`, 422 `unrecognised_export`, 429 `too_many_imports` "You have 3 imports running. Wait for one to finish." (the other two also verbatim from that section); an import's `error` is shown as the server sent it.

- [ ] Step 1: Tests (the view model takes `name`, `size` and a `RequestBody` so no `ContentResolver` is needed): `multipartParts` (recorded body contains `name="file"; filename="saved_posts.json"`, and no `platform` part); `tooLarge` (size 104,857,601 → `state.error == R.string.import_error_413`, 0 requests); `unrecognised` (422 `unrecognised_export` → `R.string.import_error_unrecognised`); `tooManyImports` (429 `too_many_imports` → `R.string.import_error_too_many`); `progressLine` (searchable 120, total 300, waiting 170, failed 10 → "120 of 300 searchable · 170 waiting · 10 couldn't be fetched"); `nothingNew` (done with total 0 → the "Nothing new" string); `pollsUntilDone` (`getImport` answers running, running, done → 3 GETs 2 s apart, then none); `progress` (total 300, searchable 120 → `state.current.fraction == 0.4f`).
- [ ] Step 2: FAIL. **Step 3:** Implement. **Step 4:** `./gradlew testDebugUnitTest --tests '*ImportViewModel*'` → PASS.

**Waiting for your file (D47, `docs/brand/journeys.md`, approved 2026-12-13):** after the how-to step, Import shows a "Waiting for your file" state (also a card on Find) and schedules a local reminder for 24 hours later (WorkManager, a `reminders`-channel notification "Your Instagram file should be ready") that is cancelled when an upload starts. Progress shows counts ("1,240 of 2,000"). Test: the reminder is scheduled on entering the waiting state and cancelled on upload.

**Done when:** that command passes.
