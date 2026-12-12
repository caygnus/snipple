---
id: L4A-12
title: "Import upload"
lane: lane-4a-android
size_h: 1.0
waits_for: [L4A-06a, L4A-06b, L4A-11]
blocks: [L4A-13a, L4A-16]
features: [F02]
---

# L4A-12: Import upload

## Why

New users already have hundreds of saves in Instagram or YouTube. This ticket uploads a platform's official export file from the phone and shows progress, and keeps people from forgetting while the export takes hours.

## What it must do

- No platform picker: the server detects the export. "Choose export file" uses `OpenDocument` with `*/*`.
- Upload streams through `ApiClient.send` as multipart (part `file`, no `platform` part), never reading the file into memory.
- Files over 100 MB (104,857,600 bytes) are refused before any request.
- Copy comes verbatim from `docs/plans/lane-2-fetcher-import.md` "Import screen copy" into `strings.xml`, including the Instagram **All time** warning (always shown) and the pace note.
- Progress: "{searchable} of {total} searchable · {waiting} waiting · {failed} couldn't be fetched"; done "Done. {searchable} saves are searchable."; total 0 "Nothing new: everything in this file was already saved."
- Errors: 413 "That file is over 100 MB. Export only Saved (Instagram) or playlists (YouTube) and try again."; 415 `unsupported_file`; 422 `unrecognised_export`; 429 `too_many_imports` "You have 3 imports running. Wait for one to finish."; an import's `error` shown as sent.
- Poll `getImport` every 2 s until done. Past imports show progress; platform names come from `PlatformsRepository.info` (`snipple` = "Snipple file").
- Waiting for your file (D47): after the how-to step, show a "Waiting for your file" state (also a card on Find) and schedule a local reminder 24 hours later ("Your Instagram file should be ready", `reminders` channel), cancelled when an upload starts.

## Gives

- `ImportsApi` (`Import`, `create(resolver, uri)`, `list`, `get`), `ContentBody`, `ImportViewModel`, `ImportScreen`, and the waiting state Find's card reads.

## Uses

- `ApiClient.send` and `import.json` from L4A-02; `PlatformsRepository` from L4A-06a; Find from L4A-06b.
- The `reminders` channel and `PushTray` from L4A-11 (for the 24-hour reminder); WorkManager from L4A-01's catalog.

## Out of scope

- Parsing exports and fetching items: Lane 2 (L2-10, L2-11). Opening Import from Start: L4A-04a; from You: L4A-13.

## Done when

that command passes.

## Read first

- Lane overview: [docs/plans/lane-4a-android.md](../../plans/lane-4a-android.md)
- Plan: [plan.md](plan.md)
- `docs/plans/lane-2-fetcher-import.md` "Import screen copy".
- `docs/architecture.md`: "Import"; decision 40.
- `docs/plans/README.md`: D47.
- `docs/brand/journeys.md` (J4; Import in "Page map" → "Android"), `docs/brand/voice.md`, `docs/brand/colour.md`.
