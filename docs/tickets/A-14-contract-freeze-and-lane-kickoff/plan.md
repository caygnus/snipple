# A-14: Contract freeze and lane kickoff (A-GATE) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Contract freeze and lane kickoff (A-GATE)

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/phase-a-foundation.md](../../plans/phase-a-foundation.md) ("Global Constraints" apply to this ticket).

---

### A-14: Contract freeze and lane kickoff (A-GATE)

Depends on: A-01 … A-12 · Blocks: nothing · Size: 15 min

- [ ] Merge Phase A to `main`; tag `phase-a`.
- [ ] Post in the team channel: lane owners, the migration blocks, the shared-files list, and the contract-change process (README).
- [ ] Each lane owner creates a worktree and branch from `phase-a` (`git worktree add ../snipple-lane-<n> -b lane-<n>-<name> phase-a`).

**Done when:** `git tag --list phase-a` exists, CI on `main` is green, and every lane branch exists.
