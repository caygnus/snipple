---
id: A-14
title: "Contract freeze and lane kickoff (A-GATE)"
lane: phase-a-foundation
size_h: 0.25
waits_for: [A-01, A-02, A-03, A-04, A-05, A-06, A-08, A-09, A-10, A-11, A-12, A-07a, A-07b]
blocks: []
features: []
---

# A-14: Contract freeze and lane kickoff (A-GATE)

## Why

This is the gate between Phase A and the parallel lanes. The shared files freeze, every lane branches from one tag, and from here a lane changes only its own folders. Every Phase B ticket names this ticket as `A-GATE` in its `waits_for`.

## What it must do

- Merge Phase A to `main` and tag it `phase-a`.
- Post in the team channel:
  - the lane owners;
  - the migration-number blocks;
  - the shared-files list;
  - the contract-change process (plans README "Changing a shared file").
- Each lane owner creates a worktree and branch from the tag: `git worktree add ../snipple-lane-<n> -b lane-<n>-<name> phase-a`.
- From here on, the shared files change only through the integration owner.
- A-13 may still be running; it does not hold the gate.

## Gives

- The `phase-a` tag on a green `main`.
- One branch per lane.
- The freeze of the shared files listed in the overview's "Shared files" section. Phase B tickets refer to this as `A-GATE`.

## Uses

- Everything from A-01 to A-12, merged.
- The S1 results from A-12, for the model ids and `auth.ClientIDClaim`.

## Out of scope

- The day-1 checkpoint merge: C-01.
- Branch protection on `main`: C-02.
- Changes to shared files after the freeze: the integration owner, through the contract-change process.

## Done when

`git tag --list phase-a` exists, CI on `main` is green, and every lane branch exists.

## Read first

- Lane overview: [docs/plans/phase-a-foundation.md](../../plans/phase-a-foundation.md) ("Shared files", "Migration-number blocks")
- Plan: [plan.md](plan.md)
- Plans README: [docs/plans/README.md](../../plans/README.md) "Changing a shared file", "Order of work".
- Roadmap: [docs/roadmap.md](../../roadmap.md) "Phase A: foundation (one session, sequential, ~first 4 hours)", "Phase B: parallel lanes (day 1 afternoon to day 2 midday)"; architecture decision 4.
