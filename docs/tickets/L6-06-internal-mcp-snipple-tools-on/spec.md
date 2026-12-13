---
id: L6-06
title: "`internal/service/mcp`: Snipple tools on the gateway"
lane: lane-6-find-resurface
size_h: 2.25
waits_for: [L6-05, L1-15]
blocks: [L6-10, L6-11]
features: [F12]
---

# L6-06: `internal/service/mcp`: Snipple tools on the gateway

## Why

With the gateway in place, Claude and ChatGPT need Snipple's two read-only tools: search my saves, and get one save. Saved text is written by strangers, so every result is labelled as untrusted data, capped, and carries links only from our own rows (decision 13).

## What it must do

- Exactly two tools, both `ReadOnlyHint: true`: `search_saves` and `get_save`. No write tools.
- `Register` parses `caller.Subject` as the user id; the handlers close over it.
- `search_saves`: `query` 1..500 runes; `limit` default 5, clamped 1..10; `platform` any slug matching `^[a-z0-9][a-z0-9-]{0,39}$` (no list of names, decision 34); `from`/`to` RFC 3339 or `YYYY-MM-DD`. Bad input → tool error. `query` goes through `textclean.Clean` (L1-15) and is trimmed first; empty after that (for example `"\u0000"`) → 0 hits, no search. Calls `Searcher.Search` with `cfg.Search.DefaultMode`.
- Hits: `URL` from the DB row; `Author` only `{name, handle, url}`. Caps: summary 500, note 300, author name and handle 100 each.
- `get_save`: `id` must be a valid item id (`types.HasPrefix(types.PrefixItem, id)`); loads inside `WithUser`, active only. Not found → tool error `"no save with that id"`.
  - Adds `Kind`, `KeyPoints`, `Structured`, `Caption`, `SourceSummary`, `Transcript`, `OCRText`, `PageText`, `Truncated`.
  - Caps: caption 2,000, source_summary 1,000, transcript 4,000, ocr_text 1,000, page_text 4,000, note 2,000.
  - Never returns `extra`, the link card, quoted posts, or any media or avatar URL.
  - `structured` comes back with every `url` key removed at any depth (`products[].url`, `tools[].url` are model output, and links shown to users come only from `items.url`); over 8 KB after that → omitted and `truncated: true`.
- JSON keys are snake_case: `id, title, url, platform, author, saved_at, summary, tags, note, kind, key_points, structured, caption, source_summary, transcript, ocr_text, page_text, truncated`.
- Each result is one `TextContent`: the fixed untrusted-content label (in the plan) on line one, then the JSON. Tool descriptions say results contain untrusted third-party text.
- `internal/app/services.go` provides `authjwt.Config` (Issuer `SUPABASE_URL/auth/v1`, JWKS `…/auth/v1/.well-known/jwks.json`, audience `authenticated`, refresh 15 min: the values A-06's `auth.NewVerifier` uses), from which `authjwt.Module()` builds the `*authjwt.Verifier` the gateway needs, and builds `mcpgw.Config` (`ResourceURL = PUBLIC_URL + "/mcp"`, `AuthorizationServers = [SUPABASE_URL + "/auth/v1"]`, names `"snipple"`, `Accept` requires `Role == "authenticated"` and a UUID `Subject`) and mounts `/mcp` and both `/.well-known/oauth-protected-resource` paths as one `[]app.Route` in group `"routes,flatten"` (fx flattens it into `provideRoutes`; three separate `app.Route` provides work too).
- Track `mcp_tool_called {tool}` with `an.Track` (the `*analytics.Client` passed to `NewTools`). Log `mcp_tool_called` with `tool`, `user_id`, `client_id`, `results`, `outcome`, `duration_ms`. Never log the query.
- Tests: the eight in the plan. `TestModesResolve` stays green.

## Gives

- `mcp.NewTools(s ports.Searcher, pool *pgxpool.Pool, cfg *config.Configuration, an *analytics.Client, logger *zap.Logger) mcpgw.Tools`
- Types `SearchSavesIn`, `SearchSavesOut`, `Hit`, `GetSaveIn`, `GetSaveOut`.
- Routes `/mcp`, `GET /.well-known/oauth-protected-resource` and `GET /.well-known/oauth-protected-resource/mcp`.

## Uses

- `mcpgw.New`, `Config`, `Tools`, `Module` from L6-05.
- `authjwt.Module()`, `authjwt.Config` and `authjwt.Verifier` (A-06); `ports.Searcher` (Lane 1, L1-09; `portstest.FakeSearcher` until then); `sources.Author` (A-08); `app.Route` and `provideRoutes` (A-07); `*analytics.Client` and `analytics.Nop()` (A-02); `db.WithUser`, `testdb` (A-05).
- `textclean.Clean` from L1-15.

## Out of scope

- The gateway's auth and transport: L6-05.
- API tokens: L6-10 (S1 no-go only). The consent page: L4B-11.
- Real claude.ai and ChatGPT connectors: checked in C-01/C-03.

## Done when

`cd server && go test ./internal/service/mcp/ -count=1` → `ok`.

## Read first

- Lane overview: [docs/plans/lane-6-find-resurface.md](../../plans/lane-6-find-resurface.md) ("Review Focus" 2)
- Plan: [plan.md](plan.md)
- [docs/architecture.md](../../architecture.md): "API server (`server/`, mode `api`)" (MCP endpoint, untrusted content), "Platform-neutral data layer", "Logging"; decisions 13, 34, 35, 37.
- [docs/plans/README.md](../../plans/README.md): D43 (author fields).
