---
id: L2-02
title: "Proxy-only client, page text, resolve"
lane: lane-2-fetcher-import
size_h: 1.5
waits_for: [L2-01]
blocks: [L2-03]
features: [F02]
---

# L2-02: Proxy-only client, page text, resolve

## Why

The fetcher opens URLs that strangers wrote, so it must never reach our own network. This ticket gives it an HTTP client that can only talk to the egress proxy, reads a web page's text and metadata so articles and posts become searchable, and follows short links to their real address.

## What it must do

- `newProxyClient` sends every request through the proxy and dials only the proxy's host:port. Redirects: at most 5, http/https only, never to an IP literal or `localhost`.
- `fetchPage` accepts only `text/html` and `application/xhtml+xml` (anything else → `unsupported`) and reads at most 5 MB.
- Text comes from go-readability v2's `article.RenderText`, trimmed to 200,000 runes. `Page` comes from the v2 methods (`Title`, `Byline`, `Excerpt`, `SiteName`, `Language`, `ImageURL`, `PublishedTime`, `ModifiedTime`); a missing timestamp is nil.
- `TextPartial` is true when the text is under 300 runes and there is an excerpt. Empty text and no excerpt → `no_text`.
- A final path starting `/login`, `/authwall` or `/checkpoint` → `private` (generic, no platform names).
- `/fetch` for a target with `HasMedia == false` returns page text and `Page` with `Kind: "page"`. With media, yt-dlp runs (L2-03) and page text is the fallback when it finds no formats and isn't blocked.
- `fetchPage` returns its outcome codes as a `codeError` (`unsupported`, `private`, `no_text`); the handler copies it to `FetchResponse.Error`, a context deadline becomes `timeout`, and any other error `fetch_failed`.
- `/resolve` follows redirects until `Resolver.Final(location)` is true and returns that location; 5 hops with no final → `fetch_failed`.

## Gives

- `newProxyClient(proxyURL string, timeout time.Duration) *http.Client` (package-internal; L2-03 and the SSRF gate rely on it).
- `fetchPage(ctx, hc, rawURL) (page Page, text, finalURL string, err error)`; outcome codes travel as `codeError` (`type codeError string`), which L2-03 reuses.
- Working `/resolve` and the page path of `/fetch`.

## Uses

- `Config`, `Page`, `Target`, `Resolver`, the server skeleton and error codes from L2-01.

## Out of scope

- yt-dlp, ffmpeg, `/caption` and outcome classification: L2-03.
- Refusing private addresses at connect time: the egress proxy (L2-05), proved by the SSRF gate (L2-06).
- Turning page metadata into `SavedPost` fields: L2-13a and the adapters' `FetchMapper` (L2-16).

## Done when

`cd server && go test ./pkg/fetch/ -run 'Client|Redirect|Page|LoginWall|Resolve' -count=1` → `ok`.

## Read first

- Lane overview: [docs/plans/lane-2-fetcher-import.md](../../plans/lane-2-fetcher-import.md)
- Plan: [plan.md](plan.md)
- [docs/architecture.md](../../architecture.md): "Fetcher (mode `fetcher`, own image)", "Tools and packages (final, 2026-12-13)"; decisions 7 and 22.
- `docs/research/post-shapes-youtube-reddit-linkedin-web.md` (go-readability v2, web §4.3).
