---
id: L2-01
title: "`pkg/fetch` API types, client, server skeleton"
lane: lane-2-fetcher-import
size_h: 1.5
waits_for: [A-GATE]
blocks: [L2-02, L2-13a]
features: [F02]
---

# L2-01: `pkg/fetch` API types, client, server skeleton

## Why

Every link a user saves or imports is fetched by a separate, locked-down fetcher service, and the worker talks to it over HTTP. This ticket fixes that HTTP API, the client the worker uses and the server skeleton, so the rest of `pkg/fetch` and the `fetch_item` worker can be built against it. `pkg/fetch` stays a generic block that knows nothing about Snipple or any platform.

## What it must do

- Serve `POST /fetch`, `/prepare`, `/resolve`, `/caption` and `GET /healthz` (200 `{"ok":true}`).
- Status codes: 200 for every classified outcome; 400 for bad JSON, a bad `want` or `item_id`, a body over 16 KB, or a `Resolver.Target` error (`invalid_url`); 503 `busy` when a fifth request arrives while 4 run; 422 when `/prepare` refuses the input.
- The four POST routes share one 4-slot semaphore, taken before the body is read; `/healthz` takes no slot.
- Skeleton: until L2-02 and L2-03 fill them in, each POST route validates its request, `/fetch` and `/resolve` call `Resolver.Target`, then answers 501 `{"error":"not_implemented"}`.
- `item_id` must be a valid item id (`types.HasPrefix(types.PrefixItem, id)`), because it is the media directory key (`../../etc` → 400).
- Error codes: `invalid_url`, `unsupported`, `gone`, `private`, `too_large`, `no_text`, `timeout`, `fetch_failed`, `unsupported_media`. Block reasons: `platform_block` and `rate_limited`.
- The client returns an error only for transport failures, 400 and 5xx. A 422 on prepare becomes `Error: "unsupported_media"` with a nil error.
- The client sets each call's timeout itself (callers set none): `Fetch` 60 s for `metadata` and 200 s for `media`, `Prepare` 90 s, `Resolve` 30 s, `Caption` 30 s.
- `ExecRun` is the production `Tools.Run` (used when `Run` is nil): `exec.CommandContext` with stdout and stderr in buffers, returning whatever both held even on error; when `ctx` ends the process is killed and `err` is `ctx.Err()`.
- `Entries` reach the client byte for byte, so a 19-digit id stays exact.
- No import of `internal/*` or `pkg/sources`; only the standard library and go-readability. It ships its own `fx.Module`.
- `README.md` covers what the block does, its HTTP API, the security model (proxy-only, extractor allowlist, ffmpeg whitelists) and how to run it outside Snipple.

## Gives

- Types: `Config`, `Tools`, `WantMetadata`, `WantMedia`, `FetchRequest`, `FetchResponse`, `Page`, `CaptionRequest`, `CaptionResponse`, `PrepareRequest`, `PrepareResponse`, `ResolveRequest`, `ResolveResponse`, `Target`, `Resolver`.
- `ExecRun(ctx, name string, args ...string) (stdout, stderr []byte, err error)`.
- Client: `NewClient(c Config) *Client` with `Fetch`, `Prepare`, `Resolve`, `Caption`; `func Module() fx.Option { return fx.Module("fetch", fx.Provide(NewClient)) }`.
- Server: `NewServer(c Config, r Resolver) *Server` and `(*Server).Handler() http.Handler`.

## Uses

- The fetcher internal API agreed in Phase A ("Item lifecycle contract" in `docs/plans/phase-a-foundation.md`, frozen at A-14).
- Module layout and the `fetcher` mode from A-07.

## Out of scope

- Proxy-only HTTP client, page text and `/resolve` logic: L2-02.
- yt-dlp, ffmpeg, classification, `/prepare` and `/caption` logic: L2-03.
- The `Resolver` built from the adapter registry and the fetcher's HTTP server wiring: L2-04.
- Pacing rules: L2-12.

## Done when

`cd server && go test ./pkg/fetch/ -run 'Server|Client|Healthz|NoSnipple|EntriesPassThrough|ExecRun' -count=1` → `ok`.

## Read first

- Lane overview: [docs/plans/lane-2-fetcher-import.md](../../plans/lane-2-fetcher-import.md)
- Plan: [plan.md](plan.md)
- [docs/architecture.md](../../architecture.md): "Blocks and layers", "Fetcher (mode `fetcher`, own image)"; decisions 7 and 33.
- [docs/plans/phase-a-foundation.md](../../plans/phase-a-foundation.md): "Item lifecycle contract" (Fetcher internal API, Media volume).
