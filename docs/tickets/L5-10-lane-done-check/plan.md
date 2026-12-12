# L5-10: Lane done check Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Lane done check

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-5-extension.md](../../plans/lane-5-extension.md) ("Global Constraints" apply to this ticket).

---

### L5-10: Lane done check

Depends on: L5-01, L5-02, L5-03a, L5-03b, L5-04a, L5-04b, L5-04c, L5-05a, L5-05b, L5-06, L5-07, L5-09, L5-11, C-01 staging (Google on, redirect URLs added) (day 2 morning) · Blocks: C-02 · Size: 2 h (16 live saves with polling, two screenshots, the results table) · Features: F04

**Files:** Modify `docs/research/s2-extension-capture.md` (append "Day-2 results"); create `apps/extension/store/screenshot-preview.png` and `apps/extension/store/screenshot-result.png` (1280×800).

Roadmap: "Chrome and Firefox builds save with captions (and audio where the page allows)".

- [ ] **Step 1 (fakes, any time):** `bun run --cwd apps/extension check-types && bun run --cwd apps/extension test` → all green, including the manifest, save-flow and store tests.
- [ ] **Step 2 (fakes):** the store zips from L5-09's Done-when exist.
- [ ] **Step 3 (staging, day 2 morning):** dev builds with `WXT_DEFAULT_SERVER_URL=https://<staging-domain>`; load `.output/chrome-mv3` unpacked in Chrome and `.output/firefox-mv3/manifest.json` as a temporary add-on in Firefox. In each browser: sign in with Google; save one public Instagram reel, TikTok video, YouTube video, LinkedIn post, X post, Reddit post and article page from the popup, and one link through the context menu. On a platform S2 marked `hard load only`, open the post's own URL and hard-reload it (Ctrl+Shift+R) before opening the popup. For each item, run every 30 s until `status` is final (`ready`, `failed`, `needs_retry`, `over_quota`, `blocked`), at most 5 minutes (still not final → ✗ with its status):
  `curl -s -H "Authorization: Bearer $TOKEN" https://<staging-domain>/v1/items/<id> | jq '{source, platform, external_id, author, status, caption: (.caption // "" | length), transcript: (.transcript // "" | length)}'`
  expects `source: "extension"`, the right `platform` slug, `external_id` and `author` set where S2 found them, `caption` (where the server stores `text`) > 0, and for every platform with S2 audio verdict `yes` or `hard load only`: the popup said "Audio: from this page" and `transcript` > 0 once `ready`. (`$TOKEN`: a staging test account's access token from the background console; never committed.)
- [ ] **Step 4:** Append a "Day-2 results" table (platform × browser: caption ✓/✗, audio from page ✓/✗/n.a.) to `docs/research/s2-extension-capture.md`; take two 1280×800 screenshots (preview, result) into `apps/extension/store/`.
- [ ] **Step 5:** If C-01 did not merge Lane 1, run Step 3 at C-02 instead and say so in the team channel.

**Done when:** Steps 1-2 pass, and the Step 4 "Day-2 results" table shows every platform saved with text in both browsers and audio on each platform S2 marked `yes` or `hard load only`.

Verified elsewhere instead: Google sign-in with the store-assigned Chrome ID (C-04 step 3 redirect URLs), store submissions (C-08), how well the server summarises and transcribes what the extension sent (Lane 1, C-03), over-quota display with real billing (C-03 path 4).
