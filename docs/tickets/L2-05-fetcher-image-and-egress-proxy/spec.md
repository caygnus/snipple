---
id: L2-05
title: "Fetcher image and egress-proxy image"
lane: lane-2-fetcher-import
size_h: 1.0
waits_for: [L2-04]
blocks: [L2-06]
features: [F02]
---

# L2-05: Fetcher image and egress-proxy image

## Why

The fetcher runs untrusted downloads, so it ships in its own minimal image with pinned, checksummed tools, and all its traffic goes through an egress proxy that refuses private addresses. This ticket finishes both images from the Phase A skeletons.

Owner: integration owner (D45). Runs on day 1 once L2-04 is merged to `main`.

## What it must do

- `deploy/fetcher.Dockerfile` has four stages: `build`, `tools`, `runtime`, `final`.
- Every image builds for `linux/amd64` and `linux/arm64` (D58). The Go `build` stage runs on `--platform=$BUILDPLATFORM` and cross-compiles with `GOARCH=$TARGETARCH`, so arm64 needs no emulated Go build.
- `build` makes the server binary `/snipple` only; the SSRF gate binaries and their stages are L2-06's.
- `tools` downloads yt-dlp, a static BtbN ffmpeg (`linux64-gpl` for amd64, `linuxarm64-gpl` for arm64) and deno per `TARGETARCH` (amd64, arm64), each pinned by version and checked with `sha256sum -c`. Pin the latest stable on build day and comment the versions.
- `runtime` (`debian:bookworm-slim`): uid/gid 65532, `yt-dlp` and `deno` in `/usr/local/bin`, ffmpeg and ffprobe in `/opt/ffmpeg/bin/` (not on `PATH`), `/media` owned by 65532, `ENTRYPOINT ["/snipple"]`, `CMD ["fetcher"]`.
- `final` adds nothing to `runtime` and comes last, so a plain `docker build` gives the fetcher.
- `deploy/egress-proxy/Dockerfile` builds smokescreen from the commit pinned in `ARG SMOKESCREEN_COMMIT` (A-10's skeleton value, else the head of `github.com/stripe/smokescreen` master on build day, commented with the date) into `distroless/static:nonroot`, listening on port 4750, with one `--deny-range` per private IPv4 and IPv6 range listed in the plan.
- `acl.yaml`: `services: []`, `default` action `open`, global deny list `localhost`, `*.localhost`, `*.internal`, `*.local`.

## Gives

- Docker stages `build`, `runtime` and `final` of `deploy/fetcher.Dockerfile` (L2-06 adds its gate stages between `runtime` and `final`).
- The egress-proxy image and `deploy/egress-proxy/acl.yaml`.

## Uses

- The fetcher server and `fetcher` mode from L2-04.
- Phase A's Dockerfile skeletons and Compose/Kamal setup from A-10.

## Out of scope

- The SSRF gate tests, `ssrfhost`, the `ssrf-build` and `ssrf-gate` stages and the Compose override: L2-06.
- Kamal and Compose service definitions: A-10.

## Done when

- `docker build -f deploy/fetcher.Dockerfile -t sb-fetcher .` and `docker build -t sb-proxy deploy/egress-proxy` both succeed.
- Both images build for both architectures (D58): `docker buildx build --platform linux/amd64,linux/arm64 -f deploy/fetcher.Dockerfile .` and the same for `deploy/egress-proxy` succeed.
- `docker run --rm --read-only --tmpfs /tmp --entrypoint yt-dlp sb-fetcher --version` prints the pinned version; the same for `deno --version` and `/opt/ffmpeg/bin/ffmpeg -version`.
- `docker run --rm --entrypoint id sb-fetcher -u` prints `65532`.
- `docker run --rm --entrypoint sh sb-fetcher -c 'command -v ffmpeg'` exits 1.
- The proxy starts with its ACL: `docker run -d --name sb-proxy-check sb-proxy && sleep 2 && docker inspect -f '{{.State.Running}}' sb-proxy-check` prints `true` (an ACL that fails to load exits at start); then `docker rm -f sb-proxy-check`.
- That the proxy refuses private addresses is proved by L2-06's gate, not here.

## Read first

- Lane overview: [docs/plans/lane-2-fetcher-import.md](../../plans/lane-2-fetcher-import.md)
- Plan: [plan.md](plan.md)
- [docs/architecture.md](../../architecture.md): "Fetcher (mode `fetcher`, own image)", "Fetcher image", "Deployment"; decisions 7, 25, 26 and 39.
- README D45 in [docs/plans/README.md](../../plans/README.md).
