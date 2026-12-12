# Ticket folders Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Every ticket in `docs/plans/*.md` becomes its own folder, `docs/tickets/<ID>-<name>/` with `spec.md` and `plan.md`; tickets over 2.5 h or doing two jobs are split; a board lists them all.

**Architecture:** A script moves each ticket body into `plan.md` without rewording and writes a `spec.md` skeleton with front-matter. One subagent per lane then splits that lane's big tickets and writes the spec prose. A second script builds the board from the front-matter and checks every reference. Lane files shrink to overviews that link to the folders.

**Tech Stack:** Python 3 (stdlib only) scripts in `.scratch/tickets/`; markdown.

**Spec:** `docs/superpowers/specs/2026-12-13-ticket-folders-design.md`

## Global Constraints

- Ticket IDs stay as they are. A split ticket's parts are `<ID>a`, `<ID>b`, … (for example `L1-08a`).
- Folder name: `docs/tickets/<ID>-<kebab-name>/`, name ≤ 5 words, from the ticket title.
- `plan.md` keeps the ticket's existing text verbatim (files, interfaces, steps, commands); only the header is added. A split moves steps between parts and gives each part its own "Done when".
- `spec.md` front-matter keys, exactly: `id`, `title`, `lane`, `size_h` (number), `waits_for` (list of IDs, `A-GATE` allowed), `blocks` (list), `features` (list of `F<nn>` or decision refs), `split_from` (only on split parts).
- Split rule: `size_h` > 2.5, or two jobs in one ticket. Spikes (`A-12`, `L5-02`, `A-13`) stay whole.
- Content is not redesigned: no new scope, no changed interfaces, no changed decisions.
- Nothing is committed (the user's rule for this session).

## Review Focus

1. **A ticket body is lost or duplicated in the move.** Check: the words in all `plan.md` files minus the added headers equal the words removed from the lane files, within 2%.
2. **A split part waits for its sibling but the board says it can start at once.** Check: `build_board.py` derives "ready after Phase A" only from `waits_for ⊆ {A-GATE, A-*}`.
3. **A reference to an old ID points at a ticket that was split.** Check: `build_board.py` lists every `L…-nn` mention in `docs/` whose ID now exists only as split parts; each is changed to the part or kept with the old ID's board line.
4. **Lane totals drift.** Check: each lane's sum of `size_h` after the split equals the sum before.
5. **A dependency cycle appears after a split.** Check: `build_board.py` runs a topological sort and fails on a cycle.

---

### Task 1: Move every ticket into its folder

**Files:**
- Create: `.scratch/tickets/split.py`, `docs/tickets/<ID>-<name>/{spec.md,plan.md}` (one per ticket)

**Interfaces:**
- Produces: folders that Task 2 edits; front-matter keys above.

- [ ] **Step 1:** Write `split.py`: for each `docs/plans/{phase-a-foundation,lane-*,phase-c-integrate-ship}.md`, cut at `^### (A|C|L\d[A-C]?)-\d+`; body runs to the next `### ` ticket heading or the closing `---`. Lane = file stem. Read `Depends on`, `Blocks`, `Size`, `Features` from the body's first `Depends on:` line; Lane 4c owner notes (`**Owner: Lane 4c`) set `lane: lane-4c-android-features`. `plan.md` = header (title, agentic-workers line, Goal = ticket title, Spec = `./spec.md` and the lane file) + body. `spec.md` = front-matter + empty sections `## Why`, `## What it must do`, `## Gives`, `## Uses`, `## Out of scope`, `## Done when` (copied from the body), `## Read first`.
- [ ] **Step 2:** Self-check at the end of the script: the number of folders equals the number of ticket headings (131 plus pointer stubs skipped: `L1-11`, `L1-12`, `L2-09`), every folder has both files, and the total `size_h` per lane equals the per-lane sums from today's files.
- [ ] **Step 3:** Run `python3 .scratch/tickets/split.py` → prints `ok <n> tickets` and per-lane hours.

### Task 2: Split big tickets and write specs (one subagent per lane, in parallel)

**Files:**
- Modify: `docs/tickets/<ID>-*/` for the lane's tickets; Create: split parts' folders.

**Interfaces:**
- Consumes: Task 1's folders; the lane overview file; `docs/architecture.md`; `docs/plans/README.md` decisions.

Groups: Phase A, Phase C, L1, L2, L3, L4A + L4C, L4B, L5, L6, L7 (10 agents).

Known splits (agents confirm the cut and may find two-job tickets under 2.5 h): `L1-03`, `L1-08`, `L2-13`, `L3-03`, `L3-05`, `L3-07`, `L4A-04`, `L4A-06`, `L4B-05`, `L5-04`, `L6-02`, `L6-09`, `L7-02`, `L7-05`, `C-06`, `C-08`.

- [ ] **Step 1 (each agent):** For each ticket to split, cut `plan.md` at a step boundary into parts with one job each; each part gets its own Files, steps, size (parts sum to the original) and Done-when command; `waits_for` between parts only where one consumes the other's output. Delete the original folder; record `split_from`.
- [ ] **Step 2:** Fill every spec section from the ticket, its lane overview and the architecture: Why (1–3 sentences, the user-facing reason), What it must do (bullets), Gives / Uses (exact names copied from the Interfaces block), Out of scope (what a neighbour ticket does instead, by ID), Read first (architecture section names and decision numbers).
- [ ] **Step 3:** Report: tickets split (old → new IDs with sizes), anything in a ticket that looked wrong (not fixed: listed).

### Task 3: Build the board and check references

**Files:**
- Create: `.scratch/tickets/build_board.py`, `docs/tickets/README.md`

- [ ] **Step 1:** Write `build_board.py`: read all front-matter; fail on an unknown ID in `waits_for`/`blocks`, on a cycle, or on a lane total that differs from Task 1's printout; write `README.md`: how to pick a ticket (read `spec.md`, then `plan.md`, check `waits_for` is merged), then one table per phase/lane: ID (link), title, size, waits for, ready after Phase A (yes/no), and lines for split IDs ("L1-08 → L1-08a, L1-08b").
- [ ] **Step 2:** It also prints every mention of a split ID in `docs/**/*.md` outside `docs/tickets/`.
- [ ] **Step 3:** Run it → `ok`, then fix each printed mention to the right part.

### Task 4: Shrink lane files and point the docs at the folders

**Files:**
- Modify: `docs/plans/{phase-a-foundation,lane-*,phase-c-integrate-ship}.md`, `docs/plans/README.md`, `docs/roadmap.md`, `AGENTS.md`

- [ ] **Step 1:** In each lane file, replace the ticket bodies with a table of the lane's tickets linking to their folders; keep goal, global constraints, review focus, needs-from-others, ticket graph (IDs updated for splits), track table, kip/Runable file map.
- [ ] **Step 2:** `plans/README.md`: plan table and feature map link to ticket folders; add decision D51 (this restructure). `roadmap.md`: one line naming `docs/tickets/`. `AGENTS.md` "Picking up work": take a ticket folder from `docs/tickets/`.
- [ ] **Step 3:** Run `build_board.py` again → `ok`; run the Review Focus word-count check → within 2%.
