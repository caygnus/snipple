---
id: L2-11
title: "`import_file` worker"
lane: lane-2-fetcher-import
size_h: 1.75
waits_for: [L2-10]
blocks: [L2-14]
features: [F02]
---

# L2-11: `import_file` worker

## Why

After an upload, the user expects every saved link to show up at once, with the author, date, caption and folders the export carries, and no duplicates. This worker parses the uploaded export safely, turns it into items and folders, and restores items the user once deleted (D37), so the import becomes searchable from metadata right away.

## What it must do

- `limitFS` reads zips without extracting to disk: refuses an entry declaring over 64 MB, cuts each file at 64 MB + 1 byte (a lying header → `errExportTooLarge`, its own error, not `media.ErrTooLarge`), allows ≤500 opens and ≤256 MB in total, and refuses `..` names. A non-zip upload is a single-file FS exposing the file under the import's stored `filename` (L2-10 ran `Detect` on that same name).
- `ImportFileWorker` (timeout 5 min), in order:
  1. Load the active import; missing → `JobCancel`; not `uploaded`/`parsing` → nil; else set `parsing`.
  2. Open the upload; missing → `failed` E5.
  3. Parse with `sources.ParsePostFile` or the adapter's `ExportParser`; run each post through `sources.Normalize` (errors are skipped and counted), clamp with `clampPost` to the `SavedPost` limits (lane Global Constraints), dedupe by canonical URL (collections unioned, earliest `SavedAt` kept). Over 20,000 posts or `errExportTooLarge` → `failed` E4; 0 posts → `failed` E3.
  4. In one `WithUser` tx: insert items in batches of 1,000 following A-04's `SavedPost` → columns mapping (`source import`, `status queued`, `url` verbatim, `saved_at` default `now()`). An archived duplicate is restored (content, status and `import_id` kept) and counted `restored`; an active duplicate is skipped. Create folders only where no active one has that name, compared case-insensitively against A-04's `(user_id, lower(name)) where record_status = 'active'` index (`origin='import'`, links `added_by='import'`, D46); archived folders and links stay archived. Then set the import `running` with `total` = inserted rows.
  5. After commit, delete `imports/<id>/`, clear `upload_path`, log `import_parsed` {`import_id`, `platform`, `found`, `inserted`, `restored`, `skipped`, `collections`}.
  6. On a failure status, track `import_finished` `{platform, count: 0, failed: 0}`. On the last attempt, set `failed` E6 and `CaptureError(err, {kind: "import_file"})`.
- An imported item that already has a folder from its export is not auto-filed (D46).
- Logs never contain URLs, captions, file names or handles.

## Gives

- `limitFS` (an `fs.FS` over a zip or a single file) and `errExportTooLarge`.
- `clampPost(p sources.SavedPost) sources.SavedPost`.
- `ImportFileWorker` for `jobs.ImportFile`, plus its queries in `internal/repository/postgres/imports/queries.sql`.

## Uses

- The import row, upload path and `detect` result from L2-10.
- `ParsePostFile`, the four `ExportParser`s and `full.json` from L2-08; `sources.Normalize` and `Registry` from A-08.
- Column mapping and `record_status` from A-04; `media.Store`, `jobs.ImportFile` from A-07; `analytics.Client` from A-02.

## Out of scope

- Picking imported items for fetching and finishing the import: L2-14 (with L2-07's functions).
- Fetching the items: L2-13a and L2-13b.

## Done when

`cd server && go test ./internal/service/imports/ -run 'LimitFS|ImportFile|ImportPostFile|Archived' -count=1` → `ok`.

## Read first

- Lane overview: [docs/plans/lane-2-fetcher-import.md](../../plans/lane-2-fetcher-import.md)
- Plan: [plan.md](plan.md)
- [docs/architecture.md](../../architecture.md): "Import", "Platform-neutral data layer", "Data model (schema `app`)", "Folders and auto-filing", "Logging"; decisions 1, 35, 37, 40 and 47.
- README D37, D43 and D46 in [docs/plans/README.md](../../plans/README.md).
