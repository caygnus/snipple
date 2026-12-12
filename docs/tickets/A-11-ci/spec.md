---
id: A-11
title: "CI"
lane: phase-a-foundation
size_h: 0.5
waits_for: [A-09, A-10]
blocks: [A-14]
features: []
---

# A-11: CI

## Why

Every PR and every push to `main` runs format, lint, generated-code check, type checks and tests against a real local Supabase. A broken contract, a stale generated file or a missing RLS policy can't merge.

## What it must do

- One workflow, `.github/workflows/ci.yml`, on `pull_request` and `push` to `main`.
- Job `ci`:
  - checkout with `fetch-depth: 0` (for `--affected`), `jdx/mise-action`, `bun install --frozen-lockfile`;
  - `supabase start -x studio,imgproxy,inbucket,edge-runtime,logflare,vector`, then `bun run --cwd server migrate:local`;
  - `bun run ci` with `CI=true`, so local-Supabase tests fail instead of skipping.
- Job `server-tests-full`: on push to `main` only, `go test -race ./...`.
- Job `images`: build the `server` and `fetcher` (`--target final`) Dockerfiles, with no push on PRs, and run `bun deploy/check-parity.ts`.
- Job `ssrf`: runs the SSRF gate's compose command (the gate is the integration owner's L2-06, D45) on every PR and push, with no path filter. Until `deploy/egress-proxy/compose.ssrf.yaml` exists it prints "ssrf gate not present yet" and passes.
- No Android job: turbo runs with `--filter='!android'`.
- Secrets for CI come from an Infisical machine identity (none needed in Phase A).
- Required checks on `main`: `ci`, `images`, `ssrf`.

## Gives

- `.github/workflows/ci.yml` with the job names `ci`, `server-tests-full`, `images`, `ssrf` (branch protection refers to them).

## Uses

- The root `ci` script and toolchain from A-01.
- `migrate:local` from A-04.
- The isolation gate from A-09.
- The Dockerfiles, `deploy/.env.example` and `deploy/check-parity.ts` from A-10.

## Out of scope

- Branch protection on `main`: C-02.
- The SSRF gate itself (`compose.ssrf.yaml`): the integration owner in L2-06 (D45).
- The Android release workflow: L4A-15.

## Done when

A PR touching only a comment runs green, and a PR that removes an RLS policy fails `ci` with `TestEveryAppTableHasRLS`.

## Read first

- Lane overview: [docs/plans/phase-a-foundation.md](../../plans/phase-a-foundation.md)
- Plan: [plan.md](plan.md)
- Architecture: [docs/architecture.md](../../architecture.md) sections "Monorepo and tooling", "Infrastructure and operations", "Tenant isolation (applies to every component)"; decision 31.
