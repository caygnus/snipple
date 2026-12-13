# L6-03: Publish, unpublish, public page `/c/{slug}` Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Publish, unpublish, public page `/c/{slug}`

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-6-find-resurface.md](../../plans/lane-6-find-resurface.md) ("Global Constraints" apply to this ticket).

---

### L6-03: Publish, unpublish, public page `/c/{slug}`
Depends on: L6-02a · Blocks: L6-11 · Parallel with: L6-01, L6-04, L6-06, L6-07 · Size: 2 h · Features: F17

**Files:**
- Modify: `server/internal/api/v1/collections/{handlers.go,handlers_test.go}`, `server/internal/repository/postgres/collections/queries.sql`.
- Create: `server/internal/service/public/{page.go,page.html,page_test.go}`, `server/internal/repository/postgres/public/queries.sql`.
- Modify: `server/internal/app/services.go`; regenerate `public/dbgen/`.

**Interfaces:**
- `PublishCollection` is idempotent. If `public_slug` is null, it sets `public_slug = strings.ToLower(rand.Text())` and `published_at = now()`; otherwise it returns the existing slug. `UnpublishCollection` sets both to null and returns 200 `Collection` (no `public_slug`, no `public_url`). Publishing again later gives a new slug, so old links stay dead. Both load the collection under RLS with `record_status = 'active'` (404 otherwise) and return it through L6-02a's row mapper, `outcomes` included.
- `public.NewRoute(pool *pgxpool.Pool, logger *zap.Logger) app.Route` → `app.Route{Pattern: "GET /c/{slug}", Handler: h}`. The pattern keeps the slug out of the `route` log field. The handler is returned from `provideRoutes`.
- Query `PublicItems`: `select collection_name, title, summary, note, url from app.public_collection_items where slug = $1 order by added_at desc nulls last limit 500`. Phase A's view uses left joins, so a published collection with no items returns one row whose item columns are null. It runs on the pool directly: the view needs no user, and `WithUser` would be wrong here.
- The handler checks the slug against `^[a-z2-7]{26}$` before any query. A mismatch or zero rows → 404. A row with a null `url` means the collection is empty: render the name and "Nothing here yet" with 200.
- `page.html` is embedded with `//go:embed` and parsed once with `html/template`. It shows the `collection_name` as `<h1>`. For each item it shows the title (or `A saved post`), summary, note, and `<a href="{{.URL}}" rel="nofollow noopener noreferrer ugc">Open original</a>`. It has inline CSS and no `<script>`, `<img>`, forms or external assets. CSS: `body{margin:0;background:#FAF9F6;color:#1C1B18;font:16px/1.5 system-ui,sans-serif}` `main{max-width:40rem;margin:0 auto;padding:1.5rem 1rem}` item `article{border-top:1px solid #E8E6E1;padding:1rem 0}` note and summary in `#6B6862`, links `#8A5A00` (`colour.md` Marker light).
- Headers on 200:
  - `Content-Type: text/html; charset=utf-8`
  - `Cache-Control: public, max-age=60` (unpublish reaches caches within 60 s)
  - `Content-Security-Policy: default-src 'none'; style-src 'unsafe-inline'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'`
  - `Referrer-Policy: no-referrer`
  - `X-Content-Type-Options: nosniff`
  - No `X-Robots-Tag`: search engines may index these pages (README D13).
- Headers on 404: `Cache-Control: no-store` with a small "Not found" page. A DB error → 500 with a generic page, logged as `public_page_failed` without the slug.

- [ ] **Step 1: proposed tests (written only when asked, each justified in the PR):**
  - `TestPublishSetsSlug` (collections): the slug matches `^[a-z2-7]{26}$`; `public_url` ends with `/c/<slug>`. Publishing twice keeps the same slug. Unpublish → `public_slug` is absent. Publishing again gives a different slug.
  - `TestPublishIsolation` (collections): as A, publish and unpublish on B's collection id → 404 each, and B's `public_slug` is still null as owner; publish on A's archived collection → 404.
  - `TestPublicPageNeverShowsPrivateFields` (public, the **gate test**): a fixture item has title `T-TITLE-1`, summary `S-SUM-1`, note `N-NOTE-1`, url `https://example.com/p/1`, caption `CAPTION-SECRET-7f3`, transcript `TRANSCRIPT-SECRET-7f3`, ocr_text `OCR-SECRET-7f3`, page_text `PAGETEXT-SECRET-7f3`, thumbnail_url `https://cdn.example/THUMB-SECRET-7f3.jpg`, author_name `AUTHOR-SECRET-7f3`, author_handle `HANDLE-SECRET-7f3`, author_url `https://example.com/AUTHURL-SECRET-7f3`, extra `{"x":"EXTRA-SECRET-7f3"}`, key_points `["KP-SECRET-7f3"]`, tags `{TAG-SECRET-7f3}`, and the D43 source columns: source_summary `SRCSUM-SECRET-7f3`, source_tags `{SRCTAG-SECRET-7f3}`, community `COMM-SECRET-7f3`, site_name `SITE-SECRET-7f3`, author_avatar_url `https://cdn.example/AVATAR-SECRET-7f3.jpg` and relations `{"card":{"url":"https://example.com/CARD-SECRET-7f3","description":"CARDDESC-SECRET-7f3"}}`. It is published. GET → 200; the body contains the first four markers and the link, and does not contain `SECRET-7f3`. The body also contains no `<script` and no `<img`, and has the CSP header shown above. The response has `Cache-Control: public, max-age=60` and no `X-Robots-Tag` header, and the page has no `noindex` meta tag (D13).
  - `TestPublicPageEscapes`: an item with title `<script>alert(1)</script>` and note `"><b>x` → the body contains `&lt;script&gt;` and no raw `<script>`. A note containing `javascript:alert(1)` appears only as text.
  - `TestPublicPage404`: a random slug that matches the format → 404 with `Cache-Control: no-store`. `/c/UPPER` → 404, and the DB is not called (a nil-pool handler doesn't panic). After unpublish, the old slug → 404.
  - `TestPublicPageEmptyCollection`: a published collection with no items → 200; the body contains the collection name and `Nothing here yet`, and has no `<a href`.
  - `TestArchivedPublicPage`: archive one of 2 items → the page lists 1; archive the link instead → the same; archive the collection → 404.
  - `TestPublicPageIsolation`: B's unpublished collection → 404. A's page doesn't list B's items.
- [ ] **Step 2:** FAIL. **Step 3:** Implement. **Step 4:** `cd server && go test ./internal/service/public/ ./internal/service/collections/ -count=1` → PASS.

**Done when:** `cd server && go test ./internal/service/public/ ./internal/service/collections/ -run 'PublicPage|Publish' -count=1` → `ok` for both packages. The C-02 public-page gate stays `cd server && go test ./internal/service/public/ -run 'PublicPage' -count=1`.
