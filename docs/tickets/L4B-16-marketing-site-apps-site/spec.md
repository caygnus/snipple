---
id: L4B-16
title: "Marketing site (apps/site)"
lane: lane-4b-web
size_h: 3.0
waits_for: [A-01]
blocks: [L4B-17]
features: []
---

# L4B-16: Marketing site (apps/site)

## Why

Architecture decisions 58 and 63: the landing page, pricing, docs and blog live in a static site that needs no API, so they stay up when the VPS is down. L4B-17's edge Worker serves it at the root of `snipple.caygnus.com`, with the web app under `/app`.

## What it must do

- `apps/site`: a static **Astro** project (a bun workspace, like the other apps). Astro because the site is mostly Markdown (docs, blog), its content collections and zero-JS default fit that, and the output is plain files any CDN serves; SvelteKit would add a runtime and an adapter we don't need. Recorded here so a reviewer can overrule it before work starts.
- Pages: `/` (landing: what Snipple is, the three steps of J14 in `docs/brand/journeys.md`, the open-source footer), `/pricing` (free and paid limits read from one `src/pricing.ts`; the numbers are placeholders until product.md sets them, P7), `/docs` and `/docs/<slug>` (from Markdown in `apps/site/src/content/docs/`, seeded from `docs/self-host.md` and `docs/faq.md`), `/blog` and `/blog/<slug>` (from `apps/site/src/content/blog/`, one welcome post), `404`.
- Calls to action link to the web app at `/app` (sign in), the Play Store and the extension stores, read from one `src/links.ts` so the hosts are config, not copy.
- Brand: colour, type and voice from `docs/brand/README.md` (skill `snipple-brand`); tokens come from `packages/ui`'s `tokens.css` (L5-11) by import, not a copy.
- No API calls, no cookies, no third-party scripts. PostHog page views only behind the same "share usage data" rule as L4B-14, and only if the owner asks; the default build ships none.
- The site is built with `base: "/"` into `apps/site/dist`. It has no deploy workflow of its own: L4B-17's `apps/edge` build copies `dist` into the one Cloudflare deployment, and its `web.yml` ships it.

## Gives

- `apps/site/` (pages, content, `pricing.ts`, `links.ts`, README).
- A site the app, the stores and the README can link to for privacy-neutral marketing copy.

## Uses

- Repo skeleton and workspaces from A-01; tokens from L5-11; brand and journey copy from `docs/brand/`.

## Out of scope

- Hosting and deploying the site and the web app, DNS and the router: L4B-17. The `/privacy` and `/delete-account` pages stay in the web app (L4B-10, C-08a) and the site only links to them.
- The signed-out landing at the web app's root (L4B-15) stays; whether it shrinks on hosted is an open question in the plans README.
- A status page or outage banner (open question, decision 58).
- Writing blog posts beyond the welcome post, and any analytics.

## Done when

`bun run --cwd apps/site build` succeeds and `bunx --bun astro check --root apps/site` reports 0 errors; `bunx serve apps/site/dist` shows `/`, `/pricing`, `/docs`, `/blog` and a 404 with no failed network request.

## Read first

- Lane overview: [docs/plans/lane-4b-web.md](../../plans/lane-4b-web.md)
- Plan: [plan.md](plan.md)
- Architecture: decisions 58 and 63, "Repository layout", "Deployment"; brand book [docs/brand/README.md](../../brand/README.md); journeys [docs/brand/journeys.md](../../brand/journeys.md).
