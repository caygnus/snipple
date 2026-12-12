---
id: L4B-13
title: "Lane done check"
lane: lane-4b-web
size_h: 1.75
waits_for: [C-01, L4B-02, L4B-03, L4B-04, L4B-05a, L4B-05b, L4B-06, L4B-07, L4B-08, L4B-09, L4B-10, L4B-11, L4B-14, L4B-15, L4B-12]
blocks: [C-02]
features: []
---

# L4B-13: Lane done check

## Why

Before the final merge, the team needs proof that the whole web app builds, passes its checks, is served correctly as static files, and works against real endpoints. This ticket removes the day-1 stand-in and runs those checks. Roadmap done-when: "Import upload, search, settings, the MCP consent page, export, account deletion and billing work against the generated client; static build embedded in and served by the Go `api`" (Step 3 checks it locally through the Compose stack, where self-host's Caddy sits in front of the `api`).

## What it must do

- Starts after C-01 (day 2 morning, D2): deleting the middleware leaves the real `getConfig` (L7-10) as the only config source, and C-01 merges it.
- Delete the `SNIPPLE_DEV_CONFIG` middleware from `vite.config.ts` and its README line.
- Whole-lane checks: `bun run --cwd packages/ui check-types && turbo run check-types test --filter=web` all pass.
- With local Supabase running (`supabase start`) and `deploy/.env` filled from A-10's example, `bun run up` (rebuilds the server image, whose Dockerfile builds `apps/web` into `server/internal/webui/dist/`, embedded and served by the Go `api`), then:
  - `https://localhost/settings` returns `200 text/html; charset=utf-8` (SPA fallback);
  - `https://localhost/privacy` contains "Privacy policy" (prerendered page);
  - `https://localhost/v1/nope` returns JSON with `"code"`, not HTML.
- Day 2 morning, after C-01 (D2), against staging with the dev proxy and a throwaway account, tick each page: the landing at `/` signed out, sign-in (Google and magic link, landing on Find at `/`), search and browse, item detail deepening, import (real export and a 3-line `snipple.post.v1` NDJSON file), settings (timezone, digest, Telegram, usage, billing, export), `/delete-account`, `/oauth/consent` (if S1 go).
- The ticks go in this ticket's PR body as a checklist, one line per page, each ticked or marked "moved to C-03". A page whose server lane did not merge at C-01 is checked in C-03 instead and also listed in `docs/plans/checkpoint-day1.md`.

## Gives

- A web lane ready for C-02's final merge; `vite.config.ts` without the dev config stand-in.

## Uses

- Every L4B ticket above (L4B-12 only if it ran); C-01 (day-1 checkpoint merge, which brings L7-10's `getConfig`).
- `internal/webui` from A-07; the server Dockerfile, Compose and self-host Caddy from A-10; staging and the hosted Supabase project from C-01.
- Server endpoints from Lanes 1, 2, 3, 6 and 7, merged at C-01.

## Out of scope

- End-to-end paths on the deployed instance: C-03 (paths 2, 4, 5, 7).
- Building and deploying the server image with the embedded bundle: C-04. `/privacy` content: C-08. Self-hosted sign-in: C-05.

## Done when

Step 2 passes, Step 3's three curls give the stated output, and the PR body's Step 4 checklist has every page ticked or marked "moved to C-03".

## Read first

- Lane overview: [docs/plans/lane-4b-web.md](../../plans/lane-4b-web.md) ("What this lane needs from others")
- Plan: [plan.md](plan.md)
- [docs/architecture.md](../../architecture.md): "Deployment", "Web app (`apps/web`, SvelteKit)"; decision 39.
- [docs/roadmap.md](../../roadmap.md) Phase B row "4b Web app"; [docs/plans/README.md](../../plans/README.md): D2.
