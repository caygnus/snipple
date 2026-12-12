---
id: L2-03
title: "yt-dlp runner, outcome classification, ffmpeg media, `/prepare`"
lane: lane-2-fetcher-import
size_h: 2.5
waits_for: [L2-02]
blocks: [L2-04]
features: [F02]
---

# L2-03: yt-dlp runner, outcome classification, ffmpeg media, `/prepare`

## Why

Reels, TikToks and YouTube videos need yt-dlp for their metadata and media, and ffmpeg to turn that media into the audio and frames the pipeline reads. Both tools are risky with untrusted input, so this ticket runs them with fixed, locked-down arguments, sorts every failure into a clear outcome, and turns caption files into plain text so a transcript can come for free.

## What it must do

- `YtDlpArgs` (exported, so L2-06's gate runs the real argv) builds the exact argument list in the plan: always `--ignore-config --no-cache-dir --no-playlist --use-extractors <list> --proxy <proxy> --socket-timeout 20`; media adds `--downloader native --max-filesize 100M` and the format and output flags. Never `generic`, `--exec` or `--ffmpeg-location`.
- An empty `Target.Extractors` → `unsupported` without running yt-dlp.
- `classify` maps stderr to an outcome, first match wins: `Target.Blocked` (when not nil) → `platform_block`; `HTTP Error 429` → `rate_limited`; then `private`, `gone`, `unsupported`, `too_large`, `timeout`, else `fetch_failed`, using the plan's substrings.
- No yt-dlp field is mapped here. Each stdout line becomes one entry in `Entries` (≤20), decoded with `UseNumber`, stripped of `formats`, `thumbnails` and the other listed keys, `automatic_captions` cut to `-orig` keys and `vtt`.
- `Kind` is `video` when an entry has formats, else `image` with a thumbnail, else `text`. `DurationSeconds` is the first entry with formats.
- Run timeouts: yt-dlp 45 s for `metadata`, 170 s for `media`; each ffprobe and ffmpeg run 60 s; the `/caption` GET 20 s.
- If the timeout kills a media download after the JSON was printed, keep the metadata and report `too_large` (`ExecRun` returns the stdout read before the kill, L2-01).
- ffmpeg/ffprobe always start with both whitelists, take only regular files inside the item directory, and write `audio.m4a` (mono 16 kHz AAC 48 kbit/s, ≤600 s) and 3 frames at 10/50/90 % (width ≤1280). `dl.*` files are deleted.
- `/prepare` turns `items/<id>/upload-audio` into `audio.m4a`; a symlink or refused input → 422.
- `/caption` fetches a WebVTT file through the proxy (20 s, ≤2 MB) and returns plain text (no timings, tags or repeated lines, ≤200,000 runes). Not WebVTT → `unsupported`; empty → `no_text`.

## Gives

- `YtDlpArgs(t Target, want, itemDir, proxy, url string) []string` (exported for L2-06)
- `classify(exit error, stderr string, t Target) (blocked bool, reason, code string)`
- `prepareAudio(ctx, tools, in, out) (seconds int, truncated bool, err error)`, `extractFrames(ctx, tools, video, dir string, d float64) ([]string, error)`, `ErrUnsupportedMedia`
- Working media path of `/fetch`, plus `/prepare` and `/caption`.

## Uses

- `Target`, `Tools`, `FetchResponse`, `Caption*`, `Prepare*` and the server from L2-01.
- `newProxyClient`, `codeError` and the page fallback from L2-02; `ExecRun` from L2-01.

## Out of scope

- Per-platform extractor lists and block strings: L2-04.
- Mapping entries to `SavedPost` fields: L2-16.
- Real-binary checks (extractor names, ffmpeg playlist attacks): L2-06.
- Deciding when to fetch captions: L2-13c.

## Done when

`cd server && go test ./pkg/fetch/ -run 'YtDlp|NoExtractors|Classify|FetchKind|FetchEntries|MediaTimeout|Caption|NoFormats|Ffmpeg|Prepare' -count=1` → `ok`.

## Read first

- Lane overview: [docs/plans/lane-2-fetcher-import.md](../../plans/lane-2-fetcher-import.md)
- Plan: [plan.md](plan.md)
- [docs/architecture.md](../../architecture.md): "Fetcher (mode `fetcher`, own image)", "Fetcher image"; decisions 7 and 26.
- `docs/research/post-shapes-instagram-tiktok-x.md` (yt-dlp keys per extractor); A-13's `docs/research/s3-vps-fetch.md` when it lands.
