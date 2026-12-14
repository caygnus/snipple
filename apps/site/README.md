# @snipple/site

The marketing site: landing, pricing, docs and blog. Static [Astro](https://astro.build); fonts are bundled from npm. Owner decision 2026-12-14: the site gets full PostHog analytics with cookies, loaded only after the visitor accepts, so the old "no cookies, no third-party scripts" stance ends. A cookie setup needs consent for EU visitors, an updated privacy page (it lives in the web app at `/privacy`, linked from the site as `/app/privacy`) and legal review; see [the SEO decisions](../../docs/research/seo-aeo-geo/README.md#owner-decisions-2026-12-14). The PostHog code ships in a follow-up PR, and until it merges the site sets no cookies and loads no third-party scripts. Two small scripts run today: a few lines inline that remember the light or dark choice in `localStorage` (the page is light by default and works without it), and the iPhone waitlist form (`src/components/Waitlist.astro`), which posts the email to the API's `POST /v1/waitlist/ios`. That is the site's only API call. The API origin comes from `PUBLIC_API_URL` at build time (`http://localhost:8080` when unset), which `apps/edge/build.ts` already sets.

```sh
bun run --cwd apps/site dev          # http://localhost:4321
bun run --cwd apps/site build        # writes apps/site/dist
bun run --cwd apps/site check-types  # astro check
```

## Layout

| Path | What |
|---|---|
| `src/links.ts` | Every outside link (web app at `/app`, Play Store, extension stores, GitHub). A store link left `undefined` hides its button. |
| `src/pricing.ts` | Plan names and limits. The numbers are placeholders until `docs/product.md` sets them (plans README P7). |
| `src/content/docs/` | Docs pages, one Markdown file each, ordered by `order`. Seeded from `docs/self-host.md` and `docs/faq.md`; the site now owns its copy. |
| `src/content/blog/` | Posts, one Markdown file each, with a `date`. |
| `public/` | `og.png` (1200 by 630 share image), `apple-touch-icon.png` and `favicon.svg`. `robots.txt` and the sitemap are built by `src/pages/robots.txt.ts` and `src/pages/sitemap.xml.ts`. |
| `src/styles/site.css` | Site styles on top of `@snipple/ui/styles` (brand tokens, Hanken Grotesk). Fraunces italic is bundled here for the quote card. |

Copy and design follow `docs/brand/` (voice, colour, type).

## Deploy

This package has no deploy workflow. It builds with `base: "/"` into `dist`; the `apps/edge` build copies `dist` into the one Cloudflare deployment, with the web app under `/app` (architecture decision 63). `/privacy` and `/delete-account` stay in the web app; the site only links to them.

Pages are written as `name.html` files; the host must serve `/docs` for `docs.html` (`bunx serve` and Cloudflare static assets both do).
