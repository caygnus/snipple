---
id: L5-10
title: "Lane done check"
lane: lane-5-extension
size_h: 2.0
waits_for: [L5-01, L5-02, L5-03a, L5-03b, L5-04a, L5-04b, L5-04c, L5-05a, L5-05b, L5-06, L5-07, L5-09, L5-11, C-01]
blocks: [C-02]
features: [F04]
---

# L5-10: Lane done check

## Why

Proves the roadmap's promise for this lane: "Chrome and Firefox builds save with captions (and audio where the page allows)", against a real staging server, before the lane hands over to Phase C.

## What it must do

- Step 1 (fakes): `check-types` and `test` in `apps/extension` are all green, including the manifest, save-flow and store tests (the store test builds the zips itself, L5-09).
- Step 2 (fakes): the three store zips from L5-09 exist.
- Step 3 (staging, day 2 morning): dev builds with `WXT_DEFAULT_SERVER_URL=https://<staging-domain>`, loaded in Chrome (unpacked) and Firefox (temporary add-on).
- In each browser: sign in with Google; from the popup save one public Instagram reel, TikTok video, YouTube video, LinkedIn post, X post, Reddit post and article page; save one link through the context menu. On a platform S2 marked `hard load only`, open the post's own URL and hard-reload it (Ctrl+Shift+R) before opening the popup.
- For each item, check with `curl` on `/v1/items/<id>`, repeated every 30 s until `status` is final (`ready`, `failed`, `needs_retry`, `over_quota`, `blocked`), at most 5 minutes: `source: "extension"`, the right `platform`, `external_id` and `author` where S2 found them, `caption` length > 0, and, on every platform with S2 audio verdict `yes` or `hard load only`, the popup said "Audio: from this page" and `transcript` > 0 once `ready`. An item still not final after 5 minutes is recorded ✗ with its status.
- The staging access token comes from the background console and is never committed.
- Step 4: append a "Day-2 results" table (platform × browser: caption ✓/✗, audio from page ✓/✗/n.a.) to `docs/research/s2-extension-capture.md`; take two 1280×800 screenshots (preview, result) into `apps/extension/store/`.
- Step 5: if C-01 did not merge Lane 1, run Step 3 at C-02 instead and say so in the team channel.

## Gives

- The "Day-2 results" table in `docs/research/s2-extension-capture.md`.
- Two store screenshots in `apps/extension/store/` for C-08.

## Uses

- Every ticket of this lane (L5-01, L5-02, L5-03a, L5-03b, L5-04a–c, L5-05a, L5-05b, L5-06, L5-07, L5-09, L5-11).
- The C-01 staging server with Google sign-in on and both extension redirect URLs added.

## Out of scope

- Google sign-in with the store-assigned Chrome ID (C-04 step 3), store submissions (C-08).
- How well the server summarises and transcribes (Lane 1, C-03); over-quota display with real billing (C-03 path 4).

## Done when

Steps 1-2 pass, and the Step 4 "Day-2 results" table shows every platform saved with text in both browsers and audio on each platform S2 marked `yes` or `hard load only`.

## Read first

- Lane overview: [docs/plans/lane-5-extension.md](../../plans/lane-5-extension.md)
- Plan: [plan.md](plan.md)
- `docs/roadmap.md` (Lane 5 row); `docs/plans/phase-c-integrate-ship.md` C-01, C-02.
- `docs/architecture.md` "Device-side capture" and "Spikes (compressed into the first hours of the build; see roadmap)" (S2).
