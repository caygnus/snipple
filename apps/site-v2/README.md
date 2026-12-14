# @snipple/site-v2

A louder take on the marketing site, built on a copy of `apps/site` with the same copy, links and pricing. It is not wired into `apps/edge` or any deploy; `apps/site` stays live until the owner picks a direction. The look sits in `src/styles/funk.css`, layered over the copied `site.css`: ink outlines, hard offset shadows, tilted pastel stickers, a yellow hero slab and a floating nav pill, each pair of colours working in light and dark.

The marketing site: landing, pricing, docs and blog. Static [Astro](https://astro.build), no API calls, no cookies, no third-party scripts (fonts are bundled from npm). The only script is a few lines inline that remember the light or dark choice in `localStorage`; the page is light by default and works without it.

```sh
bun run --cwd apps/site dev          # http://localhost:4410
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
| `public/` | `og.png` (1200 by 630 share image), `apple-touch-icon.png`, `favicon.svg` and `robots.txt`. The sitemap is built from the pages and content collections by `src/pages/sitemap.xml.ts`. |
| `src/styles/site.css` | Site styles on top of `@snipple/ui/styles` (brand tokens, Hanken Grotesk). Fraunces italic is bundled here for the quote card. |

Copy and design follow `docs/brand/` (voice, colour, type).

## Deploy

This package has no deploy workflow. It builds with `base: "/"` into `dist`; L4B-17's `apps/edge` build copies `dist` into the one Cloudflare deployment, with the web app under `/app` (architecture decision 63). `/privacy` and `/delete-account` stay in the web app; the site only links to them.

Pages are written as `name.html` files; the host must serve `/docs` for `docs.html` (`bunx serve` and Cloudflare static assets both do).
