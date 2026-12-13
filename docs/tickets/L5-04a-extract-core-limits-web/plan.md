# L5-04a: Extract core, limits and web pages Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Extract core, limits and web pages (part 1 of 3 of L5-04 "Page extractors")

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-5-extension.md](../../plans/lane-5-extension.md) ("Global Constraints" apply to this ticket).

---

### L5-04a: Extract core, limits and web pages

Split from L5-04 (steps for `index`, `generic`, `limits`, `frame`, `media`). Depends on: L5-01 (S2's only input here, Firefox `content.fetch` in `fetchMedia`, is pinned below) · Blocks: L5-04b, L5-04c, L5-05a, L5-05b, L5-10 · Parallel with: L5-02, L5-03a, L5-03b · Size: 1.5 h · Features: F04

**Files**
- Create: `apps/extension/src/extract/{index,generic,frame}.ts`, `src/lib/limits.ts`, `src/entrypoints/extract.ts` (WXT `defineUnlistedScript`; `main` runs `const c = extract(document, new URL(location.href)); if (c.isPost && c.platform) { const f = captureFrame(document); if (f) c.frame = f; } return c;`, which becomes the `executeScript` result), `src/extract/media.ts` (`fetchMedia`, self-contained so it can be passed as `executeScript({ func })`).
- Test: `src/lib/limits.test.ts`, `src/extract/index.test.ts`, `src/extract/generic.test.ts`, `src/extract/frame.test.ts`, `src/extract/media.test.ts` (`// @vitest-environment happy-dom`).

**Interfaces**
```ts
export function extract(doc: Document, loc: URL): Capture;          // never throws; dispatch by host
export function isPostUrl(loc: URL): boolean;
export function platformOf(host: string): 'instagram'|'tiktok'|'youtube'|'linkedin'|'x'|'reddit'|'web';
export const LIMITS: { url: 2048; title: 500; text: 200000; summary: 2000; siteName: 200; language: 35; thumbnailUrl: 2048; note: 5000; mediaHints: 5;
  externalId: 200; authorName: 300; authorHandle: 100;   // A-08 SavedPost / Author; author.url and each media url use `url` (2048)
  audioBytes: 26214400; frameBytes: 5242880 };
export function clip(s: string | null | undefined, max: number): string | undefined; // trimmed; undefined when empty
export function fitUrl(url: string): string;                         // throws when it can't fit 2048
export function captureFrame(doc: Document): string | undefined;      // largest playing <video>, long side ≤ 1280 px, JPEG q 0.85
export async function fetchMedia(url: string, maxBytes: number): Promise<{ base64: string; type: string } | { error: 'too_large' | 'failed' }>;
```

**Rules** (pinned here; selectors and media sources come from `docs/research/s2-extension-capture.md`):
- `platformOf` strips `www.`, `m.`, `mobile.` and maps hosts exactly as A-08's `pkg/sources` adapters do, so client and server agree: `instagram.com` → `instagram`; `tiktok.com`, `vm.tiktok.com`, `vt.tiktok.com`, `tiktokv.com` → `tiktok`; `youtube.com`, `youtu.be`, `music.youtube.com` → `youtube`; `linkedin.com` → `linkedin`; `x.com`, `twitter.com` → `x`; `reddit.com`, `old.reddit.com`, `redd.it` → `reddit`; any other host (including suffix look-alikes such as `notyoutube.com`) → `web`.
- Field names are `Capture`'s camelCase (`externalId`, `publishedAt`, `thumbnailUrl`, `textPartial`, `siteName`); the rules below use the request's names only where they say `SavedPost`. `extract` keeps values at their read length; L5-05a's `planSave` clips text fields to `LIMITS` and drops ids and URLs that are too long.
- `SavedPost` fields: the body always goes in `text` (Instagram and TikTok caption, YouTube description, Reddit self text, LinkedIn and X post body, web page body); `title` only where the platform has one (YouTube video title, Reddit post title, web `og:title`), and never a decorated one (savedpost-shape rule 4): a web `og:title` ending in ` | `, ` - `, ` – `, ` — ` or ` · ` followed by the `og:site_name` is dropped, and `document.title` is never used; the pipeline fills an empty title. `externalId` (sent as `external_id`) from the URL where it carries the id, in A-08's form (Instagram shortcode, TikTok video id, YouTube video id, X status id, Reddit `t3_<id>` or, for a comment permalink, `t1_<cid>`, LinkedIn `urn:li:activity:<id>`, or the `urn:li:ugcPost:<n>` / `urn:li:share:<n>` written in a `/feed/update/` URL), else from the page per S2; `kind` from the URL (Instagram `/reel/<code>`, `/reels/<code>`, `/tv/<code>` → `video` (`/reels/` alone is the Reels feed, not a post), `/p/` → `post`; TikTok and YouTube `video`; X and LinkedIn `post`; Reddit `post`, a comment permalink `comment`; web `article` when `og:type` is `article`, else none); `publishedAt` (sent as `published_at`) from `<time datetime>`, JSON-LD `datePublished` or `article:published_time`, kept only if `Date.parse` succeeds, sent as ISO 8601; `author.url` only if `http(s)`. Whether the server then fetches is its call (lifecycle contract: adapters without media process `text` at once).
- `web`: `author.name` from `meta[name=author]` or `article:author`; `text` from the `innerText` of the first of `article`, `main`, `[role=main]`, `body` with runs of 3+ newlines collapsed to 2; when that is empty, `og:description` or `meta[name=description]`, with `textPartial: true`. `summary` from `og:description`, else `meta[name=description]`; `siteName` from `og:site_name`; `language` from `document.documentElement.lang` when it matches `^[A-Za-z]{2,3}(-[A-Za-z0-9]{1,8})*$` (on the six platforms `lang` is the viewer's UI locale, so it is not sent there). No `platform` sent.
- `media` hints: any direct `http(s)` video, audio or image URL the page exposes for this post (`<video src>`, `<source src>`, `og:video`, embedded JSON per S2), at most 5, never `blob:` or `data:`. The fetcher may use them; the extension also tries to fetch the first `audio`, else `video`, hint as bytes when L5-05a's `wantsAudio(capture)` is true.
- `thumbnailUrl` from `og:image`, kept only if `http(s)`.
- On a known platform with `isPostUrl` false, return `{ url, isPost: false }` and nothing else: saving a feed URL with the feed's text helps nobody.
- Until L5-04b and L5-04c add their platform extractors to the dispatch, a post on one of the six platforms returns `{ url, isPost: true }` (the URL-only fallback).
- Every field read is wrapped so a missing node yields `undefined`; only `textContent`/`innerText`/attribute values are read, never `innerHTML`.
- `fetchMedia` uses Firefox's `content.fetch` when it exists (page origin, per S2), else `fetch`; reads the body as a stream and aborts once `maxBytes` is exceeded. It references no import or outer variable (`executeScript({ func })` sends only the function's source); it returns `{ base64, type }` with `type` from `Content-Type`, `{ error: 'too_large' }` past `maxBytes`, `{ error: 'failed' }` on a rejected fetch or a non-2xx status.

- [ ] **Step 1: proposed tests (written only when asked, each justified in the PR).**
  - `index.test.ts`: `isPostUrl` true for `https://www.instagram.com/reel/C1a2B3/`, `https://www.tiktok.com/@a.b/video/7301234567890`, `https://www.youtube.com/watch?v=dQw4w9WgXcQ`, `https://youtube.com/shorts/abc123`, `https://youtu.be/dQw4w9WgXcQ`, `https://www.linkedin.com/posts/someone_topic-activity-7123-abcd`, `https://www.linkedin.com/feed/update/urn:li:activity:7123456/`, `https://x.com/someone/status/1790000000000000000`, `https://www.reddit.com/r/cooking/comments/1abcde/title/`, `https://www.instagram.com/reels/C1a2B3/`, `https://www.linkedin.com/feed/update/urn:li:ugcPost:7123456/`, `https://www.linkedin.com/feed/update/urn:li:share:7123456/`, `https://redd.it/1abcde`, `https://old.reddit.com/r/cooking/comments/1abcde/title/`, `https://twitter.com/someone/status/1790000000000000000`; false for `https://www.instagram.com/`, `https://www.instagram.com/reels/`, `https://www.linkedin.com/feed/`, `https://x.com/home`, `https://www.youtube.com/`, `https://www.reddit.com/r/cooking/`. `platformOf`: `'m.youtube.com'` → `'youtube'`, `'youtu.be'` → `'youtube'`, `'twitter.com'` → `'x'`, `'old.reddit.com'` → `'reddit'`, `'redd.it'` → `'reddit'`, `'vm.tiktok.com'` → `'tiktok'`, `'notyoutube.com'` → `'web'`, `'example.com'` → `'web'`. `empty document yields url only`: `extract(<empty doc>, 'https://example.com/a')` → `{ url: 'https://example.com/a', isPost: true }` with no other keys. `known platform feed is url only`: a document with `og:title` `T` and an `<article>` at `https://www.instagram.com/` → exactly `{ url: 'https://www.instagram.com/', isPost: false }`.
  - `generic.test.ts`: page with `<article>` and `<nav>` → `text` excludes the nav text and `platform` is absent; `og:title` `T` → `title === 'T'`; `og:title` `T | Example` with `og:site_name` `Example` → no `title`; `og:description` `D` → `summary === 'D'`; an empty body with `og:description` `D` → `text === 'D'` and `textPartial === true`; `og:site_name` `Example` → `siteName === 'Example'`; `<html lang="hi">` → `language === 'hi'`, `lang="not a tag!"` → absent; `og:type` `article` → `kind === 'article'`; `article:published_time` `2026-11-02T10:00:00+05:30` → `publishedAt === '2026-11-02T04:30:00.000Z'`, `not a date` → absent; `og:image` `javascript:x` → no `thumbnailUrl`; `media hints never carry blob: urls` (`<video src="blob:https://a.test/1">` and `<video src="https://cdn.test/v.mp4">` → `media` equals `[{ kind: 'video', url: 'https://cdn.test/v.mp4' }]`; seven `<video>` elements with `https:` sources → 5 hints).
  - `frame.test.ts`: `no video gives no frame` (empty document → `undefined`); `video not ready gives no frame` (`<video>` with `readyState` 0 → `undefined`). (happy-dom has no canvas; the drawing path is checked in L5-04b's manual run.)
  - `media.test.ts` (`fetch` stubbed): a 3-byte body with `Content-Type: audio/mp4` and `maxBytes` 5 → `{ base64: 'AQID', type: 'audio/mp4' }` (bytes 1, 2, 3); `fetchMedia aborts past maxBytes` (10-byte stream, `maxBytes` 5 → `{ error: 'too_large' }`); status 403 → `{ error: 'failed' }`; `fetch` rejects → `{ error: 'failed' }`; `uses content.fetch when present` (`globalThis.content = { fetch: stub }` → `stub` called, global `fetch` not).
  - `limits.test.ts`: `clip keeps within limit and drops a split surrogate` (`'a'.repeat(499) + '😀'` with max 500 → length 499, no lone surrogate); `clip('  ', 10)` → `undefined`; `long url loses query then fails` (`fitUrl` of a 2100-char URL whose path is 40 chars → origin + path, no `?`; a 2100-char path → throws).
- [ ] **Step 2:** `bun run --cwd apps/extension test -- extract/index extract/generic extract/frame extract/media limits` → FAIL.
- [ ] **Step 3:** Implement per the rules. `captureFrame` returns `undefined` on a tainted canvas (`SecurityError`) or when no `<video>` has `readyState >= 2`.
- [ ] **Step 4:** PASS.

**Done when:** `bun run --cwd apps/extension test -- extract/index extract/generic extract/frame extract/media limits` passes.
