---
id: L4B-07
title: "Import upload with progress"
lane: lane-4b-web
size_h: 2.0
waits_for: [L4B-03, L4B-05a]
blocks: [L4B-13, L4B-14]
features: [F02]
---

# L4B-07: Import upload with progress

## Why

Export files from Instagram, TikTok, YouTube and LinkedIn land on a laptop, so the web app is where most people upload them. The page shows real upload progress, then each import's counts climbing until it is done, with clear words when a file is wrong.

## What it must do

- Upload with XHR (fetch has no upload progress): `POST <serverUrl>/v1/imports`, multipart `file` plus optional `platform` slug, `Authorization: Bearer <token>`; resolves on 202 with the `Import`.
- Accept `.zip,.json,.ndjson,.csv`, at most 104857600 bytes. A bigger file is refused in the page with the 413 copy and no request.
- `uploadErrorMessage`: 413, 415 `unsupported_file`, 422 `unrecognised_export` and 429 `too_many_imports` give Lane 2's "Errors by response" strings verbatim (429: "You have 3 imports running. Wait for one to finish."). Status 0: "Upload interrupted. Check your connection and try again." Anything else: `errorMessage`.
- Page: platform select ("Detect automatically" = omitted, then every `listPlatforms` entry by name), file input, Upload button (busy) and a `<progress>` bar. After 202 the import appears at the top of the list.
- `listImports` lists imports. Each row polls `getImport` every 2000 ms while status is `uploaded`, `parsing` or `running`, and stops on `done`, `failed` or a failed poll (then shows the error).
- Each row shows `filename`, platform badge, `format` as text, status, Lane 2's "Progress line", "Done" and "Done, nothing new" strings, the server's `error` as is, and `finished_at`.
- Copy: Lane 2's "Import screen copy" verbatim, using the web "How it works" (no bulk transcribe sentence), and its "Other apps" line always shown, unchanged; in that line the path `/api/schemas/saved-post.v1.json` links to `SAVED_POST_SCHEMA_URL` in a new tab. No other web-only line.

## Gives

- `modules/import/lib/upload.ts`: `MAX_IMPORT_BYTES`, `IMPORT_ACCEPT`, `SAVED_POST_SCHEMA_URL`, `uploadImport`, `importPollInterval`, `uploadErrorMessage`.
- `modules/import/lib/copy.ts`, `import-page.svelte`, `components/import-row.svelte`, route `routes/(app)/(shell)/import/+page.svelte`.

## Uses

- `getRuntime`, `errorMessage`, `platformsQuery` from L4B-03.
- `platform-badge.svelte` from L4B-05a.
- `createImport`, `listImports`, `getImport`, `listPlatforms` from L2-10; `paths["/v1/imports"]["post"]` and `Import` types from A-03.
- The import screen copy in `docs/plans/lane-2-fetcher-import.md`.
- `Button`, `Alert` from L5-11.

## Out of scope

- Parsing the files and processing imported saves: Lane 2 (L2-10, L2-11).
- Bulk transcribe on web (D21).
- The `import_upload` tap: L4B-14.

## Done when

`bun run --cwd apps/web test -- upload && bun run --cwd apps/web check-types` passes.

## Read first

- Lane overview: [docs/plans/lane-4b-web.md](../../plans/lane-4b-web.md) (Review Focus 5)
- Plan: [plan.md](plan.md)
- [docs/plans/lane-2-fetcher-import.md](../../plans/lane-2-fetcher-import.md) "Import screen copy (Lanes 4a and 4b use these strings verbatim)".
- [docs/architecture.md](../../architecture.md): "Import", "Platform-neutral data layer"; decision 34.
- [docs/plans/README.md](../../plans/README.md): D21.
- [docs/brand/journeys.md](../../brand/journeys.md) "Journeys" (J10); [docs/brand/voice.md](../../brand/voice.md) "Tone rules".
