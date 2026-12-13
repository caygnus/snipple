# L5-05a: Save plan, audio rule and error codes Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Save plan, audio rule and error codes (part 1 of 2 of L5-05 "Save flow in the background")

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-5-extension.md](../../plans/lane-5-extension.md) ("Global Constraints" apply to this ticket).

---

### L5-05a: Save plan, audio rule and error codes

Split from L5-05 (the pure functions: `planSave`, `toSaveError`, the audio rule). Depends on: L5-02 (the `AUDIO_VERDICT` / `MAX_SCRIPT_RESULT_CHARS` block), L5-04a · Blocks: L5-05b, L5-06, L5-10 · Parallel with: L5-03b, L5-04b, L5-04c · Size: 1.25 h · Features: F04

**Files**
- Create: `apps/extension/src/lib/audio.ts`, `src/lib/plan.ts`.
- Test: `src/lib/audio.test.ts`, `src/lib/plan.test.ts`.

**Interfaces**
```ts
// audio.ts (no Supabase; the popup imports it)
type Slug = 'instagram' | 'tiktok' | 'youtube' | 'linkedin' | 'x' | 'reddit' | 'web';
export const AUDIO_VERDICT: Record<Slug, 'yes' | 'hard load only' | 'no'>;   // copied from S2's block
export const MAX_SCRIPT_RESULT_CHARS: number;                                // copied from S2's block
export const MAX_AUDIO_BYTES: number;    // Math.min(LIMITS.audioBytes, Math.floor(MAX_SCRIPT_RESULT_CHARS * 3 / 4))
export function audioHint(c: Capture): string | undefined;   // first 'audio' hint url, else first 'video' hint url
export function wantsAudio(c: Capture): boolean;             // (AUDIO_VERDICT[c.platform ?? 'web'] ?? 'no') !== 'no' && audioHint(c) !== undefined
// plan.ts
type Req = components['schemas']['CreateItemRequest'];
export type SavePlan = { kind: 'create'; body: Req } | { kind: 'upload'; meta: Req; audio: Blob; frames: Blob[] };
export function planSave(c: Capture, audio: Blob | null, frames: Blob[], extra: { note?: string; collectionId?: string }): SavePlan; // throws when fitUrl throws
export function toSaveError(status: number | 'network'): SaveErrorCode;
```

**Mapping** (`Capture` → `Req`; a field missing or empty after this is left out): `url` = `fitUrl(c.url)`; `source` = `'extension'`; `platform`; `external_id` = `externalId` (dropped if > `LIMITS.externalId`); `kind`; `title` = `clip(title, 500)`; `text` = `clip(text, 200000)`; `text_partial` = `textPartial` (only with `text`); `summary` = `clip(summary, 2000)`; `site_name` = `clip(siteName, 200)`; `language` (dropped if > 35); `author` = `{ name: clip(name, 300), handle: clip(handle, 100), url (dropped if > 2048) }`, left out when all three are empty; `published_at` = `publishedAt`; `thumbnail_url` = `thumbnailUrl` (dropped if > 2048); `media` = hints with `url.length <= 2048`, first 5; `note` = `clip(extra.note, 5000)`; `collection_id` = `extra.collectionId`. Never `frame`, `isPost`, `restricted`, `saved_at`, `collections`, `extra`.

- [ ] **Step 1: proposed tests (written only when asked, each justified in the PR).**
  - `plan.test.ts` (`planSave`): `create when no media` (`{url:'https://x.com/a/status/1', isPost:true, platform:'x', externalId:'1', text:'p', author:{handle:'a'}}` → `{kind:'create', body:{url, source:'extension', platform:'x', external_id:'1', text:'p', author:{handle:'a'}}}`, no other keys); `capture fields map to snake_case` (`{url:'https://www.youtube.com/watch?v=dQw4w9WgXcQ', isPost:true, platform:'youtube', externalId:'dQw4w9WgXcQ', kind:'video', title:'T', text:'p', author:{name:'N', handle:'h', url:'https://youtube.com/@h'}, publishedAt:'2026-11-02T04:30:00.000Z', thumbnailUrl:'https://i.ytimg.com/vi/x/hq.jpg', media:[{kind:'video', url:'https://cdn.test/v.mp4'}], frame:'data:image/jpeg;base64,AA'}` → `body` deep-equals `{url, source:'extension', platform:'youtube', external_id:'dQw4w9WgXcQ', kind:'video', title:'T', text:'p', author:{name:'N', handle:'h', url:'https://youtube.com/@h'}, published_at:'2026-11-02T04:30:00.000Z', thumbnail_url:'https://i.ytimg.com/vi/x/hq.jpg', media:[{kind:'video', url:'https://cdn.test/v.mp4'}]}`, no `frame` key); `source fields pass through` (`kind: 'article', summary: 's', text: 't', textPartial: true, siteName: 'E', language: 'hi'` → `body.kind === 'article'`, `body.summary === 's'`, `body.text_partial === true`, `body.site_name === 'E'`, `body.language === 'hi'`); `limits are applied` (title of 600 `a` → length 500; `author.name` of 400 → 300; `author.handle` of 150 → 100; `externalId` of 201 characters → no `external_id`; a hint whose URL is 2049 characters is dropped and the other kept; `thumbnailUrl` of 2049 → no `thumbnail_url`); `url that cannot fit throws` (a 2100-character path → `planSave` throws); `media hints pass through` (two hints → `body.media` deep-equals them, also in `meta` when uploading); `upload when audio` (1 KB audio + 1 frame → `kind 'upload'`, `frames.length === 1`, `meta.source === 'extension'`); `frames without audio become create`; `audio over the cap is dropped` (`MAX_AUDIO_BYTES + 1` bytes → `create`); `frame over 5 MB is dropped`; `note and collection pass through` (`note: 'n'`, `collectionId: '6f1c…'` → `body.note === 'n'`, `body.collection_id === '6f1c…'`); `empty strings omitted` (`text: ''`, `author: {}` → no `text` or `author` key). `toSaveError`: 401 → `signed_out`, 429 → `rate_limited`, 400, 403, 404, 409, 413, 415, 422 → `rejected`, 500/502/503 → `server_error`, `'network'` → `server_unreachable`.
  - `audio.test.ts`: `MAX_AUDIO_BYTES === Math.min(LIMITS.audioBytes, Math.floor(MAX_SCRIPT_RESULT_CHARS * 3 / 4))`; `audio hint prefers audio` (hints `[image, video v, audio a]` → `a`; `[image, video v]` → `v`; `[image]` → `undefined`); for every platform `p` whose `AUDIO_VERDICT[p] !== 'no'`: `wantsAudio({ url, isPost: true, platform: p, media: [{ kind: 'audio', url: 'https://cdn.test/a.m4a' }] }) === true` and with no hints `false`; for every platform whose verdict is `no`, and for a capture with no `platform` and a video hint: `false`; `AUDIO_VERDICT.web === 'no'`.
- [ ] **Step 2:** `bun run --cwd apps/extension test -- lib/plan lib/audio` → FAIL.
- [ ] **Step 3: Implement.** Copy the S2 block into `audio.ts` unchanged; write the mapping above in `planSave`.
- [ ] **Step 4:** PASS.

**Done when:** `bun run --cwd apps/extension test -- lib/plan lib/audio` passes.
