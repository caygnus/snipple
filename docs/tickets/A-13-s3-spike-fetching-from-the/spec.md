---
id: A-13
title: "S3 spike: fetching from the VPS (background)"
lane: phase-a-foundation
size_h: 0.5
waits_for: []
blocks: []
features: []
---

# A-13: S3 spike: fetching from the VPS (background)

## Why

We don't know how often Instagram, TikTok and the others block fetches from a VPS IP. This background spike measures it on the real network layout, so Lane 2 can set its pacing and Phase C knows what to expect. Nothing waits on it.

## What it must do

- The team supplies 20 public post URLs per platform in `docs/research/s3-urls.txt`: Instagram reels, Instagram photo posts, TikTok, YouTube, LinkedIn, X, Reddit. Public posts only.
- On the VPS, set up the A-10 network layout:
  - smokescreen built from a pinned commit;
  - a `debian:bookworm-slim` container with the pinned yt-dlp and deno on an internal network.
- `spikes/s3/run.sh` runs `yt-dlp --proxy http://egress-proxy:4750 --use-extractors <platform> --skip-download --dump-json` per URL, 20-45 s apart for Instagram. It then runs `-f bestaudio` for the video URLs and logs the exit code and first error line.
- Write `docs/research/s3-vps-fetch.md`, one row per platform: metadata success rate, audio success rate, block signatures seen, time to first block.
- Setup takes about 30 min. The run goes on into day 1.

## Gives

- `docs/research/s3-urls.txt`, `spikes/s3/run.sh`, `docs/research/s3-vps-fetch.md`.
- The results inform Lane 2's pacing and Phase C; no ticket is blocked on them.

## Uses

- VPS access (roadmap "Before hour 0").
- The network layout described in A-10's plan, set up by hand here. The spike doesn't wait for A-10.

## Out of scope

- Pacing rules in code: L2-12.
- The production fetcher image and egress ACL: L2-05.
- Residential proxies: post-v1 (decision 25).

## Done when

`docs/research/s3-vps-fetch.md` has a table with all seven platforms, by the end of day 1.

## Read first

- Lane overview: [docs/plans/phase-a-foundation.md](../../plans/phase-a-foundation.md)
- Plan: [plan.md](plan.md)
- Architecture: [docs/architecture.md](../../architecture.md) sections "Spikes (compressed into the first hours of the build; see roadmap)", "Fetcher (mode `fetcher`, own image)", "Fetcher image"; decisions 7, 25, 26.
- Research: [docs/research/instagram-fetching.md](../../research/instagram-fetching.md).
