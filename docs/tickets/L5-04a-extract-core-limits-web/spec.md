---
id: L5-04a
title: "Extract core, limits and web pages"
lane: lane-5-extension
size_h: 1.5
waits_for: [L5-01]
blocks: [L5-04b, L5-04c, L5-05a, L5-05b, L5-10]
features: [F04]
split_from: L5-04
---

# L5-04a: Extract core, limits and web pages

## Why

When the user clicks Save, the extension reads the page they are on and turns it into a `SavedPost`. This part builds the reader's core: the entry script, platform detection, the field limits, the reader for ordinary web pages, and the frame and media helpers. Platform readers plug into it in L5-04b and L5-04c.

## What it must do

- `extract(doc, loc)` never throws and dispatches by host. An empty document yields `{ url, isPost: true }` and nothing else.
- `platformOf` strips `www.`, `m.`, `mobile.` and maps these hosts exactly (A-08's list), anything else `web`: `instagram.com`; `tiktok.com`, `vm.tiktok.com`, `vt.tiktok.com`, `tiktokv.com`; `youtube.com`, `youtu.be`, `music.youtube.com`; `linkedin.com`; `x.com`, `twitter.com`; `reddit.com`, `old.reddit.com`, `redd.it`.
- `isPostUrl` is true for the post URLs in the plan's test list (including Instagram `/reels/<code>`, LinkedIn `urn:li:ugcPost:` and `urn:li:share:` URLs, `redd.it/<id>` and `old.reddit.com`) and false for home pages and feeds (including Instagram `/reels/` alone). On a known platform with `isPostUrl` false, return `{ url, isPost: false }` only.
- Until L5-04b and L5-04c land, a post on one of the six platforms returns `{ url, isPost: true }`.
- Web pages: `text` from the first of `article`, `main`, `[role=main]`, `body` (3+ newlines collapsed to 2); if empty, the description with `textPartial: true`. `summary`, `siteName`, `language` (only if it matches `^[A-Za-z]{2,3}(-[A-Za-z0-9]{1,8})*$`), `author.name`, `kind: 'article'` when `og:type` is `article`. No `platform` sent.
- `title` from `og:title`, dropped when it ends in a separator plus the site name; `document.title` is never used.
- `publishedAt` only if `Date.parse` succeeds, as ISO 8601. `author.url` and `thumbnailUrl` only if `http(s)`.
- `media` hints: direct `http(s)` URLs only, at most 5, never `blob:` or `data:`.
- Only `textContent`, `innerText` and attribute values are read, never `innerHTML`; a missing node yields `undefined`.
- `LIMITS` exactly as the plan (A-03 and A-08 limits, including `author.name` 300, `author.handle` 100, `external_id` 200); `clip` trims, returns `undefined` when empty and never leaves a split surrogate; `fitUrl` drops the query to fit 2048, else throws. `extract` does not clip; L5-05a's `planSave` applies every limit.
- Capture fields use `Capture`'s camelCase names (`externalId`, `publishedAt`, `thumbnailUrl`, `textPartial`, `siteName`); L5-05a maps them to the request's snake_case.
- `captureFrame`: largest playing `<video>`, long side ≤ 1280 px, JPEG q 0.85; `undefined` on a tainted canvas or when no video has `readyState >= 2`. `extract` never sets `frame`; the `extract.ts` entry sets `frame = captureFrame(document)` on posts with a `platform` only.
- `fetchMedia` is self-contained (L5-05b passes it as `executeScript({ func: fetchMedia, args: [url, maxBytes] })`), uses `content.fetch` when it exists, streams the body and aborts past `maxBytes`.

## Gives

- `extract`, `isPostUrl`, `platformOf`, `LIMITS`, `clip`, `fitUrl`, `captureFrame`, `fetchMedia`.
- `src/entrypoints/extract.ts` (built as `/extract.js` for `executeScript`).

## Uses

- `Capture` and the WXT project from L5-01.
- Media-fetch behaviour per browser, pinned in the plan (`content.fetch` when it exists, as on Firefox, else `fetch`); L5-02's `docs/research/s2-extension-capture.md` confirms it later, so this ticket does not wait for L5-02.

## Out of scope

- The six platform readers (L5-04b: Instagram, TikTok, YouTube; L5-04c: LinkedIn, X, Reddit).
- Deciding whether to fetch audio and sending the save (L5-05a, L5-05b).

## Done when

`bun run --cwd apps/extension test -- extract/index extract/generic extract/frame extract/media limits` passes.

## Read first

- Lane overview: [docs/plans/lane-5-extension.md](../../plans/lane-5-extension.md)
- Plan: [plan.md](plan.md)
- `docs/architecture.md` "Platform-neutral data layer" (decision 34) and "Device-side capture".
- `docs/research/savedpost-shape.md` (rule 4, decorated titles); A-03 limits and A-08 host rules in `docs/plans/phase-a-foundation.md`.
- `docs/plans/README.md` D29, D43.
