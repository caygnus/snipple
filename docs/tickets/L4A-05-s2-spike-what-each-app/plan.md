# L4A-05: S2 spike: what each app's share intent delivers Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** S2 spike: what each app's share intent delivers

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-4a-android.md](../../plans/lane-4a-android.md) ("Global Constraints" apply to this ticket).

---

### L4A-05: S2 spike: what each app's share intent delivers

Depends on: L4A-01 · Blocks: L4A-04a · Parallel with: L4A-02, L4A-03 · Size: 0.75 h · Features: F03

**Files** Create `docs/research/s2-android-share.md`, `apps/android/app/src/test/resources/share/s2_{instagram,tiktok,youtube,linkedin,x,reddit,chrome}.json`, `apps/android/app/src/debug/java/com/omkar273/snipple/share/SharePeekActivity.kt` and `apps/android/app/src/debug/AndroidManifest.xml` (registers it).

- [ ] Step 1: Debug build only: `SharePeekActivity` (own `ACTION_SEND` `text/plain` filter, label "S2 probe", finishes at once) logs with `Logger.d` the action, type, `EXTRA_TEXT`, `EXTRA_SUBJECT`, `clipData` item count, and extras keys. On one phone, share a public post from Instagram (reel and photo post), TikTok, YouTube (video and Short), LinkedIn, X, Reddit and Chrome.
- [ ] Step 2: Write the doc: a table per app (app version, action/type, `EXTRA_TEXT` shape with the post anonymised, `EXTRA_SUBJECT`, URL host such as `lnkd.in` / `vm.tiktok.com` / `youtu.be`, tracking params, whether the post's text is included) and a "Changes" section: (a) whether `EXTRA_SUBJECT` should become `text` when the text is URL-only (YouTube and Chrome put the title there; adopt only if it holds for both); (b) hosts no built-in adapter matches (`lnkd.in` is expected: it lands as `web` until resolved), posted to the Lane 2 owner (adapters in `pkg/sources`), not fixed here.
- [ ] Step 3: Write the seven fixture files, each `{"extra_text": "<anonymised EXTRA_TEXT>", "extra_subject": "<EXTRA_SUBJECT>" or null, "url": "<the URL the parser must return>", "text": "<the text it must return>" or null}`; expected values follow L4A-04a's parse rule (first `(?i)https?://[^\s<>"]+` match, trailing punctuation stripped, the rest as `text`).

**Done when:** the doc has 7 app rows and the 7 fixture files exist with those four keys (`for f in apps/android/app/src/test/resources/share/s2_*.json; do jq -e 'has("extra_text") and has("extra_subject") and has("url") and has("text")' "$f"; done` prints `true` 7 times). Running them against the parser is L4A-04a's `SharedTextTest.s2Fixtures`.
