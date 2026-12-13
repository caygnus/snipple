# L4B-15: Signed-out landing page at the web root (D47, decision 51, `docs/brand/journeys.md`, approved 2026-12-13) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** One route at `/` that shows the landing page signed out and Find signed in (D47, decision 51)

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-4b-web.md](../../plans/lane-4b-web.md) ("Global Constraints" apply to this ticket).

---

### L4B-15: Signed-out landing page at the web root (D47, decision 51, `docs/brand/journeys.md`, approved 2026-12-13)

Depends on: L4B-03, L4B-04, L4B-05b · Blocks: L4B-13, L4B-14 · Parallel with: L4B-06, L4B-07, L4B-08 … L4B-11 · Size: 1.25 h (raised from 1 h: the three steps and the open-source footer from J14) · Features: launch (J14)

**Files**
- Create: `apps/web/src/modules/landing/lib/landing.ts`, `apps/web/src/modules/landing/lib/landing.test.ts`, `apps/web/src/modules/landing/landing-page.svelte`, `apps/web/src/routes/+page.ts`, `apps/web/src/routes/+page.svelte`.

**Interfaces**
```ts
// modules/landing/lib/landing.ts
export const LANDING_COPY = {
  line: "Saving is easy. Finding is Snipple.",              // docs/brand/strategy.md
  explanation: "Your saves, searchable by what you remember.", // docs/brand/voice.md "Tagline": website sub-heading
  quote: {                                                    // static example; no images
    search: "that pasta place near the station",              // docs/brand/voice.md, Play screenshot 1
    parts: [                                                  // proposed spoken line (voice.md has none): owner confirms
      { text: "This tiny " }, { text: "pasta place", mark: true }, { text: " right near the " },
      { text: "station", mark: true }, { text: " makes everything fresh." },
    ],
    when: "Said at 0:42",
  },
  steps: [                                                    // journeys.md J14 "the three steps"; copy from voice.md
    { title: "Save in one tap", text: "Share any reel, TikTok, YouTube video or post to Snipple from your share menu." },
    { title: "It listens, so search finds what was said", text: "When you save something, Snipple listens to the video, not just the caption." },
    { title: "Find it by what you remember", text: "Type a scrap: a place, a dish, something someone said, roughly when you saved it." },
  ],
  play: "Get it on Google Play",
  signIn: "Sign in",
  openSource: { title: "Open source", text: "Anyone can read how Snipple works at ", linkText: "github.com/omkar273/snipple", href: "https://github.com/omkar273/snipple" }, // voice.md long description
} as const;
export type RootView = "landing" | "find";
export function rootView(session: Session | null): RootView;                        // null → "landing"; any session → "find"
export function playHref(playUrl: string | null | undefined): string | undefined; // safeHref(playUrl); "", null or absent → undefined (button hidden)

// routes/+page.ts (no `prerender` export: the root layout's ssr = false applies, so build/index.html stays the SPA fallback)
export const load = async () => {
  const rt = await loadRuntime(); // L4B-03; on failure the root +error.svelte (L4B-04) shows the Alert and "Try again"
  const { data } = await rt.supabase.auth.getSession();
  return { rt, view: rootView(data.session) };
};
```
- `routes/+page.svelte`: `view === "find"` → `app-bar.svelte` (L4B-04) above `<SearchPage rt={data.rt} />` (L4B-05b); `view === "landing"` → `<LandingPage playHref={playHref(data.rt.config.play_url)} />`. No `goto`, no redirect: the URL stays `/` (with any `?q=…`). A runtime failure never reaches this file: `loadRuntime` throws and L4B-04's root `+error.svelte` renders the full-page `Alert` with "Try again".
- `landing-page.svelte`, in this order: `<h1>` `LANDING_COPY.line`; `<p>` `LANDING_COPY.explanation`; the quote card (`LANDING_COPY.quote`: the search text in a pill, then the parts with `mark: true` in `<mark>` and the rest as text, then `when`); `<ol>` of `LANDING_COPY.steps` (title as `<h2>`, text as `<p>`); `{#if playHref}` a `Button` link "Get it on Google Play" to `playHref` with `target="_blank" rel="noopener noreferrer"`; a small "Sign in" link to `/sign-in`; `<footer>`: `openSource.title`, then `openSource.text` and an `<a href={openSource.href} rel="noopener noreferrer">` with `openSource.linkText`, then ".". Colours by token only (`<mark>` uses the highlighter token); no third-party images or scripts.

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR) in `landing.test.ts` (node environment, no rendering): `root view by session` (`rootView(null)` = `"landing"`; `rootView({ access_token: "t" } as Session)` = `"find"`); `play link from config` (`playHref("https://play.google.com/store/apps/details?id=com.caygnus.snipple")` returns that URL); `play link hidden when play_url empty` (`playHref("")`, `playHref(undefined)` and `playHref("javascript:alert(1)")` → `undefined`); `landing copy` (`LANDING_COPY.line` = `"Saving is easy. Finding is Snipple."`, `explanation` = `"Your saves, searchable by what you remember."`, `play` = `"Get it on Google Play"`, `signIn` = `"Sign in"`); `three steps` (`LANDING_COPY.steps.map((s) => s.title)` = `["Save in one tap", "It listens, so search finds what was said", "Find it by what you remember"]`); `open source footer` (`LANDING_COPY.openSource.href` = `"https://github.com/omkar273/snipple"`, `title` = `"Open source"`); `quote marks the searched words` (the `parts` with `mark: true` are `["pasta place", "station"]`).
- [ ] Step 2: `bun run --cwd apps/web test -- landing` → FAIL.
- [ ] Step 3: Implement the files above.
- [ ] Step 4: `bun run --cwd apps/web test -- landing` → PASS; `bun run --cwd apps/web check-types` → PASS. By hand with `SNIPPLE_DEV_CONFIG=1 bun run --cwd apps/web dev`: signed out, `http://localhost:5173/` shows the line, the quote card, the three steps, "Sign in", the "Open source" footer, and no Play button (dev `play_url` is `""`); after signing in, `http://localhost:5173/` shows the app bar and Find at the same URL.

**Done when:** `bun run --cwd apps/web test -- landing && bun run --cwd apps/web check-types` passes.
