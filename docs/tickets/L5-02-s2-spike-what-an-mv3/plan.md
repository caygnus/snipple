# L5-02: S2 spike: what an MV3 extension can capture Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** S2 spike: what an MV3 extension can capture

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-5-extension.md](../../plans/lane-5-extension.md) ("Global Constraints" apply to this ticket).

---

### L5-02: S2 spike: what an MV3 extension can capture

Depends on: A-GATE, L5-01 (Steps 2–3 run in its build; Step 1 needs no code and may start at A-GATE) · Blocks: L5-04b, L5-04c, L5-05a, L5-10 · Parallel with: L5-03a, L5-03b, L5-04a · Size: 2.5 h (time-boxed) · Features: F04

Answers architecture spike S2 for the extension. Anything not capturable falls back to URL + caption; the spike decides per platform, it does not build.

**Files:** Create `docs/research/s2-extension-capture.md`; `apps/extension/src/extract/fixtures/<platform>/{post.html,feed.html}` for all six and `stale.html` for each platform with embedded JSON (hand-written minimal HTML that copies the structure, ids and attribute names seen on real pages, with invented text: never copied captions or real usernames).

**Fixture conventions** (L5-04b and L5-04c tests rely on them): line 1 of every fixture is `<!-- url: <URL> -->` and the test loads the fixture at that URL; the author is name `Fixture Author`, handle `fixture_author`; the post's own embedded JSON (where the platform has it) carries the same id as the URL. URLs:

| Platform | `post.html` | `feed.html` | `stale.html` (embedded JSON describes the `post.html` id) |
|---|---|---|---|
| instagram | `https://www.instagram.com/reel/C1a2B3c4D5e/` | `https://www.instagram.com/` | `https://www.instagram.com/reel/C9z8Y7x6W5v/` |
| tiktok | `https://www.tiktok.com/@fixture_author/video/7301234567890123456` | `https://www.tiktok.com/foryou` | `https://www.tiktok.com/@fixture_author/video/7309876543210987654` |
| youtube | `https://www.youtube.com/watch?v=dQw4w9WgXcQ` | `https://www.youtube.com/` | `https://www.youtube.com/watch?v=aBcDeFgHiJk` |
| linkedin | `https://www.linkedin.com/feed/update/urn:li:activity:7123456789012345678/` | `https://www.linkedin.com/feed/` | `https://www.linkedin.com/feed/update/urn:li:activity:7000000000000000001/` |
| x | `https://x.com/fixture_author/status/1790000000000000000` | `https://x.com/home` | `https://x.com/fixture_author/status/1790000000000000001` |
| reddit | `https://www.reddit.com/r/cooking/comments/1abcde/fixture_title/` | `https://www.reddit.com/r/cooking/` | `https://www.reddit.com/r/cooking/comments/1zzzzz/other_title/` |

A platform where Step 1 finds no embedded JSON gets no `stale.html` (the table says `none` in its embedded-JSON column), and L5-04b/L5-04c skip that platform's stale test.

- [ ] **Step 1:** For each of Instagram, TikTok, YouTube, LinkedIn (required), open 3 public posts (one video, one image or text, one reached by in-site navigation from a feed) in Chrome signed out and signed in, and in Firefox signed out; for X and Reddit (selectors only), one post each in Chrome signed out (their verdict is `no`: the server fetches). In DevTools (Chrome's console runs with the page's origin, like a Chrome content script), record:
  - post URL patterns and how a feed or home page differs;
  - title, text, author (name, handle, profile URL), external id, published time and thumbnail sources in order of reliability (DOM selector, JSON-LD, `og:*` meta, embedded JSON), and whether each survives in-site navigation;
  - the embedded JSON's post id field, so L5-04b and L5-04c can drop it when it describes another post;
  - media: the `<video>` `src` kind (`blob:` from MSE, or `https:`), whether a progressive file or an audio-only file URL appears in the DOM or embedded JSON, its size, and whether `fetch(url)` from the page succeeds (status, `Access-Control-Allow-Origin`, whether cookies or `Referer` matter);
  - whether `canvas.drawImage(video)` then `toDataURL('image/jpeg')` throws (tainted) or returns a frame.
- [ ] **Step 2:** Repeat the fetch and frame checks inside the built extension (L5-01 output, `executeScript` from the background console) in Firefox, where content-script `fetch` may run with the extension's origin: try both `fetch` and `content.fetch` (Firefox's page-origin fetch) and record which works.
- [ ] **Step 3:** From the background console, `executeScript({ target: { tabId }, func: () => 'a'.repeat(35_000_000) })` in both browsers (25 MB of audio is 34,952,536 base64 characters); if it fails, halve and bisect to the largest length that returns, per browser. `MAX_SCRIPT_RESULT_CHARS` is the smaller of the two browsers' results (35000000 when both pass).
- [ ] **Step 4:** Hypotheses to confirm or reject (not facts): Instagram reels play through MSE and expose a DASH manifest with an audio-only file in embedded JSON on hard loads only; TikTok's rehydration JSON carries `desc`, author `uniqueId`, a `playAddr` mp4 that needs the page's cookies, and a `music.playUrl` audio file; YouTube exposes no fetchable audio (signed MSE streams), only title, description and channel; LinkedIn video players carry mp4 sources in a data attribute; X plays HLS.
- [ ] **Step 5:** Write `docs/research/s2-extension-capture.md`: one table, rows = platforms, columns = post URL pattern, title / text / author / external id / published-time sources, survives navigation, media URL source, fetchable from page (Chrome / Firefox), frame capture, **audio verdict** (`yes` / `hard load only` / `no`). Where the page fetch fails, the verdict is `no` (no CDN permissions in v1; the server fetches), and the CDN origin is noted for a post-v1 revisit. Then the fixtures. End the doc with this block, values filled in (L5-05a copies it verbatim into `apps/extension/src/lib/audio.ts`):
  ```ts
  export const AUDIO_VERDICT = { instagram: '<yes|hard load only|no>', tiktok: '<…>', youtube: '<…>', linkedin: '<…>', x: 'no', reddit: 'no', web: 'no' } as const;
  export const MAX_SCRIPT_RESULT_CHARS = <n>; // smaller of Chrome and Firefox, Step 3
  ```

**Done when:** `docs/research/s2-extension-capture.md` has a verdict for all four required platforms and ends with the `AUDIO_VERDICT` / `MAX_SCRIPT_RESULT_CHARS` block; `ls apps/extension/src/extract/fixtures/*/post.html | wc -l` and `ls apps/extension/src/extract/fixtures/*/feed.html | wc -l` each print `6`; `head -1` of every fixture is a `<!-- url: ... -->` line.
