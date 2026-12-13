# Snipple v1 build roadmap

Target (user's decision, 2026-12-13): code for the entire product, all 13 features and all 5 clients, written in **2 days** by the user's team working in parallel lanes, with build sessions. The hosted instance (web, Telegram, MCP) goes live at the end of day 2. Store releases follow review, which takes longer than 2 days. Architecture: `docs/architecture.md`. Why this replaced the sequential plan: decision 4 in its decision log.


Tickets: one folder per ticket in [docs/tickets/](tickets/README.md) (161 tickets, D56); lane overviews in [docs/plans/](plans/README.md).
## Before hour 0: accounts only the user can create

Supabase project (same region as the VPS), Vercel AI Gateway key with transcription enabled, Dodo Payments account (test mode is enough to build), Infisical project, Google Play developer account, Chrome Web Store and Firefox Add-ons developer accounts, Firebase project with an Android app and a service-account key for FCM, Telegram bot token, PostHog project (EU region), YouTube Data API key, off-site bucket for backups, a domain (hosted: `api.` subdomain pointed at the VPS; root, `www` and `app.` on Cloudflare, decision 58), a Cloudflare account for Pages.

## Phase A: foundation (one session, sequential, ~first 4 hours)

Everything else builds against this, so nothing runs in parallel with it.

| Step | Done when |
|---|---|
| Repo layout from kip's toolchain (`mise.toml`, bun workspaces, Turborepo, oxlint/oxfmt), Go module with fx, config (Viper + validator), zap logging, Kamal `config/deploy.yml` and a self-host Compose skeleton (api, worker, fetcher, egress-proxy; Caddy in self-host only) | `mise install && bun install && turbo run check-types` passes; `docker compose up` starts every service |
| Huma operation stubs (request/response types, handlers returning 501) for every v1 endpoint; `snipple openapi` writes `api/openapi.yaml`; TS client generated into `packages/api-client` | Contract frozen for the day; later changes go through one owner |
| Migrations: schema `app`, role `app_rw`, RLS policies, all tables; `withUser` helper; auth middleware (Supabase JWKS) | Isolation tests pass: anon key reads nothing; user A sees none of user B's rows |
| S1 compressed: one Gateway call each for Claude (images + structured output), Voyage, transcription; Supabase OAuth with claude.ai against a stub `/mcp` | Models picked; OAuth path confirmed, or the API-token fallback chosen |
| S3 started in the background (yt-dlp from the VPS via the egress proxy) | Block rates written to `docs/research/` by end of day 1 |

## Phase B: parallel lanes (day 1 afternoon to day 2 midday)

One owner per lane (a team member with build sessions), each in its own worktree and its own directories. Shared files (the Huma type stubs and `openapi.yaml`, the module list in `cmd/snipple`) are changed only by the contract owner and the integration step; each server lane ships one `fx.Module`. Each lane gets a block of migration numbers so files never collide.

| Lane | Scope (directories) | Done when |
|---|---|---|
| 1 Server core | `server/internal/{items,pipeline,search,quota,ai}`, `server/pkg/{ai,hybridsearch}` (rerank built in Phase C) | A shared reel's audio and frames become a summarised, searchable item (Hindi/Marathi too); keyword/embedding/hybrid/rerank and filters work; quotas reserve atomically; spend cap and circuit breaker tested; export and account deletion work |
| 2 Fetcher + import | `server/internal/{fetcher,imports}`, `server/pkg/fetch`, platform adapters in `server/pkg/sources` (images and the SSRF gate suite by the integration owner) | SSRF tests pass (private IPs, redirects, rebinding, ffmpeg playlists refused); the four parsers pass fixtures for both Instagram dialects; a 300-link export becomes searchable from metadata with live progress; live saves jump the queue |
| 3 Telegram | `server/internal/service/telegram` | The current bot's behaviour works against the Go server (linking, every-link capture, `/find`, notes, `/remind`, digest) |
| 4a Android app | `apps/android` (Kotlin + Compose, as Runable v3) | Every v1 screen against the API contract, including account deletion; share sheet and FCM push work on a real phone; signed APK and AAB produced |
| 4c Android features | `apps/android` packages `ui/{find,library,folders,cleanup,digest,settings}` (second Android developer, from about hour 3 of Phase B) | Find, Library, Ask, Folders with outcomes, Clean-up mode, digest, settings and the theme picker work on a real phone against the checkpoint |
| 4b Web app | `apps/web` (SvelteKit, as kip), `packages/api-client` | Import upload, search, settings, the MCP consent page, export, account deletion and billing work against the generated client; static build embedded in and served by the Go `api` (self-host default); on hosted, served from a CDN on its own subdomain (L4B-17), plus a separate marketing site `apps/site` (L4B-16), decision 58 |
| 5 Extension | `apps/extension`, `packages/ui` (shared components, first ticket) | Chrome and Firefox builds save with captions (and audio where the page allows) |
| 6 Find+ and resurfacing | `server/internal/{mcp,ask,resurface,public}` | claude.ai and ChatGPT search saves over MCP; Ask cites items; digest and reminders fire; a public collection shows title, summary, note and link only |
| 7 Billing, account, export | `server/internal/{billing,account,export}`, `server/pkg/payments`, the YouTube/TikTok/Reddit metadata lookups in `server/pkg/sources` | A free user hits the limit and items wait as `over_quota`; a Dodo test-mode upgrade lifts it; webhook signature, replay and reordering tests pass |

## Checkpoint C-01 (end of day 1)

The integration owner merges every server-lane ticket that is green, runs it as a shared Compose stack the client lanes can reach, and the Android app, web app and extension lanes point at it on day 2 morning instead of fakes. Nothing that fails the gate tests is merged.

## Phase C: integration and ship (day 2 afternoon, one session)

| Step | Done when |
|---|---|
| Merge lanes, add each lane's `fx.Module`, run every test | CI green, including the isolation, SSRF and webhook tests; **deploy is blocked until these pass** |
| `kamal setup`, then `kamal deploy` to the VPS (kamal-proxy TLS, pre-deploy migrate); PostHog, uptime check, alerts, nightly `pg_dump`; one test deploy while requests run shows zero errors | Hosted instance live: web app, Telegram, MCP |
| Self-host check | A fresh install from the README works against a new Supabase project |
| Benchmark | Runner calls the API; new results published |
| Store submissions | Android closed test started (new personal Play accounts need 14 days and 12+ testers before production); APK available to sideload; extension submitted to Chrome and Firefox; Dodo switched to live when the account is approved |

## Risks accepted with the 2-day target

- Review time is short; the tests named above gate deploy.
- Less real-world testing on each platform than the sequential plan had.
- Supabase's OAuth server is a beta; if S1 fails, claude.ai/ChatGPT move to post-v1 and Claude Desktop/Code use API tokens.
- Android on the Play Store and the extension in the stores land days to weeks after the code.
