---
id: C-02
title: "Final merge and every gate test"
lane: phase-c-integrate-ship
size_h: 2.0
waits_for: [C-01, L1-14, L2-06, L2-15, L3-10, L4A-17, L4B-13, L5-10, L6-11, L7-09]
blocks: [C-04a, L1-10]
features: []
---

# C-02: Final merge and every gate test

**After D57:** there are no lane branches. Every lane ticket is already on `main` through its own PR, so read "merge the lane branches" below as "check the lane tickets are merged to `main`"; the rest of this ticket runs on `main`.

## Why

From midday on day 2 the integration owner merges the lanes C-01 left out and proves every security gate passes on `main`. Deploy is blocked until these gates pass, with no manual override, so this ticket stands between the lanes and launch.

## What it must do

- Merge the remaining lane branches in the C-01 order (1, 2, 7, 6, 3, then 4b, 5, 4a, 4c), on a branch `phase-c-merge` cut from `main`, with the C-01 green check (`gh run list … --jq '.[0].conclusion'` → `success`).
- Then run `bun run gen:check` and `cd server && go test ./cmd/... -run 'TestModesResolve|TestWorkerPeriodicKinds' -count=1`. `TestWorkerPeriodicKinds` must be green now that every lane has merged.
- Before anything touches the hosted project, check migrations on a fresh local Supabase: `supabase db reset` once, then `bun run --cwd server migrate:local` twice. Every block (Phase A, lanes 1, 2, 3, 6, 7) applies, and the second run applies nothing.
- Refuse a lane migration that is not additive (rollback in C-04a depends on it). The check is the additive-check command in the plan, run on `main...phase-c-merge`, and it must print nothing.
- Push `phase-c-merge` and open a draft PR to `main`. Run every gate in the plan's table and paste each command's output into the PR description: isolation, per-package isolation, token separation, metadata column, soft delete, block boundaries, SSRF suite, quota concurrency, payment webhook, public page fields.
- Full suites:
  - `bun run ci` without `--affected`;
  - Android unit tests locally (`turbo run test --filter=android`);
  - `cd server && go test -race ./... -count=1`;
  - both Docker images build: the `images` job is green on the PR.
- Merge the PR into `main` (merge commit). Then turn on branch protection for `main`: required checks `ci`, `images`, `ssrf`; no direct pushes.
- Delete `spikes/`, the throwaway code A-12 (S1) and A-13 (S3) left there. Results stay in `docs/research/`.

## Gives

- `main` with every lane merged, green CI and branch protection on.
- The `phase-c-merge` PR, whose description holds the output of every gate row.

## Uses

- The checkpoint merge and its order from C-01.
- Each lane's done check: L1-14, L2-15 (after L2-14), L2-06 (the SSRF suite, integration owner), L3-10, L4A-17 (with Lane 4c), L4B-13, L5-10, L6-11, L7-09.
- Gate tests: A-09 (isolation, metadata, soft delete), A-06 and Lane 6 (token separation), A-01 (depguard), L2-06 (SSRF suite), Lane 1 (quota, `pkg/ai`), L7-05 (webhook), L6-03 (public page).
- Required checks `ci`, `images`, `ssrf` from A-11; `migrate:local` from A-04; `TestWorkerPeriodicKinds` from A-07; `spikes/` from A-12 and A-13.

## Out of scope

- The VPS and first deploy: C-01. The deploy job and production settings: C-04a.
- Running the user paths on the deployed instance: C-03.
- Rerank code (L1-10, which starts after this ticket).

## Done when

- CI on `main` is green.
- `TestWorkerPeriodicKinds` passes.
- Every row of the gate table has passing output in the `phase-c-merge` PR description.
- Branch protection on `main` requires `ci`, `images` and `ssrf`.

## Read first

- Lane overview: [docs/plans/phase-c-integrate-ship.md](../../plans/phase-c-integrate-ship.md)
- Plan: [plan.md](plan.md)
- `docs/architecture.md`: Tenant isolation (applies to every component); Blocks and layers; Deployment; Decision log 31, 44
- `docs/plans/README.md`: Order of work; Changing a shared file
- `docs/roadmap.md`: Phase C: integration and ship
