# L2-03: yt-dlp runner, outcome classification, ffmpeg media, `/prepare` Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** yt-dlp runner, outcome classification, ffmpeg media, `/prepare`

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-2-fetcher-import.md](../../plans/lane-2-fetcher-import.md) ("Global Constraints" apply to this ticket).

---

### L2-03: yt-dlp runner, outcome classification, ffmpeg media, `/prepare`
Depends on: L2-02 · Blocks: L2-04 · Parallel with: L2-07…L2-11 · Size: 2.5 h · Features: F02

**Files** Create `server/pkg/fetch/{ytdlp.go,classify.go,media.go,caption.go,ytdlp_test.go,classify_test.go,media_test.go,caption_test.go,testdata/ytdlp/*.json,testdata/ytdlp/carousel.jsonl,testdata/rolling.vtt}`. Modify `server/pkg/fetch/server.go` (the `/fetch` media path, `/prepare` and `/caption` replace L2-01's 501 stubs).

**Interfaces:**
- `YtDlpArgs(t Target, want, itemDir, proxy, url string) []string`, exact order (exported: L2-06's gate runs the real binary with this argv):
  - Common: `--ignore-config --no-cache-dir --no-playlist --use-extractors <strings.Join(t.Extractors, ",")> --proxy <proxy> --socket-timeout 20 --retries 1 --extractor-retries 1 --no-warnings --ignore-no-formats-error --dump-json`.
  - `metadata` adds `--skip-download`.
  - `media` adds `--no-simulate --downloader native --max-filesize 100M --match-filters !is_live --no-part --no-mtime --restrict-filenames -f "ba[abr<=96]/ba/b[height<=480]/w,bv*[height<=480]/wv*/b[height<=480]/w" -o <itemDir>/dl.%(format_id)s.%(ext)s`.
  - Last: `-- <url>`.
  - Audio and video download as separate files with no merge. A muxed-only site downloads one file, because both selectors produce the same name.
  - An empty `t.Extractors` → `unsupported` without running yt-dlp.
  - Run timeout: `context.WithTimeout(ctx, 45*time.Second)` for `metadata`, `170*time.Second` for `media`.
- `classify(exit error, stderr string, t Target) (blocked bool, reason, code string)`, first match wins (case-insensitive substrings):
  - `t.Blocked != nil && t.Blocked(stderr)` → blocked `platform_block`
  - `HTTP Error 429` → blocked `rate_limited`
  - `Private video`, `This video is private`, `login required`, `This account is private` → `private`
  - `Video unavailable`, `has been removed`, `HTTP Error 404`, `does not exist`, `content isn't available` → `gone`
  - `Unsupported URL` → `unsupported`
  - `larger than max-filesize` → `too_large`
  - `errors.Is(exit, context.DeadlineExceeded)` → `timeout`
  - anything else → `fetch_failed`
  - When A-13's `docs/research/s3-vps-fetch.md` lands, refine these strings from it.
- JSON output. No field is mapped here: yt-dlp's keys mean different things per extractor, so each adapter maps them (L2-16).
  - stdout holds one JSON object per line, one per playlist entry (an Instagram carousel or a multi-video X post prints several). The lines, in order, become `Entries`, ≤20.
  - `Kind` is decided before trimming: `video` when any entry has formats, else `image` when one has a thumbnail, else `text`. `DurationSeconds` = the `duration` of the first entry with formats.
  - Each entry is decoded with `json.Decoder.UseNumber()`, stripped of `formats`, `requested_formats`, `requested_downloads`, `thumbnails`, `heatmap` and `http_headers`, with `automatic_captions` cut to the keys ending `-orig` (yt-dlp lists machine translations for every language) and every caption track cut to its `vtt` format, then re-encoded.
  - In media mode, if the timeout kills yt-dlp after it printed the JSON, keep the metadata and set `too_large`: `Tools.Run` returns the stdout it read before the kill (L2-01's `ExecRun` contract), so `errors.Is(err, context.DeadlineExceeded)` with at least one complete JSON line → `Entries` and `Kind` from those lines, `Error:"too_large"`, and no ffmpeg run.
- `prepareAudio(ctx, tools, in, out) (seconds int, truncated bool, err error)`:
  - Each ffprobe and ffmpeg run gets `context.WithTimeout(ctx, 60*time.Second)`.
  - `ffprobe <safe> -of json -show_entries format=duration -i in`, then `ffmpeg <safe> -i in -vn -ac 1 -ar 16000 -c:a aac -b:a 48k -t 600 -y out`.
  - `seconds = min(ceil(d), 600)`, `truncated = d > 600`.
  - A non-regular input or a refused demuxer → `ErrUnsupportedMedia`.
- `extractFrames(ctx, tools, video, dir string, d float64) ([]string, error)` (`d` = the video file's duration in seconds from ffprobe): `-ss <p·d> -i video -frames:v 1 -vf scale='min(1280,iw)':-2 -q:v 3 -y frame-N.jpg` for p = 0.1, 0.5, 0.9.
- After a media download:
  - Each `dl.*` file is probed once: `ffprobe <safe> -of json -show_entries format=duration:stream=codec_type -i <file>`. The audio source is the first file with a `codec_type` `audio` stream; the video source is the first with `video` (a muxed file is both).
  - Write `audio.m4a` and `frame-1..3.jpg`, delete the `dl.*` files, and return paths relative to `MediaDir`.
  - `/prepare` turns `items/<id>/upload-audio` into `audio.m4a`.
- `/caption` (`caption.go`): validates `item_id` like `/fetch`, GETs `url` through the proxy client (`newProxyClient(proxy, 20*time.Second)`, ≤2 MB, the page redirect rules), accepts only a body starting `WEBVTT`, and returns plain text: the header, `NOTE` and `STYLE` blocks, cue ids and timing lines dropped, `<…>` tags stripped, entities decoded, a line equal to the one before it dropped (YouTube's rolling auto-captions repeat each line), joined with `\n`, ≤200,000 runes. Not WebVTT → `unsupported`; no text → `no_text`. Nothing is written to disk.

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR):
  - `TestYtDlpArgsMetadata` and `TestYtDlpArgsMedia` (Target `{Extractors: ["instagram.*"]}`): exact slices; both contain `--proxy`, `--ignore-config` and `--use-extractors instagram.*`; none contains `generic`, `--exec` or `--ffmpeg-location`.
  - `TestNoExtractorsNoYtDlp`: 0 `Run` calls.
  - `TestYtDlpTimeouts`: the fake `Run` records `ctx.Deadline()`: a `metadata` fetch's yt-dlp call ends 45 s ± 1 s after the call, a `media` fetch's 170 s ± 1 s, and every ffprobe/ffmpeg call 60 s ± 1 s.
  - `TestMediaTimeoutAfterJSONKeepsMetadata`: for a `media` fetch the fake `Run` returns one `reel.json` line as stdout plus `context.DeadlineExceeded` → 200 with `Error:"too_large"`, 1 entry, `Kind:"video"`, and no ffprobe/ffmpeg call.
  - `TestClassify`: a table with one row per rule above, including a custom `Blocked` that matches `"empty media response"`, and a `Target` with a nil `Blocked` (no panic, falls through to the substrings).
  - `TestFetchKind`: `testdata/ytdlp/reel.json` → `Kind:"video"`, `DurationSeconds:31`; `photo.json` → `Kind:"image"`.
  - `TestFetchEntries`: `carousel.jsonl` (3 lines) → 3 `Entries` in order, none with a `formats` key; a line with `"id": 7253412088251534594` as a number re-encodes as `7253412088251534594`, not `7.253412088251535e+18`; `youtube.json` keeps only `automatic_captions.en-orig`, with one `vtt` track.
  - `TestCaptionToText`: `rolling.vtt` → the exact expected text, with no timings, no `<c>` tags and no repeated line; an HTML body → `unsupported`; the request went through the fake proxy.
  - `TestNoFormatsFallsBackToPage`.
  - `TestFfmpegArgsAreSafe`: every call has both whitelists before `-i`, and its input is inside the item dir.
  - `TestPrepareRefusesSymlink` → 422, 0 `Run` calls.
- [ ] Step 2: FAIL. **Step 3:** Implement. **Step 4:** PASS. The real-binary checks run in L2-06.

**Done when:** `cd server && go test ./pkg/fetch/ -run 'YtDlp|NoExtractors|Classify|FetchKind|FetchEntries|MediaTimeout|Caption|NoFormats|Ffmpeg|Prepare' -count=1` → `ok`.
