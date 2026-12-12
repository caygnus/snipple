---
id: L4A-05
title: "S2 spike: what each app's share intent delivers"
lane: lane-4a-android
size_h: 0.75
waits_for: [L4A-01]
blocks: [L4A-04a]
features: [F03]
---

# L4A-05: S2 spike: what each app's share intent delivers

## Why

Each app shares a post differently: some send only a link, some add text, some use short links. This spike records what seven real apps send, so the share parser is tested against real strings, not guesses.

## What it must do

- A debug-only probe, `SharePeekActivity` in the `debug` source set (its own `ACTION_SEND` `text/plain` filter, label "S2 probe"), logs with `Logger.d` the action, type, `EXTRA_TEXT`, `EXTRA_SUBJECT`, the `clipData` item count and the extras keys.
- On one phone, share a public post from Instagram (reel and photo post), TikTok, YouTube (video and Short), LinkedIn, X, Reddit and Chrome.
- Write `docs/research/s2-android-share.md`: one table row per app with app version, action and type, `EXTRA_TEXT` shape (post anonymised), `EXTRA_SUBJECT`, URL host (such as `lnkd.in`, `vm.tiktok.com`, `youtu.be`), tracking params, and whether the post's text is included.
- A "Changes" section: (a) whether `EXTRA_SUBJECT` should become `text` when the text is only a URL (adopt only if it holds for both YouTube and Chrome); (b) hosts no built-in adapter matches (`lnkd.in` expected), posted to the Lane 2 owner, not fixed here.
- Write one fixture file per app, `apps/android/app/src/test/resources/share/s2_{instagram,tiktok,youtube,linkedin,x,reddit,chrome}.json`, each `{"extra_text": "<anonymised EXTRA_TEXT>", "extra_subject": "<EXTRA_SUBJECT>" or null, "url": "<the URL the parser must return>", "text": "<the text it must return>" or null}`. The expected `url` and `text` follow L4A-04a's parse rule.

## Gives

- `docs/research/s2-android-share.md`.
- The seven S2 fixture files, read by L4A-04a's `SharedTextTest.s2Fixtures`.

## Uses

- The project and `Logger` from L4A-01. Nothing from L4A-04a: the probe and the fixture files need no parser.

## Out of scope

- Changing the parser: L4A-04a. New source adapters: Lane 2 (`pkg/sources`).

## Done when

the doc has 7 app rows and the 7 fixture files exist with those four keys (`for f in apps/android/app/src/test/resources/share/s2_*.json; do jq -e 'has("extra_text") and has("extra_subject") and has("url") and has("text")' "$f"; done` prints `true` 7 times). Running them against the parser is L4A-04a's `SharedTextTest.s2Fixtures`.

## Read first

- Lane overview: [docs/plans/lane-4a-android.md](../../plans/lane-4a-android.md)
- Plan: [plan.md](plan.md)
- Lane 4a "Review Focus" item 1.
- `docs/architecture.md`: "Device-side capture", "Spikes (compressed into the first hours of the build; see roadmap)"; decision 27.
