# L4B-16: Marketing site (apps/site) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A static Astro marketing site that L4B-17's edge Worker serves at the root of the web host

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-4b-web.md](../../plans/lane-4b-web.md) ("Global Constraints" apply to this ticket).

---

### L4B-16: Marketing site (apps/site)

Depends on: A-01 · Blocks: L4B-17 · Parallel with: every other Lane 4b ticket (disjoint files: `apps/site/`) · Size: 3 h · Features: launch (J14)

**Files**
- Create: `apps/site/package.json`, `astro.config.mjs`, `tsconfig.json`, `src/pages/{index.astro,pricing.astro,404.astro,docs/[...slug].astro,docs/index.astro,blog/[...slug].astro,blog/index.astro}`, `src/layouts/Base.astro`, `src/content.config.ts`, `src/content/docs/*.md`, `src/content/blog/welcome.md`, `src/pricing.ts`, `src/links.ts`, `README.md`.
- Modify: `turbo.json` only if `apps/*` tasks are not picked up by the existing pipeline (`build`, `check-types`).

**Reuse checked:** `packages/ui` tokens (L5-11) for colour and type; `docs/self-host.md` and `docs/faq.md` as seed content; kip's CI workflow shape for the install and build steps (the plans name `github.com/caygnus/kip` as the source of patterns). Nothing else in the repo builds a static site.

- [ ] **Step 1:** `bun create astro` equivalent by hand: workspace package `@snipple/site`, `astro` pinned in `package.json`, `output: "static"`, `site: "https://snipple.caygnus.com"`.
- [ ] **Step 2:** Layout and tokens: import `packages/ui`'s `tokens.css` in `Base.astro`; header (Snipple, Docs, Blog, Pricing, Sign in → `links.appUrl`), footer (open source, AGPL-3.0, GitHub).
- [ ] **Step 3:** Landing from `docs/brand/journeys.md` J14 and `docs/brand/voice.md`: headline, three steps, the "find it by describing it" demo copy, store buttons from `links.ts`.
- [ ] **Step 4:** `pricing.ts` (plan names, limits as placeholders, P7) and the pricing page rendered from it.
- [ ] **Step 5:** Content collections for `docs` and `blog`; seed docs from `docs/self-host.md` and `docs/faq.md` (copy, then the site owns the copy); one welcome post.
- [ ] **Step 6:** `README.md`: run, build, content layout, and that L4B-17 (decision 63) copies `dist` into the one deployment; no deploy workflow here.
- [ ] **Step 7 (proposed tests, only when asked, each justified in the PR):** none proposed; `astro check` and the build hold the behaviour. A test would assert `pricing.ts` limits equal the server's `PlanLimits` only once product.md fixes the numbers.

**Done when:** `bun run --cwd apps/site build` succeeds and `bunx --bun astro check --root apps/site` reports 0 errors; `bunx serve apps/site/dist` shows `/`, `/pricing`, `/docs`, `/blog` and a 404 with no failed network request.
