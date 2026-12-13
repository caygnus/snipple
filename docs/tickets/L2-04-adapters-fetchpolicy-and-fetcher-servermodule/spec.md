---
id: L2-04
title: "Adapters' `FetchPolicy` and `fetcher.ServerModule`"
lane: lane-2-fetcher-import
size_h: 1.0
waits_for: [L2-03]
blocks: [L2-05]
features: [F02]
---

# L2-04: Adapters' `FetchPolicy` and `fetcher.ServerModule`

## Why

`pkg/fetch` knows nothing about platforms, so something must tell it, for each URL, which yt-dlp extractors are allowed, how fast to go and what a block looks like. This ticket puts that knowledge in each platform adapter and wires the fetcher service into the `fetcher` mode, so the fetcher actually runs.

## What it must do

- Each video adapter implements A-08's `FetchPolicy` with exactly these values:

| Adapter | Pace | Blocked substrings | Extractors |
|---|---|---|---|
| instagram | 20 s, 45 s | `empty media response`, `rate-limit for accessing posts anonymously` | `instagram.*` |
| tiktok | 3 s, 8 s | — | `tiktok.*`, `vm\.tiktok` |
| youtube | 3 s, 8 s | `Sign in to confirm you` | `youtube` |
| x | 3 s, 8 s | — | `twitter` |
| reddit | 3 s, 8 s | — | `reddit` |

- Blocked substrings match case-insensitively.
- `linkedin` and `web` have no `FetchPolicy`: page text only, unpaced.
- `registryResolver` implements `fetch.Resolver`: `Target(raw)` parses with the registry and fills `Platform`, `HasMedia`, and (only when the adapter has a `FetchPolicy`) `Extractors` and `Blocked`. It errors on everything A-08's `Registry.Parse` refuses (a scheme other than http/https, no host, over 2048 characters, an IP literal, `localhost`) and on a host ending `.localhost`. `Final(loc)` is true when the registry parses it and it doesn't need resolving.
- `newFetchConfig` fills `fetch.Config` from `*config.Configuration` (`fetcher.url`, `fetcher.egress_proxy_url`, `media.dir`) and fixed tool paths: `/usr/local/bin/yt-dlp`, `/opt/ffmpeg/bin/ffmpeg`, `/opt/ffmpeg/bin/ffprobe` (L2-05's image layout), `Run: fetch.ExecRun`.
- `fetcher.ServerModule` serves `fetch.NewServer` on `:FETCHER_PORT` (`ReadHeaderTimeout` 5 s, `WriteTimeout` 200 s), with zap middleware logging `fetcher_request` {`route`, `status`, `duration_ms`}.
- `fetcher` mode reads only `MEDIA_DIR`, `FETCHER_PORT` and `EGRESS_PROXY_URL`; A-07's `TestModesResolve` passes for it.

## Gives

- `FetchPolicy` (`Pace`, `Blocked`, `Extractors`) on instagram, tiktok, youtube, x, reddit.
- `internal/service/fetcher.registryResolver`, `newFetchConfig`, `fetcher.ServerModule`.

## Uses

- `fetch.Target`, `fetch.Resolver`, `fetch.NewServer` from L2-01 to L2-03.
- `sources.Registry`, `FetchPolicy` interface, `NeedsResolve` from A-08; `builtin.Module()` (the built-in adapter registry in `pkg/sources/builtin`) from A-08; `media.Module()` and the `fetcher` mode from A-07.

## Out of scope

- The fetcher and egress-proxy images: L2-05. Checking extractor names against the pinned yt-dlp: L2-06.
- Pacing logic that reads `Pace()`: L2-12.
- `fetcher.Module` (worker side) wiring: L2-14.

## Done when

`cd server && go test ./pkg/sources/... ./internal/service/fetcher/ ./cmd/... -run 'Policies|ResolverTargets|FetcherRequestLog|ModesResolve' -count=1` → `ok`.

## Read first

- Lane overview: [docs/plans/lane-2-fetcher-import.md](../../plans/lane-2-fetcher-import.md)
- Plan: [plan.md](plan.md)
- [docs/architecture.md](../../architecture.md): "Blocks and layers", "Platform-neutral data layer", "Fetcher (mode `fetcher`, own image)", "Logging"; decisions 7, 33 and 34.
- `docs/research/instagram-fetching.md`.
