---
id: L6-03
title: "Publish, unpublish, public page `/c/{slug}`"
lane: lane-6-find-resurface
size_h: 2.0
waits_for: [L6-02a]
blocks: [L6-11]
features: [F17]
---

# L6-03: Publish, unpublish, public page `/c/{slug}`

## Why

An owner can share a folder with anyone through a link, without the viewer signing in. The page must show only what the owner wrote or we generated (title, our summary, the owner's note, the link) and never other people's captions, transcripts or thumbnails. Its test is the C-02 public-page gate.

## What it must do

- `PublishCollection` is idempotent: with no slug it sets `public_slug = strings.ToLower(rand.Text())` (26 chars of `[a-z2-7]`) and `published_at = now()`; otherwise it returns the existing slug.
- `UnpublishCollection` sets both to null and answers 200 `Collection` without `public_slug` and `public_url`. Publishing again gives a new slug, so old links stay dead.
- Both return `Collection` through L6-02a's row mapper (so `outcomes` is included). Unknown, foreign or archived collection → 404 for both.
- `GET /c/{slug}` checks the slug against `^[a-z2-7]{26}$` before any query. Mismatch or no rows → 404.
- The page reads only `app.public_collection_items` (`collection_name, title, summary, note, url`, newest first, at most 500), on the pool directly, not inside `WithUser`.
- A published empty folder → 200 with its name and "Nothing here yet" (`voice.md` empty state).
- `page.html` is embedded and parsed once with `html/template`: `<h1>` folder name; per item the title (or "A saved post", as in reminders), summary, note and `<a … rel="nofollow noopener noreferrer ugc">Open original</a>`. Inline CSS only; no `<script>`, `<img>`, forms or external assets. Look: font `system-ui, sans-serif`, `colour.md` Marker light tokens (page `#FAF9F6`, text `#1C1B18`, secondary `#6B6862`, links `#8A5A00`, item dividers `#E8E6E1`), content `max-width: 40rem` centred.
- Headers on 200: `Content-Type: text/html; charset=utf-8`, `Cache-Control: public, max-age=60`, the CSP `default-src 'none'; style-src 'unsafe-inline'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'`, `Referrer-Policy: no-referrer`, `X-Content-Type-Options: nosniff`. No `X-Robots-Tag` and no `noindex` (README D13).
- 404: `Cache-Control: no-store` and a small "Not found" page. DB error → 500 generic page, logged as `public_page_failed` without the slug.
- Tests: `TestPublishSetsSlug`, `TestPublishIsolation`, `TestPublicPageNeverShowsPrivateFields` (gate), `TestPublicPageEscapes`, `TestPublicPage404`, `TestPublicPageEmptyCollection`, `TestArchivedPublicPage`, `TestPublicPageIsolation`.

## Gives

- `PublishCollection` and `UnpublishCollection` on `collections.New`'s handlers.
- `public.NewRoute(pool *pgxpool.Pool, logger *zap.Logger) app.Route` → `app.Route{Pattern: "GET /c/{slug}", Handler: h}`, returned from `provideRoutes`.
- The C-02 gate command below.

## Uses

- `collections.New`, its queries and `newTestAPI` from L6-02a.
- The view `app.public_collection_items` (A-04), `app.Route` and `provideRoutes` (A-07), `contract` types (A-03).

## Out of scope

- Folder CRUD and items: L6-02a. Outcomes: L6-02b.
- The share and publish UI: L4A-09 (Android).
- Search-engine blocking: decided against (D13).

## Done when

`cd server && go test ./internal/service/public/ ./internal/service/collections/ -run 'PublicPage|Publish' -count=1` → `ok` for both packages. The C-02 public-page gate stays `cd server && go test ./internal/service/public/ -run 'PublicPage' -count=1`.

## Read first

- Lane overview: [docs/plans/lane-6-find-resurface.md](../../plans/lane-6-find-resurface.md)
- Plan: [plan.md](plan.md)
- [docs/architecture.md](../../architecture.md): "API server (`server/`, mode `api`)" (public folder pages), "Tenant isolation (applies to every component)" (cross-user reads); decision 37.
- [docs/product.md](../../product.md): section 4, the public folders line.
- [docs/plans/README.md](../../plans/README.md): D13.
- Page copy and look: [docs/brand/voice.md](../../brand/voice.md) ("Empty states"), [docs/brand/colour.md](../../brand/colour.md) ("Tokens"), [docs/brand/design-language.md](../../brand/design-language.md).
