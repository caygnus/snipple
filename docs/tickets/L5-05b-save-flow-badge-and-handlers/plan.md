# L5-05b: Save flow, badge and message handlers Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Save flow, badge and message handlers (part 2 of 2 of L5-05 "Save flow in the background")

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-5-extension.md](../../plans/lane-5-extension.md) ("Global Constraints" apply to this ticket).

---

### L5-05b: Save flow, badge and message handlers

Split from L5-05 (capture, audio fetch, requests, state, badge, handlers). Depends on: L5-03a, L5-03b, L5-04a, L5-05a · Blocks: L5-06, L5-07, L5-10 · Parallel with: L5-04b, L5-04c · Size: 1.75 h · Features: F04

**Files**
- Create: `apps/extension/src/lib/save.ts`; modify `src/lib/handlers.ts` (cases `capture`, `save`).
- Test: `src/lib/save.flow.test.ts`; add cases to `src/lib/handlers.test.ts`.

**Interfaces**
- Consumes: `createItem` (`POST /v1/items`, CreateItemRequest → 201/200 CreateItemResponse `{item, duplicate, requeued, restored}`), `uploadItem` (`POST /v1/items/upload`, multipart `meta` + `audio`? + `frames`?), `backgroundApi`, `handleMessage`, `ensureServer`, `fetchMedia`, `planSave`, `toSaveError`, `wantsAudio`, `audioHint`, `MAX_AUDIO_BYTES`.
- Produces:
```ts
export async function captureTab(tabId: number): Promise<Capture>;   // executeScript files ['/extract.js']; refusal → { url: (await browser.tabs.get(tabId)).url ?? '', isPost: true, restricted: true }
export async function saveTab(tabId: number, c: Capture, extra: { note?: string; collectionId?: string }): Promise<SaveState>;
export async function saveUrl(url: string, tabId?: number): Promise<SaveState>;   // context menu: URL only; no tabId → no state, no badge
// handlers.ts additions
//   { type: 'capture', tabId }                         → captureTab(tabId)
//   { type: 'save', tabId, capture, note, collectionId } → saveTab(tabId, capture, { note, collectionId })
```
- State lives in `storage.session` key `save:<tabId>` (survives the popup closing; cleared with the browser session). Badge per tab via `browser.action.setBadgeText({ tabId, text })`: `…` saving, `✓` saved, `!` error.

**Flow** (`saveTab`): `ensureServer()` → state `saving`, badge `…` → if `c.restricted`: URL-only `createItem` when `c.url` is `http(s)`, else `error unsupported_page` with no request → if `wantsAudio(c)`: `executeScript({ target: { tabId }, func: fetchMedia, args: [audioHint(c), MAX_AUDIO_BYTES] })`, `{ base64, type }` → `Blob` of that type, anything else → no audio → `frames` = `c.frame` as one `image/jpeg` Blob (decoded from the data URL) → `planSave` (throws → `error rejected`, no request) → `create`: `POST /v1/items` JSON; `upload`: `FormData` with `meta` = `JSON.stringify(plan.meta)` (a string), `audio`, one `frames` part per frame, sent as `client.POST('/v1/items/upload', { body: form as never, bodySerializer: (b) => b })`; 413 or 415 → once more as `POST /v1/items` with `plan.meta` → 2xx: `saved` with `itemId = item.id`, `savedAt = item.saved_at`, `duplicate`, `requeued`, `withAudio` (true only when the upload itself succeeded); error: `toSaveError(status)` or `'network'` → store state, set badge. `saveUrl(url, tabId)` = the same from `planSave({ url, isPost: true }, null, [], {})`.

- [ ] **Step 1: proposed tests (written only when asked, each justified in the PR).**
  - `save.flow.test.ts` setup: `fakeBrowser.reset()` before each; `await storage.setItem('local:server', { baseUrl: 'https://sb.test', config: { supabase_url: 'https://ref.supabase.co', supabase_anon_key: 'k', web_app_url: 'https://sb.test', … } })`; `vi.mock('./auth', () => ({ getAccessToken: vi.fn(async () => 'tok') }))`; `vi.spyOn(browser.scripting, 'executeScript')` and `vi.spyOn(browser.action, 'setBadgeText')` with `mockResolvedValue` (fakeBrowser does not implement them); `fetch` stubbed with schema-typed bodies.
  - Cases: `saveUrl('https://www.instagram.com/reel/ABC/', 7)` → exactly one request `POST https://sb.test/v1/items` with header `Authorization: Bearer tok` and JSON body `{"url":"https://www.instagram.com/reel/ABC/","source":"extension"}`; `save:7` phase `saved`; badge text for tab 7 is `✓`. `saved state carries saved_at and flags` (response `{ item: { id: 'i1', saved_at: '2026-03-03T10:00:00Z', … }, duplicate: true, requeued: false, restored: true }` → state has `itemId: 'i1'`, `savedAt: '2026-03-03T10:00:00Z'`, `duplicate: true`, `requeued: false`). `upload 413 retries as createItem` → second request `POST /v1/items` with JSON, `withAudio: false`. `401 sets signed_out and badge "!"`. `capture failure still saves the url` (`captureTab(7)`: `executeScript` rejects, `tabs.get(7)` → `{ url: 'https://example.com/a' }` → `restricted`; `saveTab` then sends one `createItem` with that URL). `saveUrl('javascript:alert(1)', 7)` → no request, `unsupported_page`. `url too long is rejected without a request` (2100-character path → no request, `rejected`). `audio fetched in page becomes the upload's audio part` (`vi.mock('./audio', async (orig) => ({ ...(await orig()), wantsAudio: () => true }))`; capture with hint `{ kind: 'audio', url: 'https://cdn.test/a.m4a' }`; `executeScript` called once with `{ target: { tabId: 7 }, func: fetchMedia, args: ['https://cdn.test/a.m4a', MAX_AUDIO_BYTES] }` and no `world` key, resolving `[{ result: { base64: 'AAAA', type: 'audio/mp4' } }]` → one `POST /v1/items/upload` whose `audio` part is a Blob of type `audio/mp4` and size 3; `withAudio: true`). `audio fetch failure falls back to createItem` (result `{ error: 'too_large' }` → one `POST /v1/items`). `multipart carries meta as text` → the upload's `FormData` has `meta` as a string that parses to the CreateItemRequest, `audio` a Blob of type `audio/mp4`, one `frames` part `image/jpeg`. `context-menu save without a tab still saves` (`saveUrl('https://a.test/x')` → one request; no `session:save:*` key; `setBadgeText` not called). `no capture text is logged` (spies on `console.log`, `info`, `warn`, `error`, `debug`; `saveTab` with `text: 'secret caption'` → no call argument contains `'secret caption'` or `'tok'`).
  - `handlers.test.ts` additions: `capture message runs the extractor in the tab` (`executeScript` with `{ target: { tabId: 7 }, files: ['/extract.js'] }` resolving `[{ result: capture }]` → reply deep-equals `capture`); `save message returns the SaveState` (`{ type: 'save', tabId: 7, capture: { url: 'https://a.test/x', isPost: true } }` → reply `phase === 'saved'`).
- [ ] **Step 2:** `bun run --cwd apps/extension test -- save.flow handlers` → FAIL.
- [ ] **Step 3: Implement** the flow above. The background never logs capture fields or tokens.
- [ ] **Step 4:** PASS.

**Done when:** `bun run --cwd apps/extension test -- save.flow handlers` passes.
