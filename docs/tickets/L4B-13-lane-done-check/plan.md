# L4B-13: Lane done check Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Lane done check

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-4b-web.md](../../plans/lane-4b-web.md) ("Global Constraints" apply to this ticket).

---

### L4B-13: Lane done check

Depends on: C-01, L4B-02 … L4B-11, L4B-14, L4B-15 (and L4B-12 if run) · Blocks: C-02 · Size: 1.75 h (Step 4's staging walkthrough of eight pages, with a Dodo checkout, a Telegram link, a claude.ai connector and an account deletion, is about 1 h by itself) · Features: all of the above

Roadmap done-when: "Import upload, search, settings, the MCP consent page, export, account deletion and billing work against the generated client; static build embedded in and served by the Go `api`".

Precondition: C-01 has merged (day 2 morning, D2), so L7-10's `getConfig` is on `main`; after Step 1 it is the only source of `/v1/config`.

- [ ] Step 1: Delete the `SNIPPLE_DEV_CONFIG` middleware from `vite.config.ts` and the README's `SNIPPLE_DEV_CONFIG` line.
- [ ] Step 2: Whole-lane checks: `bun run --cwd packages/ui check-types && turbo run check-types test --filter=web` → all pass (every logic test above runs against mocked `fetch`/XHR and the generated types, which is what "against the generated client" means before C-01).
- [ ] Step 3: Static build served by the `api`, locally. Needs local Supabase (`supabase start`) and `deploy/.env` filled from A-10's `deploy/.env.example`. `bun run up` (its `up --build` rebuilds `deploy/server.Dockerfile`, which builds `apps/web` and copies `apps/web/build/` into `server/internal/webui/dist/` before `go build`; A-07, decision 39), then, through self-host's Caddy in front of the `api`:
  - `curl -sk -o /dev/null -w '%{http_code} %{content_type}' https://localhost/settings` = `200 text/html; charset=utf-8` (SPA fallback for an app route);
  - `curl -sk https://localhost/privacy | grep -c 'Privacy policy'` ≥ 1 (prerendered page, served by `internal/webui`'s `{path}`, `{path}.html`, `index.html` lookup);
  - `curl -sk https://localhost/v1/nope` returns JSON with `"code"`, not HTML (route order, phase-c Review Focus 3).
- [ ] Step 4 (day 2 morning, after C-01, decision D2): against staging, `SNIPPLE_API=https://<domain> bun run --cwd apps/web dev` (dev proxy, so no CORS; needs `http://localhost:5173/**` in the staging Supabase redirect URLs), with a throwaway Google or magic-link account:
  - `/` signed out → "Saving is easy. Finding is Snipple.", "Sign in", and "Get it on Google Play" only if staging's `play_url` is set (L4B-15);
  - `/sign-in` → Google and magic link both land on `/`, which now shows Find at the same URL (Supabase hosted, Lane 7 `getConfig`, `getMe`);
  - `/` search and browse on a few saved links: filters, each mode, "Show more", "Open original" (Lane 1);
  - `/items/<id>` of an imported text-only item → "Getting the transcript…" then the status updates (Lanes 1, 2);
  - `/import` with a small real export (team member's own) → progress bar, then counts climb every 2 s and stop at `done`; a 3-line `snipple.post.v1` NDJSON file imports with `format` `snipple.post.v1`; the platform filter and badges show names and icons from `/v1/platforms` (Lane 2);
  - `/settings`: timezone and digest save; Telegram link with the staging test bot flips to "Linked" (Lane 3); usage rows; "Upgrade" opens Dodo test-mode checkout and returns to `/settings?billing=return`; "Manage subscription" opens the portal (Lane 7); JSON and CSV export download and open (Lane 7);
  - `/delete-account` signed out → sign in → export → `DELETE` → "Your account is deleted.", and the old token gets 401 (Lane 7);
  - `/oauth/consent`: add `https://<domain>/mcp` as a connector in claude.ai → the consent page shows "Claude" and the redirect host → Allow → claude.ai lists the tools (Lane 6, if S1 go).
  Record the result in this ticket's PR body as a checklist with one line per page above, each `[x]` or "moved to C-03". A page whose server lane did not merge at C-01 is checked in C-03 instead; also list it in `docs/plans/checkpoint-day1.md`.

**Done when:** Step 2 passes, Step 3's three curls give the stated output, and the PR body's Step 4 checklist has every page ticked or marked "moved to C-03".

**Phase C verifies instead:** the real end-to-end paths on the deployed instance (C-03 paths 2 import, 4 billing, 5 MCP, 7 export and deletion), the server image with the embedded bundle in the deploy job (C-04 Step 1), `/privacy` content (C-08), and the self-hosted sign-in on a fresh install (C-05 Step 3).
