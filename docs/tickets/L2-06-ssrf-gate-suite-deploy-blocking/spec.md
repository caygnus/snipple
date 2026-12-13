---
id: L2-06
title: "SSRF gate suite (deploy-blocking)"
lane: lane-2-fetcher-import
size_h: 2.0
waits_for: [L2-05]
blocks: [C-02]
features: [F02]
---

# L2-06: SSRF gate suite (deploy-blocking)

## Why

A user can paste any URL, so the fetcher is the easiest way into our private network. This ticket proves, against the real production images and proxy flags, that private addresses, redirects, DNS rebinding, odd schemes, yt-dlp's generic extractor and ffmpeg playlists are all refused. No deploy goes out until it passes.

Owner: integration owner (D45). Written as a second author, as an independent check, on day 2 morning against the C-01 checkpoint.

## What it must do

- Two stages in `deploy/fetcher.Dockerfile`, inserted after `runtime` and before `final` (which stays last): `ssrf-build` (`FROM build`) compiles `/ssrf.test` and `/ssrfhost`; `ssrf-gate` (`FROM runtime`) copies them in and runs `/ssrf.test`.
- A Compose override `deploy/egress-proxy/compose.ssrf.yaml` (profile `ssrf`) layered on the real `deploy/compose.yaml`: networks `ssrf-public` (`198.51.100.0/24`) and `ssrf-private` (`172.30.99.0/24`), both internal; the proxy gets `--allow-range=198.51.100.0/24` only, every deny range stays.
- Services `ssrf-public` and `ssrf-canary` (both `/ssrfhost`) log hits to `/hits/`; `ssrf-gate` runs in the fetcher's network namespace (`network_mode: "service:fetcher"`).
- Every gate test ends by asserting `canary.log` is empty.
- Tests, as listed in the plan: `TestProxyRefusesPrivateTargets` (GET and CONNECT, smokescreen's denial response pinned on first run), `TestProxyAllowsPublic`, `TestRedirectToPrivateRefused`, `TestRebindingRefused`, `TestCaptionPrivateRefused`, `TestSchemesRefused` (400 `invalid_url`), `TestYtDlpGenericRefused`, `TestFfmpegNotOnPath`, `TestExtractorNamesKnown`, `TestFfmpegPlaylistsRefused` (422 `unsupported_media`, a 2.5 s sine control → 200 `{3, false}`), `TestNoDirectRoute`.
- Removing `169.254.0.0/16` locally must make the gate fail.
- The required CI job `ssrf` (A-11) runs the gate command on every PR and passes with a notice until the override exists.

## Gives

- Docker targets `ssrf-build` and `ssrf-gate` of `deploy/fetcher.Dockerfile`.
- `deploy/egress-proxy/compose.ssrf.yaml`, `server/internal/service/fetcher/ssrfgate/gate_test.go` (tag `ssrfgate`), `server/internal/service/fetcher/ssrfgate/ssrfhost/main.go`.
- The gate command, used as Phase C's `GATE_SSRF_COMMAND`:
  `docker compose --env-file deploy/.env.example -f deploy/compose.yaml -f deploy/egress-proxy/compose.ssrf.yaml --profile ssrf run --rm --build ssrf-gate`

## Uses

- The fetcher and egress-proxy images and the `build`, `runtime` and `final` stages of `deploy/fetcher.Dockerfile` from L2-05.
- `fetch.YtDlpArgs` (exported), `/prepare`, `/caption` and the proxy client from L2-02 and L2-03; adapters' `Extractors()` from L2-04, read from `builtin.NewRegistry(sources.Config{})` (A-08).
- `deploy/compose.yaml` and the Kamal topology from A-10; the CI job from A-11.

## Out of scope

- The code under test: L2-02, L2-03, L2-04 (Lane 2 still owns it).
- Re-running the gate at lane done (L2-15) and on the deploy commit (C-02).

## Done when

- The gate command exits 0 and ends in `PASS`.
- A plain `docker build -f deploy/fetcher.Dockerfile -t sb-fetcher .` still gives the fetcher without the gate binaries: `docker run --rm --entrypoint sh sb-fetcher -c 'test ! -e /ssrf.test'` exits 0.

## Read first

- Lane overview: [docs/plans/lane-2-fetcher-import.md](../../plans/lane-2-fetcher-import.md)
- Plan: [plan.md](plan.md)
- [docs/architecture.md](../../architecture.md): "Fetcher (mode `fetcher`, own image)", "Fetcher image", "Deployment"; decisions 7 and 39.
- README D45 in [docs/plans/README.md](../../plans/README.md).
