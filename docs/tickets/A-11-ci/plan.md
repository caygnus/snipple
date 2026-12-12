# A-11: CI Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** CI

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/phase-a-foundation.md](../../plans/phase-a-foundation.md) ("Global Constraints" apply to this ticket).

---

### A-11: CI

Depends on: A-09, A-10 · Blocks: A-14 · Parallel with: A-12 · Size: 30 min

**Files:** Create `.github/workflows/ci.yml`.

Jobs (on `pull_request` and `push` to `main`):
- `ci`: checkout (fetch-depth 0 for `--affected`); `jdx/mise-action`; `bun install --frozen-lockfile`; `supabase start -x studio,imgproxy,inbucket,edge-runtime,logflare,vector`; `bun run --cwd server migrate:local`; `bun run ci` (format, oxlint, `gen:check`, `turbo run check-types test --affected`) with `CI=true` (local-Supabase tests may not skip). Secrets for CI-only needs come from an Infisical machine identity (none needed for tests in Phase A).
- `server-tests-full`: on `push` to `main` only, `go test -race ./...` (not just affected).
- `images`: build `server` and `fetcher` Dockerfiles (no push on PRs) and run `bun deploy/check-parity.ts`.
- No Android job on push or pull requests (architecture decision 31): the `ci` turbo command runs with `--filter='!android'`, so Gradle never runs in push CI. Android unit tests run locally (`turbo run test --filter=android`) and in Lane 4a's release workflow.
- `ssrf` (the job is written here in Phase A): runs the SSRF gate (the integration owner's L2-06, D45) with `docker compose --env-file deploy/.env.example -f deploy/compose.yaml -f deploy/egress-proxy/compose.ssrf.yaml --profile ssrf run --rm --build ssrf-gate` on every PR and push (no path filter, so the required check always reports); until L2-06's `compose.ssrf.yaml` exists the step prints "ssrf gate not present yet" and passes. `images` builds the fetcher with `--target final`.
- Required checks on `main`: `ci`, `images`, `ssrf` (branch protection set in C-02).

**Done when:** a PR touching only a comment runs green, and a PR that removes an RLS policy fails `ci` with `TestEveryAppTableHasRLS`.
