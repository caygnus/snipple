# L4B-07: Import upload with progress Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Import upload with progress

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-4b-web.md](../../plans/lane-4b-web.md) ("Global Constraints" apply to this ticket).

---

### L4B-07: Import upload with progress

Depends on: L4B-03, L4B-05a (`platform-badge`) · Blocks: L4B-13, L4B-14 · Parallel with: L4B-04, L4B-05b, L4B-06 · Size: 2 h · Features: F02

**Files**
- Create: `apps/web/src/modules/import/import-page.svelte`, `apps/web/src/modules/import/components/import-row.svelte`, `apps/web/src/modules/import/lib/upload.ts`, `apps/web/src/modules/import/lib/upload.test.ts`, `apps/web/src/modules/import/lib/copy.ts`, `apps/web/src/routes/(app)/(shell)/import/+page.svelte`.

**Interfaces**
```ts
export const MAX_IMPORT_BYTES = 104_857_600;
export const IMPORT_ACCEPT = ".zip,.json,.ndjson,.csv";
export const SAVED_POST_SCHEMA_URL = "https://github.com/omkar273/snipple/blob/main/api/schemas/saved-post.v1.json";
export function uploadImport(o: {
  serverUrl: string; token: string; file: File; platform?: string; // a slug from listPlatforms
  onProgress: (fraction: number) => void; xhr?: () => XMLHttpRequest;
}): Promise<Import>; // POST <serverUrl>/v1/imports, multipart "file" (+ "platform"), Authorization: Bearer; resolves on 202
export function importPollInterval(i: Import | undefined): number | false; // 2000 for uploaded|parsing|running; false otherwise
export function uploadErrorMessage(status: number, body?: { message?: string }): string;
```
- XHR, not `openapi-fetch`, because fetch has no upload progress; the request shape and the `Import` type come from the generated schema (`paths["/v1/imports"]["post"]`).
- Before upload: a file over `MAX_IMPORT_BYTES` is refused in the page with the 413 copy (no request).
- `uploadErrorMessage`: 413, 415 `unsupported_file`, 422 `unrecognised_export` and 429 `too_many_imports` → Lane 2's "Errors by response" strings verbatim (e.g. 429 → "You have 3 imports running. Wait for one to finish."); 0 → "Upload interrupted. Check your connection and try again." (web-only, no server response); others → `errorMessage`.
- Page: platform select ("Detect automatically" = omitted, then every `listPlatforms` entry by name), file input, Upload (`Button busy`) with a `<progress>` bar from `onProgress`; after 202 the import appears at the top of the list. `listImports` lists imports; each `import-row` polls `getImport` with `refetchInterval: (q) => importPollInterval(q.state.data)` and shows `filename`, `platform-badge`, `format` (as text, e.g. `snipple.post.v1`), status, Lane 2's "Progress line", "Done" and "Done, nothing new" strings, `error` as text (server-set values shown as is), `finished_at`. A failed poll stops polling and shows the error (`refetchInterval` returns false when `q.state.status === "error"`).
- Copy (`copy.ts`): Lane 2's `docs/plans/lane-2-fetcher-import.md` "Import screen copy" strings verbatim (title, intro, how it works, the four platform instructions, "Other apps" (always shown), the Instagram warning always shown, the Instagram pace note, progress, done, errors). Web variant (D21, no bulk transcribe on web): Lane 2's "How it works (web)" string; every other string is unchanged. In the "Other apps" line the path `/api/schemas/saved-post.v1.json` links to `SAVED_POST_SCHEMA_URL` (new tab); the text stays Lane 2's. No other web-only line.

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR) (`upload.test.ts`, with a fake XHR class recording `open`, headers and `send`, and exposing `upload.onprogress`, `onload`, `onerror`): `sends multipart with file and platform` (method `POST`, URL `https://a.example/v1/imports`, header `Authorization: Bearer tok`, `FormData` has `file` and `platform=instagram`); `omits platform when detect`; `reports progress` (`loaded 50, total 200` → `onProgress(0.25)`); `resolves Import on 202`; `sends any slug as platform` (`platform=mastodon`); `rejects with Lane 2's 413, 415, 422 and 429 strings` (exact text), `network copy` (`onerror` → status 0); `importPollInterval` is 2000 for `uploaded`, `parsing`, `running` and `false` for `done`, `failed`, `undefined`.
- [ ] Step 2: FAIL. Step 3: Implement. Step 4: PASS.

**Done when:** `bun run --cwd apps/web test -- upload && bun run --cwd apps/web check-types` passes.
