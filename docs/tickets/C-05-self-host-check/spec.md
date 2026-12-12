---
id: C-05
title: "Self-host check"
lane: phase-c-integrate-ship
size_h: 1.5
waits_for: [C-04a, C-04c]
blocks: [C-09]
features: []
---

# C-05: Self-host check

## Why

Self-hosting is part of the product promise. This ticket writes the guide and has someone who did not build the server follow it on a fresh machine, so a stranger can run Snipple on their own Supabase project. Owner: the Lane 2 owner after C-02.

## What it must do

- Before rewriting the root `README.md`, keep the Python-bot text. If `legacy/python/README.md` does not exist yet (C-07 has not run), write it with `mkdir -p legacy/python && git show origin/main:README.md > legacy/python/README.md`. C-07 adds its "superseded" line to that file.
- Write `docs/self-host.md`. `<your-domain>` stands for the self-hoster's domain throughout. It covers:
  - prerequisites: a machine with Docker, a domain, a free Supabase project, and a Vercel AI Gateway key with transcription enabled; optionally a Telegram bot token and a YouTube Data API key;
  - the Supabase settings list in the plan, Step 1, each marked required or optional;
  - `deploy/.env` with `BILLING=off`. `DATABASE_URL` is the `app_rw.<ref>` session pooler (port 5432); `MIGRATE_DATABASE_URL` is the owner on the session pooler; `APP_RW_PASSWORD` comes from `openssl rand -hex 24`. Never use the transaction pooler.
  - commands run from the repo root, where `-f deploy/compose.yaml` loads `deploy/.env` by itself:
    - `docker compose -f deploy/compose.yaml --profile tools run --rm migrate`;
    - `docker compose -f deploy/compose.yaml up -d`, with Caddy for TLS (`SITE_DOMAIN=<your-domain>`);
    - or `bun run up` (A-10), which does both.
  - connecting the Android app, web app or extension by entering only the server URL (P6);
  - Google sign-in on Android needs the published app's Google client id in the self-hoster's Supabase Google provider (D25); magic links work without it;
  - magic links on a free Supabase project use the built-in mailer, which sends only a few emails an hour. Set custom SMTP (Auth → SMTP settings) before inviting anyone.
  - `PUSH=off`: only the published app's Firebase project can push, so digests and reminders go to Telegram;
  - backups: run `deploy/backup.sh` (`deploy/README.md` "Backups" and "Restore") or use export.
- Update root `README.md`: new product description and a "Self-host" section linking `docs/self-host.md`.
- A team member who did not build the server follows the doc on a fresh machine or VM with a new Supabase project, without help.
- On that install: sign in on the web app, save a YouTube link, search it, and connect Claude Desktop over MCP. `/v1/me` shows unlimited limits (`-1`), and there are no billing screens.
- Every question the tester asks gets answered in the doc.

## Gives

- `docs/self-host.md`.
- Root `README.md` with the product description and "Self-host" section.
- `legacy/python/README.md` with the old root README text, if C-07 has not made it yet.

## Uses

- `deploy/compose.yaml`, `deploy/.env.example` and CI's Compose/Kamal parity check from A-10 and A-11.
- Hosted Supabase settings from C-04a Step 3 (as the model for the self-host list); `deploy/backup.sh` and the restore runbook from C-04c.
- Server URL connection on each client from L4A-03, L4B-03 and L5-03.

## Out of scope

- Moving the Python bot code and the "superseded" line: C-07.
- Pointing the README at the hosted instance and benchmark results: C-09.

## Done when

Step 2-3 succeed with no undocumented step; every question the tester asked is now answered in `docs/self-host.md`.

## Read first

- Lane overview: [docs/plans/phase-c-integrate-ship.md](../../plans/phase-c-integrate-ship.md)
- Plan: [plan.md](plan.md)
- `docs/architecture.md`: Deployment; Push notifications; Auth; Billing and quotas (hosted only)
- `docs/plans/README.md`: Decisions taken D4, D25, D33
