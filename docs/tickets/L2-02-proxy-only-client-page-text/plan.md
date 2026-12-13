# L2-02: Proxy-only client, page text, resolve Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Proxy-only client, page text, resolve

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-2-fetcher-import.md](../../plans/lane-2-fetcher-import.md) ("Global Constraints" apply to this ticket).

---

### L2-02: Proxy-only client, page text, resolve
Depends on: L2-01 · Blocks: L2-03 · Parallel with: L2-07…L2-11 · Size: 1.5 h · Features: F02

**Files** Create `server/pkg/fetch/{netclient.go,page.go,resolve.go,page_test.go,testdata/article.html}`. Modify `server/pkg/fetch/server.go` (L2-01's 501 stubs for the `/fetch` page path and `/resolve` become these handlers; `/prepare`, `/caption` and the `/fetch` media path stay 501 until L2-03).

**Interfaces:**
- `newProxyClient(proxyURL string, timeout time.Duration) *http.Client`:
  - `Proxy = http.ProxyURL`; `DialContext` dials only the proxy host:port.
  - `CheckRedirect` allows ≤5 hops, http/https only, and refuses IP-literal or `localhost` targets.
- `fetchPage(ctx, hc, rawURL) (page Page, text, finalURL string, err error)`:
  - Accepts only `text/html` and `application/xhtml+xml`; anything else → `unsupported`.
  - Reads ≤5 MB, then `article, err := readability.FromReader(body, finalURL)`. go-readability v2's `Article` has no `Content`, `TextContent` or `Length` (those are v1): the text comes from `article.RenderText(&buf)`, trimmed to 200,000 runes, and `Page` from its methods: `Title()`, `Byline()`, `Excerpt()`, `SiteName()`, `Language()` (`<html lang>`), `ImageURL()`, `PublishedTime()` and `ModifiedTime()` (`ErrTimestampMissing` → nil; v2 reads the modified time only from `article:modified_time`/`dcterms.modified`). Canonical URL, `article:tag` and `og:image:alt` are not read: readability doesn't return them and nothing here parses meta tags.
  - `TextPartial` is true when the text is under 300 runes and `Excerpt()` is not empty (a paywalled or JS-only page; research web §4.3). Empty text and an empty excerpt → `no_text`; empty text with an excerpt is kept, with `TextPartial`.
  - A final path starting with `/login`, `/authwall` or `/checkpoint` → `private`. This is generic login-wall detection, not tied to a platform.
  - Outcome codes are returned as `type codeError string` (`func (e codeError) Error() string { return string(e) }`, in `page.go`): `codeError("unsupported")`, `codeError("private")`, `codeError("no_text")`. The `/fetch` handler does `errors.As(err, &ce)` → `Error: string(ce)`; `errors.Is(err, context.DeadlineExceeded)` → `timeout`; any other error → `fetch_failed`. L2-03's runners return the same type.
- `/fetch`:
  - `Target.HasMedia == false` → page text and `Page` only, `Kind:"page"`.
  - `HasMedia` → yt-dlp (L2-03); when yt-dlp gives no formats and isn't blocked, page text is the fallback.
- `/resolve` follows redirects through the proxy client until `Resolver.Final(location)` is true; that `Location` is returned as `FinalURL`. Five hops with no `Final` → `fetch_failed`.

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR) (`fakeProxy(t, h)`: an httptest server answering absolute-form proxy requests):
  - `TestClientDialsOnlyProxy`
  - `TestRedirectToPrivateRefused`: a 302 to `http://127.0.0.1/` → error, target gets 0 hits.
  - `TestRedirectToFileRefused`
  - `TestPageText`: the text contains `"The main paragraph"` and not `"Footer links"`; `article.html` (with `<html lang="hi">`, `og:site_name` `Example`, `og:description` `Short`, `article:modified_time`) gives `Page{SiteName: "Example", Excerpt: "Short", Language: "hi"}`, `ModifiedAt` set and `TextPartial` false.
  - `TestPagePartial`: a 120-rune body plus `og:description` → `TextPartial` true, no error; an empty body with no description → `no_text`.
  - `TestPageTooBig`: 6 MB → only the first 5 MB is used.
  - `TestPageNotHTML` → `unsupported`.
  - `TestLoginWall`: `/authwall?x` → `private`.
  - `TestResolveStopsAtFinal`: a 301 chain whose second Location satisfies `Final` → that URL.
- [ ] Step 2: FAIL. **Step 3:** Implement. **Step 4:** PASS.

**Done when:** `cd server && go test ./pkg/fetch/ -run 'Client|Redirect|Page|LoginWall|Resolve' -count=1` → `ok`.
