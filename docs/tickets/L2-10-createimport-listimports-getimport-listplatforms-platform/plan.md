# L2-10: `createImport`, `listImports`, `getImport`, `listPlatforms`, platform icons Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `createImport`, `listImports`, `getImport`, `listPlatforms`, platform icons

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-2-fetcher-import.md](../../plans/lane-2-fetcher-import.md) ("Global Constraints" apply to this ticket).

---

### L2-10: `createImport`, `listImports`, `getImport`, `listPlatforms`, platform icons
Depends on: L2-07, L2-08 · Blocks: L2-11 · Parallel with: L2-01…L2-04, L2-12, L2-13a–c · Size: 1.25 h · Features: F02

**Files** Create `server/internal/service/imports/{platforms.go,detect.go,platforms_test.go,isolation_test.go}`, `server/internal/api/v1/imports/{handlers.go,handlers_test.go}`, `server/internal/repository/postgres/imports/queries.sql`. Modify `server/internal/app/services.go`.

**Interfaces:**
- `newHandlers(pool *pgxpool.Pool, rc *river.Client[pgx.Tx], reg *sources.Registry, store *media.Store, cfg *config.Configuration, an *analytics.Client, logger *zap.Logger) api.Handlers` (it reads only `cfg.Server.PublicURL`) sets `CreateImport`, `ListImports`, `GetImport` and `ListPlatforms`, returned from `provideHandlers` (`internal/app/services.go`).
- `detect(r io.ReaderAt, size int64, filename string, reg *sources.Registry) (slug, format string, err error)`:
  - Zip (magic `PK\x03\x04`): for each entry, run every adapter's `ExportParser.Detect(entry.Name, first 4 KB)` (the full path inside the zip); the first match wins.
  - Any single file: `Detect(filename, head)`, where `filename` is the stored name: `path.Base` of the part's file name, cut to 200 runes, or `"export"` when empty. L2-11's single-file `limitFS` exposes the file under this same name.
  - Otherwise, if `sources.LooksLikePostFile(head)` → `("snipple", "snipple.post.v1")`.
  - Else `ErrUnrecognised`.
  - An adapter's format is `<slug>-export`. The `platform` form field is used only when detection finds nothing and that slug's adapter has an `ExportParser`, or when it is `snipple`.
- `createImport`:
  1. Sniff the first 512 bytes: zip, JSON/NDJSON or CSV text, else 415 `unsupported_file`. The part's `Content-Type` is ignored (A-03). Sniffing and `detect` use `ReadAt` on the `multipart.File` (Huma's `huma.FormFile` embeds it; it implements `io.ReaderAt`), which doesn't move the read offset, so step 4's `store.Put` reads the file from byte 0 and nothing touches disk before detection succeeds.
  2. `detect`; failure → 422 `unrecognised_export`.
  3. ≥3 active imports in `uploaded|parsing|running` → 429 `too_many_imports`.
  4. `id := types.GenerateUIDWithPrefix(types.PrefixImport)`, then `store.Put(ctx, "imports/<id>/upload", file, maxUpload)` with package `var maxUpload int64 = 100 << 20` (a var only so the test can lower it). `errors.Is(err, media.ErrTooLarge)` → `store.Delete("imports/<id>/")` and 413 `file_too_large`, no row. (A-03's `MaxBodyBytes` 100 MB usually answers 413 first; this is the backstop.)
  5. `WithUser`: insert the import (`platform`, `format`, `filename` base ≤200 runes or `"export"`, `upload_path`), then `InsertTx(jobs.ImportFile)`. On error, `store.Delete("imports/<id>/")`.
  6. After commit, `analytics.Track(..., "import_started", {platform, format})`. Respond 202.
- Counts are computed on read, over active items with `import_id = any(@ids)`:
  - `total` = count
  - `searchable` = `processed_at is not null`
  - `failed` = `processed_at is null and status in ('failed','blocked','needs_retry')`
  - `waiting` = the rest
  - `listImports` returns the newest 50 active imports. `getImport` returns 404 for a missing, archived or other user's import.
- `listPlatforms` (no auth): `reg.All()` → `[]PlatformInfo{slug, name, icon_url: PUBLIC_URL + "/platform-icons/" + slug + ".svg"}`, sorted by name.
- Raw route `app.Route{Pattern: "GET /platform-icons/{slug}", …}`:
  - The slug must match `^[a-z0-9-]+\.svg$`; strip the suffix and look it up in the registry. A miss → 404.
  - 200 with the adapter's `Info.Icon` and headers `Content-Type: image/svg+xml`, `Cache-Control: public, max-age=86400`, `X-Content-Type-Options: nosniff`, `Content-Security-Policy: default-src 'none'; style-src 'unsafe-inline'; sandbox`.

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR) (`humatest`, `testdb`, `media.New(t.TempDir())`, analytics against a fake PostHog):
  - `TestCreateImportInstagramZip`: 202 with `platform "instagram"`, `format "instagram-export"`, `status "uploaded"`; the file is in the store; `ImportFile` inserted; `import_started` tracked with exactly `{platform, format}`.
  - `TestCreateImportPostFile`: NDJSON → `platform "snipple"`, `format "snipple.post.v1"`.
  - `TestCreateImportDetectsPlatform`: every L2-08 fixture, zipped.
  - `TestCreateImportUnrecognised` → 422, no row, no file.
  - `TestCreateImportBadType` (PNG) → 415.
  - `TestCreateImportExcelCSVType`: LinkedIn CSV sent as `application/vnd.ms-excel` → 202.
  - `TestCreateImportTooMany` → 429.
  - `TestCreateImportTooBig`: with `maxUpload = 1 << 20` (restored by `t.Cleanup`), a valid zip padded to 1 MB + 1 byte → 413 `file_too_large`, no import row, and nothing under `imports/` in the store.
  - `TestGetImportCounts`: ready+processed ×2, blocked+processed, failed, blocked unprocessed, queued ×2, over_quota, plus one archived item → `total 8, searchable 3, failed 2, waiting 3`.
  - `TestArchivedImportHidden`: an archived import → 404 on get, absent from the list.
  - `TestImportsIsolation`: B's token on A's import → 404.
  - `TestListPlatforms`: 7 entries; the instagram `icon_url` ends `/platform-icons/instagram.svg`; works without a token.
  - `TestPlatformIconHeaders`: 200 with the four headers; `/platform-icons/nope.svg` and `/platform-icons/..%2fx.svg` → 404.
- [ ] Step 2: FAIL. **Step 3:** Implement. **Step 4:** PASS. A-09's `TestQueriesFilterArchived` passes for `internal/repository/postgres/imports/queries.sql`.

**Done when:** `cd server && go test ./internal/service/imports/ -run 'CreateImport|GetImport|ArchivedImport|ImportsIsolation|ListPlatforms|PlatformIcon' -count=1` → `ok`.
