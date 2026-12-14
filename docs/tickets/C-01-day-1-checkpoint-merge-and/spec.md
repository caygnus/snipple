---
id: C-01
title: "Day-1 checkpoint merge, first VPS setup and staging deploy"
lane: phase-c-integrate-ship
size_h: 2.5
waits_for: []
blocks: [C-02, L4A-16, L4B-13, L4C-03, L5-10]
features: []
---

# C-01: Day-1 checkpoint merge, first VPS setup and staging deploy

**Lean start (decision 67):** the first hosted deploy is one production environment on one dedicated VPS, with no staging; `deploy/README.md` has the owner's first-deploy checklist. Read "staging" below as the single hosted instance before go-live unless staging has been switched on (`API_STAGING=on`).

**After D57:** there are no lane branches. Every lane ticket is already on `main` through its own PR, so read "merge the lane branches" below as "check the lane tickets are merged to `main`"; the rest of this ticket runs on `main`.

## Why

On the evening of day 1 the integration owner merges every lane branch that is green and deploys it as an unannounced first instance (production only, decision 67). The Android app, web app and extension then test against real endpoints on day 2 morning (D2). Lanes that are not green wait for C-02. Nothing hosted exists before this ticket, so it also sets up the VPS and Kamal once, from the repo's config, and deploys by hand; C-04a later automates the deploy and C-04b/C-04c harden production.

## What it must do

- Waits for no fixed list of tickets: it merges whatever lane tickets are green at the end of day 1.
- Lane branches are named after their lane overview file: `lane-1-server-core`, `lane-2-fetcher-import`, `lane-3-telegram-legacy`, `lane-4a-android`, `lane-4b-web`, `lane-4c-android-features`, `lane-5-extension`, `lane-6-find-resurface`, `lane-7-billing`.
- A branch is green when `gh run list --branch <branch> --workflow ci.yml --limit 1 --json conclusion --jq '.[0].conclusion'` prints `success`.
- Merge server lanes in the order 1, 2, 7, 6, 3 with `git merge --no-ff <branch>`. After each merge, run `bun run gen:check && (cd server && go test ./... -skip TestWorkerPeriodicKinds -count=1)`.
- Skip a lane whose branch is red. The integration owner does not fix it.
- Merge Lanes 4b and 5 if `turbo run check-types test --filter=web --filter=extension` is green. Merge Lanes 4a, then 4c, if `turbo run test --filter=android` passes locally (push CI builds no Android).
- Apply pending "Contract changes requested" in one commit on `main`, run `bun run gen`, tell lanes to rebase. `TestModesResolve` must pass after each merge.
- Before anything touches the hosted project, check the merged migrations locally:
  - `supabase db reset`, then `bun run --cwd server migrate:local` twice; both exit 0.
  - The additive check prints nothing.
- Run `cd server && go test ./cmd/... -run TestWorkerPeriodicKinds -count=1` once and record the output in `checkpoint-day1.md`. It is red until every lane merges. It may fail only on periodic kinds owned by lanes that did not merge; a missing kind from a merged lane means that merge is reverted.
- First VPS and Kamal setup, once, from the integration owner's machine with `config/deploy.yml` and `.kamal/secrets`. One dedicated VPS, one environment: production, with no staging (decision 67). C-04a adds the destination files, so here `kamal setup` and `kamal deploy` run without a destination:
  - a VPS in the Supabase projects' region, sized from the load test in `deploy/README.md` ("VPS size"; whether the fetcher runs at launch is an open owner choice), with inbound limited to SSH, HTTP and HTTPS; provider, address and firewall details stay in the owner's private notes (`.scratch/`, never committed);
  - DNS A/AAAA for the production `<api-host>` (names kept out of the repo), DNS-only so kamal-proxy gets its own certificates; the web hosts are the Cloudflare edge Worker's (decision 63), not the VPS;
  - one Supabase project, `snipple`, and Infisical `prod` holding every `deploy/.env.example` variable, set up as `docs/secrets.md` lists; an explicit `pool_max_conns` on `DATABASE_URL`;
  - images built and pushed to GHCR tagged with the commit SHA;
  - `kamal setup`, then deploys by hand with `kamal deploy` until C-04a's pipeline exists.
- Values in Infisical `prod` until go-live:
  - `BILLING=on` with Dodo `test_mode` keys and `BILLING_UPGRADE_ENABLED=true`;
  - a test Telegram bot's token and username. The production token stays out of Infisical until C-07 replaces the test one.
  - `POSTHOG_ENVIRONMENT=staging` until go-live (C-04a switches it to `production`).
- Deploy only when the isolation tests and every merged lane's gate tests are green. If Lane 2's SSRF suite is not green, stop the Kamal `fetcher` role after each deploy (`kamal app stop --roles=fetcher`) and say so in `checkpoint-day1.md`.
- On the hosted Supabase project, turn on the Google provider with the Google OAuth web client id and secret from Infisical (the user created them before hour 0, Lane 4a). Add the redirect URLs Lanes 4a, 4b and 5 post: web origin, `snipple://auth`, `https://<id>.chromiumapp.org/`, and the Firefox equivalent.
- Run the Telegram path from README "Cross-lane end-to-end paths" against the first instance with the test bot.
- Post the instance URL, `/v1/config` output and `checkpoint-day1.md` to the team.

## Gives

- `docs/plans/checkpoint-day1.md`: what merged, what didn't and why, known gaps, the `TestWorkerPeriodicKinds` output.
- `deploy/README.md` (operator runbook, first sections): first setup, manual deploy, "Change an env value and redeploy". C-04a–c add the rest.
- The VPS with Kamal set up, Infisical `prod` filled, DNS live for the API host.
- A first instance (the API and, once the edge Worker is deployed, the web app), on its own Supabase project, that day-2 lane testing uses (L4A-16, L5-10).

## Uses

- Lane branches and their done checks, whichever are green.
- `cmd/snipple` mode list and `app.ServiceModule` with every lane's constructor, plus `TestModesResolve` and `TestWorkerPeriodicKinds`.
- Isolation tests; `config/deploy.yml`, `.kamal/secrets`, `.kamal/hooks/pre-deploy`, the Dockerfiles and `deploy/.env.example`; CI; `migrate:local`.
- The Firebase project, Google OAuth web client and upload key from the user before hour 0 (Lane 4a overview).

## Out of scope

- Merging the remaining lanes and running every gate: C-02.
- The automated deploy job: C-04a. Load-tested deploys: C-04b. Backups, monitoring and the River dashboard: C-04c.
- Switching to the real Telegram bot: C-07.

## Done when

- `curl -s https://<domain>/v1/config` returns the hosted Supabase URL.
- `curl -s https://<domain>/healthz` → `{"ok":true}`.
- `docs/plans/checkpoint-day1.md` lists every lane as merged or not with the reason.
- `deploy/README.md` has the first-setup and manual-deploy commands that were run.

## Read first

- Lane overview: [docs/plans/phase-c-integrate-ship.md](../../plans/phase-c-integrate-ship.md)
- Plan: [plan.md](plan.md)
- `docs/architecture.md`: Deployment; Tenant isolation (applies to every component); Decision log 31 (no Android build on push), 39 (Kamal), 43 (domain)
- `docs/plans/README.md`: Order of work ("Cross-lane end-to-end paths"); Decisions taken D2, D4
- `docs/roadmap.md`: Checkpoint C-01 (end of day 1)
