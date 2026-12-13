# L5-04c: LinkedIn, X and Reddit extractors Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** LinkedIn, X and Reddit extractors (part 3 of 3 of L5-04 "Page extractors")

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-5-extension.md](../../plans/lane-5-extension.md) ("Global Constraints" apply to this ticket).

---

### L5-04c: LinkedIn, X and Reddit extractors

Split from L5-04 (steps for LinkedIn, X, Reddit). Depends on: L5-02, L5-04a · Blocks: L5-10 · Parallel with: L5-03a, L5-03b, L5-04b, L5-05a · Size: 1.0 h · Features: F04

**Files**
- Create: `apps/extension/src/extract/{linkedin,x,reddit}.ts`; modify `src/extract/index.ts` (add these platforms to the dispatch).
- Test: `src/extract/<platform>.test.ts` (one per platform: LinkedIn, X, Reddit; `// @vitest-environment happy-dom`). Fixtures `src/extract/fixtures/<platform>/{post.html,feed.html,stale.html}` come from L5-02.

**Interfaces**
- Consumes (L5-04a): `extract`, `isPostUrl`, `platformOf`, `LIMITS`, `clip`; `Capture` from L5-01.
- Produces: one extractor per platform, called by `extract(doc, loc)` when `platformOf(loc.host)` is that platform.

**Rules** (pinned here; selectors and media sources come from `docs/research/s2-extension-capture.md`):
- `SavedPost` fields: the body always goes in `text` (Instagram and TikTok caption, YouTube description, Reddit self text, LinkedIn and X post body, web page body); `title` only where the platform has one (YouTube video title, Reddit post title, web `og:title`), and never a decorated one (savedpost-shape rule 4): a web `og:title` ending in ` | `, ` - `, ` – `, ` — ` or ` · ` followed by the `og:site_name` is dropped, and `document.title` is never used; the pipeline fills an empty title. `externalId` (sent as `external_id`) from the URL where it carries the id, in A-08's form (Instagram shortcode, TikTok video id, YouTube video id, X status id, Reddit `t3_<id>` or, for a comment permalink, `t1_<cid>`, LinkedIn `urn:li:activity:<id>`, or the `urn:li:ugcPost:<n>` / `urn:li:share:<n>` written in a `/feed/update/` URL), else from the page per S2; `kind` from the URL (Instagram `/reel/<code>`, `/reels/<code>`, `/tv/<code>` → `video` (`/reels/` alone is the Reels feed, not a post), `/p/` → `post`; TikTok and YouTube `video`; X and LinkedIn `post`; Reddit `post`, a comment permalink `comment`; web `article` when `og:type` is `article`, else none); `publishedAt` (sent as `published_at`) from `<time datetime>`, JSON-LD `datePublished` or `article:published_time`, kept only if `Date.parse` succeeds, sent as ISO 8601; `author.url` only if `http(s)`. Whether the server then fetches is its call (lifecycle contract: adapters without media process `text` at once).
- `media` hints: any direct `http(s)` video, audio or image URL the page exposes for this post (`<video src>`, `<source src>`, `og:video`, embedded JSON per S2), at most 5, never `blob:` or `data:`. The fetcher may use them; the extension also tries to fetch the first `audio`, else `video`, hint as bytes when L5-05a's `wantsAudio(capture)` is true (S2 verdict `yes` or `hard load only`).
- `thumbnailUrl` from `og:image`, kept only if `http(s)`.
- Embedded JSON is used only when its post id equals the id in `loc`; otherwise DOM and meta only, and no `media` from it.
- On a known platform with `isPostUrl` false, return `{ url, isPost: false }` and nothing else: saving a feed URL with the feed's text helps nobody.
- Every field read is wrapped so a missing node yields `undefined`; only `textContent`/`innerText`/attribute values are read, never `innerHTML`.

- [ ] **Step 1: proposed tests (written only when asked, each justified in the PR).**
  - Per platform (`linkedin.test.ts`, `x.test.ts`, `reddit.test.ts`): fixture `post.html` loaded at the URL in its first-line `<!-- url: … -->` comment (L5-02's fixture conventions) → `platform` is the slug, `text` equals the fixture's invented text exactly, `author.name === 'Fixture Author'` and `author.handle === 'fixture_author'`, `externalId` equals the id in the URL in A-08's form (`x.test.ts`: `1790000000000000000`; `reddit.test.ts`: `t3_1abcde`, and `post.html` loaded at `https://www.reddit.com/r/cooking/comments/1abcde/fixture_title/k9xyz12/` → `externalId === 't1_k9xyz12'`, `kind === 'comment'`; the same page at `https://redd.it/1abcde` and at `https://old.reddit.com/r/cooking/comments/1abcde/fixture_title/` → `t3_1abcde`; `linkedin.test.ts`: `urn:li:activity:7123456789012345678`, and `post.html` loaded at `https://www.linkedin.com/feed/update/urn:li:ugcPost:7123456789012345678/` → `externalId === 'urn:li:ugcPost:7123456789012345678'`, likewise `urn:li:share:`), `kind` as the URL rule says, and no `summary`, `siteName` or `language`; `feed.html` → `isPost === false` and no `text`; `ignores embedded JSON whose id differs from the URL` (`stale.html` at its own URL, only for platforms where L5-02 wrote one; else `it.skip` naming the S2 table) → text from the DOM, `externalId` from the URL, no `media` from the JSON; where S2 found a media URL, `post.html` → `media[0]` equals `{ kind: 'video', url: <fixture URL> }` (or `audio`).
- [ ] **Step 2:** `bun run --cwd apps/extension test -- extract/linkedin extract/x extract/reddit` → FAIL.
- [ ] **Step 3:** Implement per the rules.
- [ ] **Step 4:** PASS. Then in the dev build, run the extractor through `executeScript` on one real post per platform (LinkedIn, X, Reddit) in Chrome and Firefox and compare with the S2 table.

**Done when:** `bun run --cwd apps/extension test -- extract/linkedin extract/x extract/reddit` passes, and the manual run returns a non-empty `text` on LinkedIn, X and Reddit in both browsers.
