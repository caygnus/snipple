# A-13: S3 spike: fetching from the VPS (background) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** S3 spike: fetching from the VPS (background)

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/phase-a-foundation.md](../../plans/phase-a-foundation.md) ("Global Constraints" apply to this ticket).

---

### A-13: S3 spike: fetching from the VPS (background)

Depends on: VPS access · Blocks: nothing · Parallel with: everything · Size: 30 min setup, runs into day 1

- [ ] **Step 1:** Team supplies 20 public post URLs per platform (Instagram reels, Instagram photo posts, TikTok, YouTube, LinkedIn, X, Reddit) in `docs/research/s3-urls.txt` (public posts only).
- [ ] **Step 2:** On the VPS: smokescreen (built from a pinned commit) and a `debian:bookworm-slim` container with the pinned yt-dlp and deno binaries on an internal network (A-10 topology); `spikes/s3/run.sh` runs `yt-dlp --proxy http://egress-proxy:4750 --use-extractors <platform> --skip-download --dump-json` per URL, 20-45 s apart for Instagram, then `-f bestaudio` for the video URLs, logging exit code and the first error line.
- [ ] **Step 3:** Write `docs/research/s3-vps-fetch.md`: per platform, metadata success rate, audio success rate, block signatures seen, time to first block.

**Done when:** `docs/research/s3-vps-fetch.md` has a table with all seven platforms, by the end of day 1.
