---
id: L4B-15
title: "Signed-out landing page at the web root"
lane: lane-4b-web
size_h: 1.25
waits_for: [L4B-03, L4B-04, L4B-05b]
blocks: [L4B-13, L4B-14]
features: []
---

# L4B-15: Signed-out landing page at the web root

## Why

Someone who arrives at `snipple.caygnus.com` from an ad, video or link should learn what Snipple is and get to Google Play, not hit a login wall (journey J14, planning decision D47, approved 2026-12-13). Someone signed in who opens the same address should land on Find. Decision 51: one route owns `/` and switches on the session, so two pages never claim `/`.

## What it must do

- One route owns `/`: `routes/+page.ts` and `routes/+page.svelte`. It is not prerendered (the root layout's `ssr = false` applies), so it never clashes with the SPA fallback `build/index.html`.
- `+page.ts` loads the runtime and the Supabase session and returns `{ rt, view }`, where `view = rootView(session)`. No redirect: the URL stays `/` (and any `?q=…`) either way.
- `view` `landing` (no session) shows:
  - the line "Saving is easy. Finding is Snipple.";
  - one short explanation: "Your saves, searchable by what you remember.";
  - a static quote-card example in our own markup, no images: the search "that pasta place near the station" (docs/brand/voice.md, screenshot 1) above the spoken line "This tiny pasta place right near the station makes everything fresh." with "pasta place" and "station" in `<mark>`, and "Said at 0:42" (the line is proposed here: voice.md has the search but no spoken line; the owner confirms it);
  - the three steps (journeys.md J14), copy from docs/brand/voice.md: 1 "Save in one tap": "Share any reel, TikTok, YouTube video or post to Snipple from your share menu."; 2 "It listens, so search finds what was said": "When you save something, Snipple listens to the video, not just the caption."; 3 "Find it by what you remember": "Type a scrap: a place, a dish, something someone said, roughly when you saved it.";
  - a "Get it on Google Play" button linking to `ServerConfig.play_url` (added to A-03), hidden when `play_url` is empty or absent;
  - a small "Sign in" link to `/sign-in`;
  - an "Open source" footer (voice.md long description): "Open source" and "Anyone can read how Snipple works at github.com/omkar273/snipple.", with `github.com/omkar273/snipple` linking to `https://github.com/omkar273/snipple` (`rel="noopener noreferrer"`).
- `view` `find` (a session) shows the app bar from L4B-04 and Find (`search-page.svelte` from L4B-05b).
- `+page.ts` gets the runtime with `loadRuntime()` (L4B-03), so when it fails the root `+error.svelte` from L4B-04 shows the same full-page `Alert` with `errorMessage` and "Try again" as the `(app)` guard. No error markup in this route.
- No third-party images or scripts.

## Gives

- `modules/landing/lib/landing.ts`: `LANDING_COPY`, `RootView`, `rootView`, `playHref`.
- `modules/landing/landing-page.svelte`; routes `routes/+page.ts` and `routes/+page.svelte`.
- `modules/landing/lib/landing.test.ts` (node-only Vitest: the decision function and the copy, no rendering).

## Uses

- `loadRuntime`, `ServerConfig`, `safeHref` from L4B-03.
- The Supabase session, `app-bar.svelte`, the `/sign-in` page and `routes/+error.svelte` from L4B-04.
- `search-page.svelte` from L4B-05b.
- `Button` from L5-11.
- `ServerConfig.play_url` from A-03 (served by L7-10's `getConfig`).
- Brand line, sub-heading, step copy, the open-source line and quote-card style from `docs/brand/`.

## Out of scope

- Sign-in itself: L4B-04.
- The search page itself (Find): L4B-05b.
- Identifying the signed-in user to PostHog on `/`: L4B-14.
- Public folder pages `/c/<slug>`: server-rendered by Lane 6 (L6-03).
- Store listing and Play URL going live: C-08.

## Done when

`bun run --cwd apps/web test -- landing && bun run --cwd apps/web check-types` passes.

## Read first

- Lane overview: [docs/plans/lane-4b-web.md](../../plans/lane-4b-web.md)
- Plan: [plan.md](plan.md)
- [docs/architecture.md](../../architecture.md): "Web app (`apps/web`, SvelteKit)"; decisions 60 (the web app is hosted separately), 51 (one route at `/`).
- [docs/plans/README.md](../../plans/README.md): D47.
- [docs/brand/journeys.md](../../brand/journeys.md) "Journeys" (J14) and "Web (`snipple.caygnus.com`)"; [docs/brand/voice.md](../../brand/voice.md) "Tone rules", "Tagline"; [docs/brand/strategy.md](../../brand/strategy.md) (the line); [docs/brand/design-language.md](../../brand/design-language.md) "Page rules"; [docs/brand/colour.md](../../brand/colour.md) "Tokens (Marker, the default theme)".
