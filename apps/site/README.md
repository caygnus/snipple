# @snipple/site

The marketing site: landing, pricing, docs and blog. Static [Astro](https://astro.build); fonts are bundled from npm. Analytics is PostHog with cookies, loaded only after the visitor accepts (owner decision 2026-12-14, [the SEO decisions](../../docs/research/seo-aeo-geo/README.md#owner-decisions-2026-12-14)). With no `PUBLIC_POSTHOG_KEY` at build time (the default, and every local build) none of it exists: no PostHog code, no banner, no cookies, no third-party scripts. With a key, a small banner (Accept and Decline, default off, shown to everyone because a static page cannot see the visitor's country) asks first; "Cookie settings" in the footer reopens it. Accepting loads `posthog-js` (page views, clicks with text masked, heatmaps, scroll; no session replay, no surveys) and stores the choice in `localStorage` (`snipple-consent`); declining removes PostHog's storage. The banner links `/app/privacy`, which lives in the web app and must name PostHog before a key is set on a hosted build, with legal review of the wording. Whatever the choice, links to `/app` get `?src=<utm_source or referrer host>&from=<page>` (plus `utm_medium` and `utm_campaign`) so a signup can be traced to a page without storing anything; the app does not read them yet. Besides analytics, one small script runs: a few lines inline that remember the light or dark choice in `localStorage` (the page is light by default and works without it). The site makes no API calls; the API origin it shows in the assistant setup comes from `PUBLIC_API_URL` at build time (`http://localhost:8080` when unset), which `apps/edge/build.ts` already sets.

```sh
bun run --cwd apps/site dev          # http://localhost:4321
bun run --cwd apps/site build        # writes apps/site/dist
bun run --cwd apps/site check-types  # astro check
```

## Layout

| Path | What |
|---|---|
| `src/pages/` | One file per URL, and the only folder Astro reserves. `robots.txt`, the sitemap, the RSS feed, `llms.txt` and the docs' Markdown copies (`/docs/<name>.md`) are built by `.ts` files here. |
| `src/layouts/Base.astro` | The page shell every page uses: head tags, header, footer, scripts. |
| `src/components/home/` | Home page sections and the demo parts only they use. |
| `src/components/layout/` | What `Base.astro` puts on every page. |
| `src/components/ui/` | Parts used by more than one kind of page. |
| `src/data/site.ts` | The site's public origin, read by `astro.config.mjs` and by `apps/edge/build.ts`. |
| `src/data/links.ts` | Every outside link (web app at `/app`, Play Store, extension stores, GitHub). A store link left `undefined` hides its button; while `playStore` is `undefined`, the main button opens the web app (`start`). |
| `src/data/pricing.ts` | Plan names and what each includes. |
| `src/data/copy.ts` | Words used in more than one place. Words used once live in their component. |
| `src/data/docs-nav.ts` | The docs sidebar, including guides still to come. |
| `src/lib/` | Code: reading posts, JSON-LD, analytics. |
| `src/content/docs/` | Docs pages, one Markdown file each, ordered by `order`. Seeded from `docs/self-host.md` and `docs/faq.md`; the site now owns its copy. |
| `src/content/blog/` | Posts, one Markdown file each. `src/content.config.ts` checks the front matter and fails the build on a missing or misspelled field. |
| `public/` | `og.png` (1200 by 630 share image), `apple-touch-icon.png` and `favicon.svg`. If a URL ever moves, add a `_redirects` file here: Cloudflare answers with a real redirect, while Astro's own `redirects` writes an HTML refresh page. |
| `src/styles/site.css` | Imports the other files in `src/styles/`; their order matters, so add to a file and don't reorder the imports. Site styles on top of `@snipple/ui/styles` (brand tokens, Hanken Grotesk). Fraunces italic is bundled here for the quote card. |

Copy and design follow `docs/brand/` (voice, colour, type).

## Deploy

This package has no deploy workflow. It builds with `base: "/"` into `dist`; the `apps/edge` build copies `dist` into the one Cloudflare deployment, with the web app under `/app` (architecture decision 63). `/privacy` and `/delete-account` stay in the web app; the site only links to them.

Pages are written as `name.html` files; the host must serve `/docs` for `docs.html` (`bunx serve` and Cloudflare static assets both do).
