---
title: Self-host Snipple
description: Run the whole stack on your own server with Docker Compose.
order: 2
---

Snipple is open source under AGPL-3.0, and the whole stack runs on your own
server with Docker Compose. You bring a Supabase project for the database and
sign-in, and a Vercel AI Gateway key for transcripts, summaries and search.
Self-hosting has no quotas; only the daily AI spend cap you set applies.

You need a machine with Docker, a domain, a free Supabase project, and a Vercel
AI Gateway key with transcription turned on. A Telegram bot token is optional.

1. In Supabase, turn on Google and magic-link sign-in, the OAuth 2.1 server, and
   dynamic client registration (Claude and ChatGPT sign in through it).
2. Copy `deploy/.env.example` to `deploy/.env`. Set `SNIPPLE_BILLING=off`,
   `SITE_DOMAIN=<your-domain>` and `SNIPPLE_PUBLIC_URL=https://<your-domain>`
   (no trailing slash). Point `SNIPPLE_DATABASE_URL` (the `app_rw` role) and
   `SNIPPLE_MIGRATE_DATABASE_URL` (the `postgres` role) at Supabase's session
   pooler (port 5432), not the transaction pooler, with their passwords.
3. From the repo root, run the migrations, then start the stack:

   ```sh
   docker compose -f deploy/compose.yaml --profile tools run --rm migrate
   docker compose -f deploy/compose.yaml up -d
   ```

   Run the migrations again on every upgrade.

4. Enter `https://<your-domain>` as the server address in the Android app or the
   extension and sign in. The API serves no web UI (decision 60); the web app is
   hosted separately, or built from `apps/web` and pointed at this server.

Self-hosting has no quotas; only the daily AI spend cap you set applies. Phone
notifications need the published app's Firebase project, so a self-hosted server
sends your roundup and reminders through your own Telegram bot instead.

| Part              | Built with                                                  |
| ----------------- | ----------------------------------------------------------- |
| Server            | Go · Postgres with pgvector (Supabase)                      |
| AI                | Vercel AI Gateway: Claude, Voyage embeddings, transcription |
| Android           | Kotlin · Jetpack Compose                                    |
| Web app           | SvelteKit                                                   |
| Browser extension | WXT · Svelte                                                |
| Also              | Telegram bot · MCP server                                   |

The design is in
[architecture.md](https://github.com/omkar273/snipple/blob/main/docs/architecture.md);
every setting is in `deploy/.env.example`.
