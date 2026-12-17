# C-05: Self-host check Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Self-host check

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/phase-c-integrate-ship.md](../../plans/phase-c-integrate-ship.md) ("Global Constraints" apply to this ticket).

---

### C-05: Self-host check

Depends on: C-04a, C-04c · Blocks: C-09 · Size: 1.5 h · Owner: Lane 2 owner after C-02

**Files:** Modify: `README.md` (root: new product description and a "Self-host" section). Create: `docs/self-host.md`, and `legacy/python/README.md` if C-07 has not made it yet (Step 0).

- [ ] **Step 0:** `test -f legacy/python/README.md || (mkdir -p legacy/python && git show origin/main:README.md > legacy/python/README.md)`. This keeps the Python-bot text before the root README is rewritten, whichever of C-05 and C-07 lands first. C-07 adds its "superseded" line to that file.

- [ ] **Step 1:** Write `docs/self-host.md`, with `<your-domain>` as the self-hoster's domain throughout:
  - **Prerequisites:** a machine with Docker; a domain pointed at it; a free Supabase project; a Vercel AI Gateway key with transcription enabled. Optional: a Telegram bot token, a YouTube Data API key.
  - **Supabase settings** (the hosted list from C-04a Step 3, for a self-hoster):
    - Required:
      - Data API exposed schemas `public`, `graphql_public` only (not `app`);
      - Email provider on, "Confirm email" on;
      - Site URL `https://<your-domain>`;
      - redirect URLs `https://<your-domain>/**` (web) and `snipple://**` (Android app).
    - Required before inviting anyone: custom SMTP (Auth → SMTP settings). The built-in mailer sends only a few emails an hour and is meant for testing.
    - Optional:
      - Google provider: the published app's Google client id added (D25), for Google sign-in on Android;
      - the published extensions' redirect URLs `https://<chrome-id>.chromiumapp.org/**` and `https://<hash>.extensions.allizom.org/**`, where `<chrome-id>` is the id in the extension's Chrome Web Store URL and the Firefox value is the one recorded in `docs/plans/checkpoint-day1.md`;
      - if the hosted instance has the OAuth server (S1 go): OAuth 2.1 server on, dynamic client registration on, authorization URL `https://<your-domain>/oauth/consent`, for claude.ai and ChatGPT connectors. Without it, Claude Desktop uses an API token.
  - **`deploy/.env`:** copy `deploy/.env.example` and set:
    - `SNIPPLE_PUSH_ENABLED=false`, `API_HOST=<your-domain>`, `SNIPPLE_API_URL=https://<your-domain>`;
    - `DATABASE_URL` = session pooler (port 5432) as `app_rw.<ref>`, never the transaction pooler;
    - `SNIPPLE_DATABASE_MIGRATE_URL` = the owner (`postgres.<ref>`) on the session pooler;
    - `SNIPPLE_DATABASE_APP_RW_PASSWORD` from `openssl rand -hex 24`;
    - the Supabase URL and anon key; `AI_GATEWAY_API_KEY`.
  - **Run** from the repo root (Compose loads `deploy/.env` because `deploy/` is the project directory):
    - `docker compose -f deploy/compose.yaml --profile tools run --rm migrate`;
    - `docker compose -f deploy/compose.yaml up -d`, with Caddy for TLS;
    - or `bun run up` for both.
    The hosted instance uses Kamal, and CI's parity check keeps both on the same images and variable names.
  - **Clients:** connect the Android app, web app or extension by entering only the server URL (P6).
  - **Push:** `SNIPPLE_PUSH_ENABLED=false`. Only the published app's Firebase project can push to it, so digests and reminders go to Telegram (architecture "Push notifications").
  - **Backups:** run `deploy/backup.sh` from cron as in `deploy/README.md` "Backups", restore as in "Restore", or use export.
  Then rewrite the root `README.md`: the new product description and a "Self-host" section linking `docs/self-host.md`.
- [ ] **Step 2:** A team member who did not build the server follows the doc on a fresh machine (or a fresh VM) with a **new** Supabase project, without help.
- [ ] **Step 3:** On that install: sign in on the web app, save a YouTube link, search it, connect Claude Desktop over MCP, confirm `/v1/me` shows unlimited limits (`-1`).

**Done when:** Step 2-3 succeed with no undocumented step; every question the tester asked is now answered in `docs/self-host.md`.
