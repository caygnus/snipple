---
id: L4B-16
title: "Marketing site (apps/site) on Cloudflare Pages"
lane: lane-4b-web
size_h: 3.0
waits_for: [A-01]
blocks: []
features: []
---

# L4B-16: Marketing site (apps/site) on Cloudflare Pages

## Why

Architecture decision 58: the landing page, pricing, docs and blog live in a separate static site, deployed on its own, so they stay up when the VPS is down. It needs no API. Root and `www` of `snipple.caygnus.com` point at it.

## What it must do

- `apps/site`: a static **Astro** project (a bun workspace, like the other apps). Astro because the site is mostly Markdown (docs, blog), its content collections and zero-JS default fit that, and the output is plain files any CDN serves; SvelteKit would add a runtime and an adapter we don't need. Recorded here so a reviewer can overrule it before work starts.
- Pages: `/` (landing: what Snipple is, the three steps of J14 in `docs/brand/journeys.md`, the open-source footer), `/pricing` (free and paid limits read from one `src/pricing.ts`; the numbers are placeholders until product.md sets them, P7), `/docs` and `/docs/<slug>` (from Markdown in `apps/site/src/content/docs/`, seeded from `docs/self-host.md` and `docs/faq.md`), `/blog` and `/blog/<slug>` (from `apps/site/src/content/blog/`, one welcome post), `404`.
- Calls to action link to `https://app.snipple.caygnus.com` (sign in), the Play Store and the extension stores, read from one `src/links.ts` so the hosts are config, not copy.
- Brand: colour, type and voice from `docs/brand/README.md` (skill `snipple-brand`); tokens come from `packages/ui`'s `tokens.css` (L5-11) by import, not a copy.
- No API calls, no cookies, no third-party scripts. PostHog page views only behind the same "share usage data" rule as L4B-14, and only if the owner asks; the default build ships none.
- `.github/workflows/site.yml`: on push to `main` that touches `apps/site/**` or `packages/ui/**`, `bun install --frozen-lockfile`, `bun run --cwd apps/site build`, deploy `apps/site/dist` to Cloudflare Pages (project `snipple-site`) with `wrangler pages deploy`. Pull requests get a preview deployment. It does not wait for, or depend on, the Kamal deploy (C-04a).
- DNS plan (written in `apps/site/README.md`): `snipple.caygnus.com` and `www.snipple.caygnus.com` are Pages custom domains (`www` redirects to the apex); the app and API hosts are L4B-17's. Vercel is the documented fallback host (same static output).
- Cloudflare secrets `CLOUDFLARE_API_TOKEN` and `CLOUDFLARE_ACCOUNT_ID` are GitHub Actions secrets, named in the README, never committed.

## Gives

- `apps/site/` (pages, content, `pricing.ts`, `links.ts`, README), `.github/workflows/site.yml`.
- A site the app, the stores and the README can link to for privacy-neutral marketing copy.

## Uses

- Repo skeleton and workspaces from A-01; tokens from L5-11; brand and journey copy from `docs/brand/`.

## Out of scope

- Hosting the web app: L4B-17. The `/privacy` and `/delete-account` pages stay in the web app (L4B-10, C-08a) and the site only links to them.
- The signed-out landing at the web app's root (L4B-15) stays; whether it shrinks on hosted is an open question in the plans README.
- A status page or outage banner (open question, decision 58).
- Writing blog posts beyond the welcome post, and any analytics.

## Done when

`bun run --cwd apps/site build` succeeds and `bunx --bun astro check --root apps/site` reports 0 errors; `bunx serve apps/site/dist` shows `/`, `/pricing`, `/docs`, `/blog` and a 404 with no failed network request; and the workflow's preview deployment on a pull request serves the same pages.

## Read first

- Lane overview: [docs/plans/lane-4b-web.md](../../plans/lane-4b-web.md)
- Plan: [plan.md](plan.md)
- Architecture: decision 58, "Repository layout", "Deployment"; brand book [docs/brand/README.md](../../brand/README.md); journeys [docs/brand/journeys.md](../../brand/journeys.md).
