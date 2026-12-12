---
id: L5-02
title: "S2 spike: what an MV3 extension can capture"
lane: lane-5-extension
size_h: 2.5
waits_for: [A-GATE, L5-01]
blocks: [L5-04b, L5-04c, L5-05a, L5-10]
features: [F04]
---

# L5-02: S2 spike: what an MV3 extension can capture

## Why

Before writing page readers we need to know, per platform, what an MV3 extension can actually read: text, author, ids, and whether it can get the audio itself. This answers architecture spike S2 for the extension. It is time-boxed and builds nothing; anything not capturable falls back to URL plus caption.

## What it must do

- Platforms: Instagram, TikTok, YouTube, LinkedIn (required); X and Reddit (selectors only).
- Required platforms: 3 public posts each (one video, one image or text, one reached by in-site navigation from a feed): Chrome signed out and signed in, Firefox signed out (Firefox only differs in fetch behaviour, Step 2). X and Reddit: one post each, Chrome signed out.
- Record: post URL patterns and how a feed differs; sources for title, text, author (name, handle, profile URL), external id, published time and thumbnail, in order of reliability; whether each survives in-site navigation; the embedded JSON's post id field.
- Media: `<video>` `src` kind (`blob:` or `https:`), whether a file or audio-only URL is exposed, its size, whether `fetch(url)` from the page works (status, `Access-Control-Allow-Origin`, cookies, `Referer`).
- Frame: whether `canvas.drawImage(video)` then `toDataURL('image/jpeg')` throws (tainted) or returns a frame.
- In Firefox, inside the built extension, try both `fetch` and `content.fetch` and record which works.
- Confirm a 35,000,000-character string returns from `scripting.executeScript` in both browsers (25 MB of audio is 34,952,536 base64 characters); if not, record the largest size that does.
- Treat the plan's Step 4 list as hypotheses to confirm or reject, not facts.
- Write one table: platform rows; URL pattern, field sources, survives navigation, media URL source, fetchable (Chrome / Firefox), frame capture, and an **audio verdict** `yes` / `hard load only` / `no`. A failed page fetch means `no` (no CDN permissions in v1); note the CDN origin for after v1.
- Fixtures: `post.html` and `feed.html` per platform, and `stale.html` per platform that has embedded JSON, hand-written with the real structure, ids and attribute names but invented text. Never copy real captions or usernames. Every fixture's first line is `<!-- url: <the URL to test it at> -->` (the URLs in the plan); the author is `Fixture Author`, handle `fixture_author`; ids are in A-08's form; `stale.html` sits at a URL whose id differs from its embedded JSON's id.
- End the research doc with one fenced `ts` block holding `AUDIO_VERDICT` and `MAX_SCRIPT_RESULT_CHARS` exactly as the plan shows, which L5-05a copies into code.

## Gives

- `docs/research/s2-extension-capture.md`: per-platform selectors, sources and audio verdict.
- `apps/extension/src/extract/fixtures/<platform>/{post.html,feed.html,stale.html}` for the six platforms.
- `AUDIO_VERDICT` and `MAX_SCRIPT_RESULT_CHARS` in a fenced `ts` block at the end of that doc (L5-05a copies them into `src/lib/audio.ts`).

## Uses

- The built extension from L5-01 for the in-extension checks (Step 2 and Step 3), which is why this ticket waits for L5-01. Step 1's browser checks need no code and may start before it lands.

## Out of scope

- Writing any extractor (L5-04a, L5-04b, L5-04c). L5-04a does not wait for this ticket: its only S2 dependency, `fetchMedia` using `content.fetch` on Firefox, is pinned in its plan.
- Android share-intent capture (the other half of S2, in Lane 4a).
- The day-2 results table on real saves (L5-10).

## Done when

`docs/research/s2-extension-capture.md` has a verdict for all four required platforms and ends with the `AUDIO_VERDICT` / `MAX_SCRIPT_RESULT_CHARS` block; `ls apps/extension/src/extract/fixtures/*/post.html | wc -l` and `ls apps/extension/src/extract/fixtures/*/feed.html | wc -l` each print `6`; `head -1` of every fixture is a `<!-- url: ... -->` line.

## Read first

- Lane overview: [docs/plans/lane-5-extension.md](../../plans/lane-5-extension.md)
- Plan: [plan.md](plan.md)
- `docs/architecture.md` "Spikes (compressed into the first hours of the build; see roadmap)" (S2) and "Device-side capture".
- `docs/research/savedpost-shape.md` and `docs/research/post-shapes-*.md` for the fields each platform has.
- `docs/plans/README.md` D27.
