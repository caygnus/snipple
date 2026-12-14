# Snipple v1 build roadmap

Target (user's decision, 2026-12-13): code for the entire product, all 13 features and all 5 clients, written in **2 days** by the user's team working in parallel lanes, with build sessions. The hosted instance (web, Telegram, MCP) goes live at the end of day 2. Store releases follow review, which takes longer than 2 days. Architecture: `docs/architecture.md`. Why this replaced the sequential plan: decision 4 in its decision log.


Tickets: one folder per open ticket in [docs/tickets/](tickets/README.md); lane overviews in [docs/plans/](plans/README.md).
## Where we are (2026-12-14)

A status snapshot, not a plan: it says what exists, how far to trust it, and what is left. The board ([docs/tickets/](tickets/README.md)) and GitHub hold the live ticket state; 138 of 162 tickets are done (issue closed), 24 are open.

**Built** (merged to `main`, issue closed):

- The Go server and its lanes: contract, schema and isolation, auth, config and wiring, the fetcher and platform sources, items and the pipeline, search, quotas, import, Telegram, find and resurface, MCP, billing, account and export. Layout and decisions are in `docs/architecture.md`.
- The clients: the Android app and its features, the web app, the browser extension, and the edge Worker that serves the site and the web app (decision 63).
- Deploy pieces that exist: the Dockerfiles, `config/deploy.yml` (one environment), the Compose file, the parity check, the secrets map, and the web deploy workflow.
- A load test of the server on a laptop (stubbed AI and fetcher, 2026-12-14) and the worker fix it found (PR 398: the worker stopped 15 seconds after start). It sized the VPS; see `deploy/README.md` "VPS size".

**Merged but not verified** (do not read "merged" as "works"):

- The Android PRs were never run on a device or emulator by a person; push CI builds no Android (decision 31).
- Several "Done when" test commands across the lanes name tests that were never written (tests are written only when the human asks, AGENTS.md), so those gates pass vacuously or match no test. They prove nothing until a real test or a live check runs.
- The live AI test has not run: the pipeline has never called the real AI Gateway, only stubs.
- Nothing is deployed: no VPS, no hosted Supabase project, no DNS, no published images. Whether Instagram, YouTube and TikTok block the VPS's address is untested.

**What remains** (the open tickets; "who" is my reading of each spec):

| Ticket | What | Who |
|---|---|---|
| C-01 | First VPS, DNS, Supabase project, Infisical `prod`, first deploy by hand (production only, decision 67; checklist in `deploy/README.md`) | Owner machine and owner accounts |
| C-02 | Final merge, every gate, branch protection | Session; branch protection needs the owner's GitHub admin |
| C-03 | End-to-end paths on the deployed instance, on a real phone | Owner machine |
| C-04d | Build, sign and publish the images | Session writes it; owner sets the packages public once |
| C-04a | Deploy pipeline, destination files, production settings, per-container limits | Session writes it; owner creates the GitHub environment, Infisical identity and Supabase settings |
| C-04b | Deploy under load, and a rollback | Session writes the load check; owner machine runs it |
| C-04c | Monitoring, River dashboard, backups | Session writes the code; owner accounts for the monitor and the bucket |
| C-05 | Self-host check on a fresh machine | Owner machine, ideally a person who did not build it |
| C-06b | Benchmark runner and results | Session, after the deploy |
| C-07 | Telegram cutover to the production bot | Owner accounts and owner machine |
| C-08a | Privacy policy page | Session drafts; owner reviews |
| C-08b | Google Play closed test | Owner accounts |
| C-08c | Chrome and Firefox submissions | Owner accounts |
| C-08d | Dodo live, once the account is approved | Owner accounts |
| C-09 | Go-live | Owner |
| L4A-15 | Android signing and the release workflow | Owner machine (keystore) and session |
| L4A-16, L4A-17, L4B-13, L4C-03, L5-10 | Lane checks on a device or browser against the first instance | Owner machine |
| L1-10 | Rerank | Session |
| L4B-12, L6-10 | API tokens, only if the OAuth spike was no-go | Not needed unless S1 says no-go |

**Deploy strategy:** a lean start of one production environment on one dedicated VPS with Kamal, deployed by hand until the pipeline exists; staging is added later behind a switch (decision 67, `deploy/README.md`). Open owner choices: whether the fetcher runs at launch (and so the VPS plan), when staging comes back, and the hosting provider.

## Before hour 0: accounts only the user can create

Supabase project (same region as the VPS), Vercel AI Gateway key with transcription enabled, Dodo Payments account (test mode is enough to build), Infisical project, Google Play developer account, Chrome Web Store and Firefox Add-ons developer accounts, Firebase project with an Android app and a service-account key for FCM, Telegram bot token, PostHog project (EU region), YouTube Data API key, off-site bucket for backups, a domain (hosted: `api.` subdomain pointed at the VPS; root and `www` on one Cloudflare Worker, decision 63), a Cloudflare account for Workers.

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
| 4b Web app | `apps/web` (SvelteKit, as kip), `packages/api-client` | Import upload, search, settings, the MCP consent page, export, account deletion and billing work against the generated client; static build hosted separately from the Go `api`, under `/app` of the one Cloudflare Worker that also serves the marketing site `apps/site` decisions 58, 60 and 63 |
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
