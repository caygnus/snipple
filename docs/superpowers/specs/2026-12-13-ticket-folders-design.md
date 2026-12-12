# Ticket folders: design

Approved by the user 2026-12-13 ("go with A, split the big tickets").

## Intent

Anyone on the team, person or agent, picks one ticket, reads only its folder (plus the links it gives), and finishes it. Today a ticket lives inside a 500 to 1,000-line lane file, next to tickets it has nothing to do with.

## Goals

- One folder per ticket under `docs/tickets/`, holding `spec.md` (what and why) and `plan.md` (test-first steps, superpowers writing-plans style).
- Each ticket has one job. A ticket over 2.5 h, or one doing two jobs, is split.
- A board, `docs/tickets/README.md`, lists every ticket with its size, what it waits for, its suggested owner, and whether it can start right after Phase A.

## Non-goals

- No new scope, no changed decisions, no changed interfaces. The content moves; it isn't redesigned.
- No issue tracker. The folders are the tickets (GitHub Issues can be created from them later).

## Approaches

- **A. A ticket starts when the tickets it waits for are merged** (chosen). Each spec lists "Waits for"; the board shows which are ready. Mostly a split of what exists, so it stays fast and keeps the interfaces the plans already settled.
- B. Every ticket starts right after Phase A against fakes of the others. More parallel, but Phase A grows 1 to 2 h, many tickets are rewritten, and the day-1 merge carries more mismatch risk. Not chosen.

## Decided

- **IDs stay.** `L1-03` stays `L1-03`, so every reference in the architecture, roadmap and plans still works. A split ticket becomes `L1-08a`, `L1-08b`; the board keeps a line for the old ID pointing at its parts.
- **Folder name:** `docs/tickets/<ID>-<short-name>/`, for example `docs/tickets/L1-03-pkg-ai/`.
- **`spec.md`:** a front-matter block (`id`, `title`, `lane`, `size_h`, `waits_for`, `blocks`, `features`) the board is built from; then Why, What it must do, Gives (interfaces it produces), Uses (what it reads from other tickets), Out of scope, Done when, and links to the architecture sections and lane rules it relies on.
- **`plan.md`:** the existing ticket body (files, interfaces, steps, commands), moved without rewording, under a writing-plans header (Goal, Architecture, Tech stack, the agentic-workers line).
- **Lane files stay as lane overviews** (`docs/plans/lane-*.md`): goal, global constraints, review focus, what the lane needs from others, the kip or Runable file map, and a table linking to the lane's ticket folders. Rules shared by every ticket of a lane live there once, and each spec links to them.
- **Phase A and Phase C tickets** get folders too (`A-01` … `A-14`, `C-01` … `C-09`).
- **Split rule:** over 2.5 h, or two jobs in one ticket. Spikes stay whole: they are one time-boxed question.

## Left to the builder

- Short folder names, and where each split falls inside a ticket's existing steps.
- The wording of Why and Out of scope, taken from the lane file, the architecture and the decisions.
