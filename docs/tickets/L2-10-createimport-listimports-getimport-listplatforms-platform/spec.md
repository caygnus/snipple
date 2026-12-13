---
id: L2-10
title: "`createImport`, `listImports`, `getImport`, `listPlatforms`, platform icons"
lane: lane-2-fetcher-import
size_h: 1.25
waits_for: [L2-07, L2-08]
blocks: [L2-11]
features: [F02]
---

# L2-10: `createImport`, `listImports`, `getImport`, `listPlatforms`, platform icons

## Why

The import screen needs to upload an export, see which platform it came from, and watch progress as items become searchable. Clients also need the list of supported platforms and their icons. This ticket builds those endpoints on the contract Phase A fixed.

## What it must do

- `createImport`, in order:
  1. Sniff the first 512 bytes: zip, JSON/NDJSON or CSV text, else 415 `unsupported_file`. The part's `Content-Type` is ignored (a LinkedIn CSV sent as `application/vnd.ms-excel` is accepted).
  2. `detect` the platform; nothing found → 422 `unrecognised_export`, with no row and no file left behind. Sniffing and `detect` read the part through `io.ReaderAt` (`multipart.File` implements it), which leaves the read offset at 0, so nothing is written before detection succeeds and `store.Put` still gets the whole file.
  3. 3 or more active imports in `uploaded|parsing|running` → 429 `too_many_imports`.
  4. Store the upload at `imports/<id>/upload` (≤100 MB) with an `types.GenerateUIDWithPrefix(types.PrefixImport)` id. `media.ErrTooLarge` → delete `imports/<id>/` and answer 413 `file_too_large`, with no row.
  5. In one `WithUser` tx, insert the import (`platform`, `format`, `filename` base ≤200 runes or `"export"`, `upload_path`) and an `ImportFile` job; on error delete `imports/<id>/`.
  6. After commit, track `import_started` with exactly `{platform, format}`. Respond 202.
- `detect`: in a zip, the first entry (by its full path, `zip.File.Name`) any adapter's `ExportParser.Detect` matches wins; a single file is checked by its stored name (the part's base file name, ≤200 runes, else `"export"`; the same name L2-11's `limitFS` exposes) and head; else a `snipple.post.v1` file → `("snipple", "snipple.post.v1")`; else `ErrUnrecognised`. The `platform` form field is used only as the plan allows.
- Counts are computed on read over active items: `total`, `searchable` (`processed_at` set), `failed` (unprocessed and `failed`/`blocked`/`needs_retry`), `waiting` (the rest).
- `listImports` returns the newest 50 active imports. `getImport` → 404 for a missing, archived or other user's import.
- `listPlatforms` needs no auth and returns every registry adapter with `icon_url = PUBLIC_URL + "/platform-icons/<slug>.svg"`, sorted by name.
- `GET /platform-icons/{slug}`: slug must match `^[a-z0-9-]+\.svg$` and exist, else 404. 200 with `Content-Type: image/svg+xml`, `Cache-Control: public, max-age=86400`, `X-Content-Type-Options: nosniff`, `Content-Security-Policy: default-src 'none'; style-src 'unsafe-inline'; sandbox`.
- Every query filters `record_status = 'active'`; A-09's `TestQueriesFilterArchived` passes for `internal/repository/postgres/imports/queries.sql`.

## Gives

- `CreateImport`, `ListImports`, `GetImport`, `ListPlatforms` handlers (from `provideHandlers`) and the icon route.
- `detect(r io.ReaderAt, size int64, filename string, reg *sources.Registry) (slug, format string, err error)`, `ErrUnrecognised`.
- `newHandlers(pool, rc, reg, store, cfg, an, logger) api.Handlers`.

## Uses

- Import contract types, `PlatformInfo` and the raw route from A-03; `jobs.ImportFile` from A-07; `media.Store`; `analytics.Client` from A-02.
- `ExportParser.Detect` and `sources.LooksLikePostFile` from L2-08.
- Migration 00200 from L2-07.

## Out of scope

- Parsing and inserting the export: L2-11.
- The import screen in the apps: Lanes 4a and 4b.
- The Caddy route for `/platform-icons/*` (lane contract change 3, Phase A).

## Done when

`cd server && go test ./internal/service/imports/ -run 'CreateImport|GetImport|ArchivedImport|ImportsIsolation|ListPlatforms|PlatformIcon' -count=1` → `ok`.

## Read first

- Lane overview: [docs/plans/lane-2-fetcher-import.md](../../plans/lane-2-fetcher-import.md)
- Plan: [plan.md](plan.md)
- [docs/architecture.md](../../architecture.md): "Import", "Tenant isolation (applies to every component)", "Data model (schema `app`)", "Product analytics, errors and flags (PostHog)"; decisions 32, 35 and 37.
