---
id: L5-04c
title: "LinkedIn, X and Reddit extractors"
lane: lane-5-extension
size_h: 1.0
waits_for: [L5-02, L5-04a]
blocks: [L5-10]
features: [F04]
split_from: L5-04
---

# L5-04c: LinkedIn, X and Reddit extractors

## Why

On LinkedIn, X and Reddit, the extension should save the post's own text, author and id, not just the URL, so the user can find it later by what they remember. This part adds the readers for those three platforms to the core from L5-04a.

## What it must do

- One reader per platform (`linkedin.ts`, `x.ts`, `reddit.ts`), added to the dispatch in `src/extract/index.ts`.
- The body always goes in `text` (Reddit self text, LinkedIn and X post body). `title` only for the Reddit post title.
- `externalId` (sent as `external_id`) from the URL where it carries the id, in A-08's form (X status id, Reddit `t3_<id>` or `t1_<cid>` for a comment permalink, LinkedIn `urn:li:activity:<id>`, or the `urn:li:ugcPost:<n>` / `urn:li:share:<n>` written in a `/feed/update/` URL); else from the page per S2.
- `kind` from the URL (X and LinkedIn `post`; Reddit `post`, a comment permalink `comment`).
- `publishedAt` only if `Date.parse` succeeds, as ISO 8601; `author.url` and `thumbnailUrl` only if `http(s)`.
- No `summary`, `siteName` or `language` on these platforms (`lang` is the viewer's UI locale).
- Embedded JSON is used only when its post id equals the id in the URL; otherwise DOM and meta only, and no `media` from it. These sites change posts without a page load, so stale JSON would save another post's text under this URL.
- A feed URL returns `{ url, isPost: false }` only.
- `media` hints: direct `http(s)` URLs only, at most 5, never `blob:` or `data:`; where S2 found a media URL, it is `media[0]`.
- Selectors and media sources come from the S2 table; only `textContent`, `innerText` and attribute values are read.
- Tests per platform on the S2 fixtures, each loaded at the URL in its first-line `<!-- url: … -->` comment: `post.html` (text, `Fixture Author` / `fixture_author`, id, kind), `feed.html`, and `ignores embedded JSON whose id differs from the URL` (`stale.html`, where L5-02 wrote one).
- Manual check: one real post per platform in Chrome and Firefox through `executeScript`, compared with the S2 table.

## Gives

- `src/extract/linkedin.ts`, `src/extract/x.ts`, `src/extract/reddit.ts`, wired into `extract`. Nothing other tickets import directly.

## Uses

- `extract`, `isPostUrl`, `platformOf`, `LIMITS`, `clip` from L5-04a; `Capture` from L5-01.
- Fixtures and the S2 table (selectors, embedded JSON id field, media sources) from L5-02.

## Out of scope

- Instagram, TikTok and YouTube (L5-04b); web pages, limits, frame and media helpers (L5-04a).
- Fetching the audio bytes and sending the save (L5-05a, L5-05b).

## Done when

`bun run --cwd apps/extension test -- extract/linkedin extract/x extract/reddit` passes, and the manual run returns a non-empty `text` on LinkedIn, X and Reddit in both browsers.

## Read first

- Lane overview: [docs/plans/lane-5-extension.md](../../plans/lane-5-extension.md)
- Plan: [plan.md](plan.md)
- `docs/research/s2-extension-capture.md` (from L5-02).
- `docs/architecture.md` "Platform-neutral data layer" (decision 34) and "Device-side capture".
- `docs/research/savedpost-shape.md`; A-08 URL rules in `docs/plans/phase-a-foundation.md`.
- `docs/plans/README.md` D29, D43.
