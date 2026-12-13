# Tickets

Every v1 ticket has its own folder: `spec.md` says what and why, `plan.md` gives the build steps and proposed tests. Built from each spec's front-matter by `.scratch/tickets/build_board.py`; edit the specs, not this table.

**Picking a ticket:** read its `spec.md`, then check every ticket in "Waits for" is merged into `main` ("After Phase A" means it needs only the frozen contract). Write tests only when the human asks (AGENTS.md, Rules), and finish when the spec's "Done when" passes. Lane rules (global constraints) live in the lane overview the spec links to; `docs/architecture.md` wins any disagreement.

161 tickets, 229.25 h in all; 24 lane tickets can start the moment Phase A is done. Lanes are suggested owners, not walls.

## Phase A: foundation (15.25 h)

Overview: [docs/plans/phase-a-foundation.md](../plans/phase-a-foundation.md)

| Ticket | Title | Size | Waits for | After Phase A |
|---|---|---|---|---|
| [A-01](A-01-toolchain-and-repo-skeleton/spec.md) | Toolchain and repo skeleton | 0.75 h | nothing | — |
| [A-02](A-02-config-logging-fx-modes/spec.md) | Config, logging, fx modes | 0.75 h | A-01 | — |
| [A-03](A-03-huma-contract-openapi-mode-ts/spec.md) | Huma contract, `openapi` mode, TS client | 2 h | A-01, A-02, A-08 | — |
| [A-04](A-04-migrations-and-the-migrate-mode/spec.md) | Migrations and the `migrate` mode | 1 h | A-02 | — |
| [A-05](A-05-withuser-sqlc-layout-test-harness/spec.md) | `WithUser`, sqlc layout, test harness | 0.75 h | A-04 | — |
| [A-06](A-06-auth/spec.md) | Auth | 0.75 h | A-03, A-05 | — |
| [A-07a](A-07a-job-kinds-ports-media-notify/spec.md) | Job kinds, ports, media and notifications | 1 h | A-03, A-05 | — |
| [A-07b](A-07b-lane-modules-http-worker-wiring/spec.md) | Lane modules, HTTP and worker wiring, modes | 1.25 h | A-06, A-07a | — |
| [A-08](A-08-platform-sources-core-pkg-sources/spec.md) | Platform sources core (`pkg/sources`) | 1.25 h | A-01 | — |
| [A-09](A-09-isolation-tests-deploy-gate/spec.md) | Isolation tests (deploy gate) | 0.75 h | A-04, A-05 | — |
| [A-10](A-10-kamal-hosted-compose-self-host/spec.md) | Kamal (hosted), Compose (self-host), Dockerfiles, Infisical | 0.75 h | A-02, A-04, A-07b | — |
| [A-11](A-11-ci/spec.md) | CI | 0.5 h | A-09, A-10 | — |
| [A-12](A-12-s1-spike-ai-gateway-and/spec.md) | S1 spike: AI Gateway and Supabase OAuth | 3 h | nothing | — |
| [A-13](A-13-s3-spike-fetching-from-the/spec.md) | S3 spike: fetching from the VPS (background) | 0.5 h | nothing | — |
| [A-14](A-14-contract-freeze-and-lane-kickoff/spec.md) | Contract freeze and lane kickoff (A-GATE) | 0.25 h | A-01, A-02, A-03, A-04, A-05, A-06, A-08, A-09, A-10, A-11, A-12, A-07a, A-07b | — |

## Lane 1: server core (21.75 h)

Overview: [docs/plans/lane-1-server-core.md](../plans/lane-1-server-core.md)

| Ticket | Title | Size | Waits for | After Phase A |
|---|---|---|---|---|
| [L1-01](L1-01-migration-00100-and-shared-item/spec.md) | Migration 00100 and shared item cards | 0.75 h | A-GATE | yes |
| [L1-02](L1-02-atomic-quota-reservation/spec.md) | Atomic quota reservation | 1.5 h | L1-01 | no |
| [L1-03a](L1-03a-pkg-ai-gateway-client/spec.md) | `pkg/ai` block: Gateway client and prices | 1.75 h | A-GATE | yes |
| [L1-03b](L1-03b-pkg-ai-spend-cap-breaker/spec.md) | `pkg/ai` block: spend cap, kill switch, breaker | 1 h | L1-03a | no |
| [L1-04](L1-04-internal-ai-domain-adapter-ports/spec.md) | `internal/service/ai` domain adapter (ports.AI) | 1 h | L1-03a, L1-03b, L1-02 | no |
| [L1-05](L1-05-createitem-and-itemsaver-saveurl/spec.md) | createItem and ItemSaver.SaveURL | 2.5 h | L1-01 | no |
| [L1-06](L1-06-uploaditem-multipart/spec.md) | uploadItem (multipart) | 1.25 h | L1-05 | no |
| [L1-07a](L1-07a-item-reads-open-deepen/spec.md) | Item reads, note, delete, open, transcribe, deepen_item | 2 h | L1-05 | no |
| [L1-07b](L1-07b-bulk-item-actions/spec.md) | Bulk item actions for Clean-up mode | 1 h | L1-07a | no |
| [L1-08a](L1-08a-understand-prompt-and-embedtext/spec.md) | Understand prompt, schema and EmbedText | 0.75 h | A-GATE | yes |
| [L1-08b](L1-08b-process-item-worker/spec.md) | Pipeline (process_item) worker | 2.5 h | L1-08a, L1-02, L1-04, L1-05, L1-07a | no |
| [L1-08c](L1-08c-auto-filing-into-folders/spec.md) | Auto-filing into folders | 0.5 h | L1-08b | no |
| [L1-09](L1-09-search-modes-filters-and-related/spec.md) | Search (modes, filters) and Related on `pkg/hybridsearch` | 1.5 h | L1-01, L1-15 | no |
| [L1-10](L1-10-rerank/spec.md) | Rerank | 1 h | L1-09, L1-04, C-02 | no |
| [L1-13](L1-13-reembed-worker/spec.md) | Reembed worker | 0.5 h | L1-08a | no |
| [L1-14](L1-14-lane-done-check/spec.md) | Lane done check | 1 h | L1-01, L1-02, L1-03a, L1-03b, L1-04, L1-05, L1-06, L1-07a, L1-07b, L1-08a, L1-08b, L1-08c, L1-09, L1-13, L1-15 | no |
| [L1-15](L1-15-pkg-hybridsearch-block/spec.md) | `pkg/hybridsearch` block | 1.25 h | A-GATE | yes |

## Lane 2: fetcher and import (24.25 h)

Overview: [docs/plans/lane-2-fetcher-import.md](../plans/lane-2-fetcher-import.md)

| Ticket | Title | Size | Waits for | After Phase A |
|---|---|---|---|---|
| [L2-01](L2-01-pkg-fetch-api-types-client/spec.md) | `pkg/fetch` API types, client, server skeleton | 1.5 h | A-GATE | yes |
| [L2-02](L2-02-proxy-only-client-page-text/spec.md) | Proxy-only client, page text, resolve | 1.5 h | L2-01 | no |
| [L2-03](L2-03-yt-dlp-runner-outcome-classification/spec.md) | yt-dlp runner, outcome classification, ffmpeg media, `/prepare` | 2.5 h | L2-02 | no |
| [L2-04](L2-04-adapters-fetchpolicy-and-fetcher-servermodule/spec.md) | Adapters' `FetchPolicy` and `fetcher.ServerModule` | 1 h | L2-03 | no |
| [L2-05](L2-05-fetcher-image-and-egress-proxy/spec.md) | Fetcher image and egress-proxy image | 1 h | L2-04 | no |
| [L2-06](L2-06-ssrf-gate-suite-deploy-blocking/spec.md) | SSRF gate suite (deploy-blocking) | 2 h | L2-05 | no |
| [L2-07](L2-07-migration-00200-attempts-import-picking/spec.md) | Migration 00200: attempts, import picking, finishing | 0.75 h | A-GATE | yes |
| [L2-08](L2-08-export-parsers-in-the-adapters/spec.md) | Export parsers in the adapters, and `sources.ParsePostFile` | 2.5 h | A-GATE | yes |
| [L2-10](L2-10-createimport-listimports-getimport-listplatforms-platform/spec.md) | `createImport`, `listImports`, `getImport`, `listPlatforms`, platform icons | 1.25 h | L2-07, L2-08 | no |
| [L2-11](L2-11-import-file-worker/spec.md) | `import_file` worker | 1.75 h | L2-10 | no |
| [L2-12](L2-12-pacing-rules-in-pkg-fetch/spec.md) | Pacing: rules in `pkg/fetch`, state in `app.fetch_pacing` | 1 h | L2-07 | no |
| [L2-13a](L2-13a-fetch-item-fetcher-path/spec.md) | `fetch_item` worker: fetcher path and outcomes | 2.25 h | L2-01, L2-07, L2-12, L2-16 | no |
| [L2-13b](L2-13b-fetch-item-metadata-path/spec.md) | `fetch_item` worker: `MetadataSource` path | 0.5 h | L2-13a | no |
| [L2-13c](L2-13c-fetch-item-captions/spec.md) | `fetch_item` worker: captions before transcription | 0.5 h | L2-13a | no |
| [L2-14](L2-14-import-tick-media-sweep-module/spec.md) | `import_tick`, `media_sweep`, module wiring | 1.25 h | L2-11, L2-13a, L2-13b, L2-13c | no |
| [L2-15](L2-15-lane-done-check/spec.md) | Lane done check | 1 h | L2-14, L7-12 | no |
| [L2-16](L2-16-adapters-fetchmapper-yt-dlp-output/spec.md) | Adapters' `FetchMapper` (yt-dlp output and page metadata → `SavedPost`) | 2 h | A-GATE | yes |

## Lane 3: Telegram (20.25 h)

Overview: [docs/plans/lane-3-telegram-legacy.md](../plans/lane-3-telegram-legacy.md)

| Ticket | Title | Size | Waits for | After Phase A |
|---|---|---|---|---|
| [L3-01](L3-01-security-definer-functions-for-chat/spec.md) | SECURITY DEFINER functions for chat lookup and code redemption | 1.5 h | A-GATE | yes |
| [L3-02](L3-02-createtelegramlinkcode-and-unlinktelegram/spec.md) | `createTelegramLinkCode` and `unlinkTelegram` | 1.5 h | L3-01 | no |
| [L3-03a](L3-03a-notify-telegram-block/spec.md) | Block `pkg/notifications/telegram` | 2 h | A-GATE | yes |
| [L3-03b](L3-03b-telegram-sender-adapter/spec.md) | The `ports.TelegramSender` adapter | 1 h | L3-01, L3-03a | no |
| [L3-04](L3-04-text-parsing-port-of-message/spec.md) | Text parsing (port of `message_text`, `URL_RE`, command split) | 1.25 h | A-GATE | yes |
| [L3-05a](L3-05a-handler-linking-find-help/spec.md) | Message handler: linking, strangers, groups, `/find`, help | 1.5 h | L3-01, L3-04 | no |
| [L3-05b](L3-05b-handler-saves-and-notes/spec.md) | Message handler: saves, notes, panic recovery | 1.5 h | L3-04, L3-05a | no |
| [L3-06](L3-06-remind-days/spec.md) | `/remind <days>` | 1.5 h | L3-05a, L3-05b | no |
| [L3-07a](L3-07a-long-poller-and-bot-tests/spec.md) | Long-poller (`app.Background`) and end-to-end bot tests | 2 h | L3-03a, L3-03b, L3-05a, L3-05b | no |
| [L3-07b](L3-07b-poll-conflict-backoff/spec.md) | Poller backoff on 409 Conflict | 1 h | L3-07a | no |
| [L3-08](L3-08-telegram-item-ready-worker-ready/spec.md) | `telegram_item_ready` worker ('ready' reply with related saves) | 2 h | L3-03a, L3-03b | no |
| [L3-09](L3-09-ops-alerts-periodic-job/spec.md) | `ops_alerts` periodic job | 2.5 h | L3-03a | no |
| [L3-10](L3-10-lane-done-check-and-the/spec.md) | Lane done check and the C-07 cutover runbook | 1 h | L3-02, L3-06, L3-07a, L3-07b, L3-08, L3-09 | no |

## Lane 4a: Android (17.75 h)

Overview: [docs/plans/lane-4a-android.md](../plans/lane-4a-android.md)

| Ticket | Title | Size | Waits for | After Phase A |
|---|---|---|---|---|
| [L4A-01](L4A-01-project-skeleton-and-build/spec.md) | Project skeleton and build | 1.75 h | A-GATE | yes |
| [L4A-02](L4A-02-apiclient-and-contract-models/spec.md) | ApiClient and contract models | 1.75 h | L4A-01 | no |
| [L4A-03](L4A-03-server-url-supabase-connection-sign/spec.md) | Server URL, Supabase connection, sign-in | 2 h | L4A-02 | no |
| [L4A-04a](L4A-04a-share-sheet-save/spec.md) | Share sheet: save and first run (F03) | 2.5 h | L4A-02, L4A-05 | no |
| [L4A-04b](L4A-04b-offline-share-queue/spec.md) | Offline share queue (D48) | 0.75 h | L4A-04a | no |
| [L4A-04c](L4A-04c-why-saved-chips/spec.md) | \"Why I saved this\" chips (D48) | 0.5 h | L4A-04a, L4A-04b | no |
| [L4A-05](L4A-05-s2-spike-what-each-app/spec.md) | S2 spike: what each app's share intent delivers | 0.75 h | L4A-01 | no |
| [L4A-07](L4A-07-item-view/spec.md) | Item view | 2.25 h | L4A-06a | no |
| [L4A-11](L4A-11-push-channels-registration-deep-links/spec.md) | Push: channels, registration, deep links | 1.25 h | L4A-03, L4A-10 | no |
| [L4A-12](L4A-12-import-upload/spec.md) | Import upload | 1 h | L4A-06a, L4A-06b, L4A-11 | no |
| [L4A-14](L4A-14-posthog-analytics-errors-and-the/spec.md) | PostHog analytics, errors and the 'Share usage data' switch | 0.75 h | L4A-03, L4A-13b | no |
| [L4A-15](L4A-15-signing-and-the-android-release/spec.md) | Signing and the `android-release` workflow | 1 h | L4A-01 | no |
| [L4A-16](L4A-16-day-2-checkpoint-verification-against/spec.md) | Day-2 checkpoint verification against staging | 0.75 h | C-01, L4A-03, L4A-04a, L4A-04b, L4A-04c, L4A-08, L4A-09, L4A-11, L4A-12, L4A-14, L4A-13a, L4A-13b | no |
| [L4A-17](L4A-17-lane-done-check/spec.md) | Lane done check | 0.75 h | L4A-15, L4A-16, L4C-03 | no |

## Lane 4c: Android features (16.5 h)

Overview: [docs/plans/lane-4c-android-features.md](../plans/lane-4c-android-features.md)

| Ticket | Title | Size | Waits for | After Phase A |
|---|---|---|---|---|
| [L4A-06a](L4A-06a-library-browse-filters-transcribe/spec.md) | Library: browse, filters, \"transcribe these\ | 2 h | L4A-02 | no |
| [L4A-06b](L4A-06b-find-search-home/spec.md) | Find: search-first home and search modes | 1.5 h | L4A-06a | no |
| [L4A-08](L4A-08-ask/spec.md) | Ask | 0.75 h | L4A-07, L4A-06b | no |
| [L4A-09](L4A-09-collections-and-public-links/spec.md) | Collections and public links | 1.75 h | L4A-07 | no |
| [L4A-10](L4A-10-reminders-and-digest/spec.md) | Reminders and digest | 1 h | L4A-07 | no |
| [L4A-13a](L4A-13a-you-account-usage-digest-notifications/spec.md) | You: account, usage, digest, notifications | 1.5 h | L4A-03, L4A-06b, L4A-10, L4A-11, L4A-12 | no |
| [L4A-13b](L4A-13b-telegram-billing-export-account-deletion/spec.md) | You: Telegram, billing, export, account deletion | 1.25 h | L4A-13a | no |
| [L4C-01](L4C-01-clean-up-mode/spec.md) | Clean-up mode | 2.25 h | L4A-02, L4A-06a, L4A-06b, L4A-09, L4A-10 | no |
| [L4C-02](L4C-02-folder-outcomes-shopping-list-map/spec.md) | Folder outcomes (shopping list, map) | 2 h | L4A-02, L4A-09 | no |
| [L4C-03](L4C-03-lane-done-check/spec.md) | Lane done check | 0.75 h | C-01, L4A-06a, L4A-06b, L4A-08, L4A-09, L4A-10, L4A-13a, L4A-13b, L4C-01, L4C-02, L4C-04 | no |
| [L4C-04](L4C-04-appearance-themes-d50/spec.md) | Appearance: themes (D50) | 1.75 h | L4A-01, L4A-13a | no |

## Lane 4b: web app (28.25 h)

Overview: [docs/plans/lane-4b-web.md](../plans/lane-4b-web.md)

| Ticket | Title | Size | Waits for | After Phase A |
|---|---|---|---|---|
| [L4B-02](L4B-02-web-skeleton-and-static-build/spec.md) | Web skeleton and static build | 1 h | A-GATE | yes |
| [L4B-03](L4B-03-runtime-config-supabase-and-api/spec.md) | Runtime: config, Supabase and API clients | 1.5 h | L4B-02 | no |
| [L4B-04](L4B-04-sign-in-auth-callback-session/spec.md) | Sign-in, auth callback, session guard, sign-out | 2 h | L5-11, L4B-03 | no |
| [L4B-05a](L4B-05a-search-result-row/spec.md) | Search result row | 1.25 h | L4B-03 | no |
| [L4B-05b](L4B-05b-search-page-and-filters/spec.md) | Search page, URL state and filters | 1.5 h | L4B-05a | no |
| [L4B-06](L4B-06-item-detail-minimal/spec.md) | Item detail (minimal) | 1.5 h | L4B-05a | no |
| [L4B-07](L4B-07-import-upload-with-progress/spec.md) | Import upload with progress | 2 h | L4B-03, L4B-05a | no |
| [L4B-08](L4B-08-settings-timezone-digest-telegram-usage/spec.md) | Settings: timezone, digest, Telegram, usage | 1.5 h | L4B-04 | no |
| [L4B-09](L4B-09-export-and-billing/spec.md) | Export and billing | 1.5 h | L4B-08 | no |
| [L4B-10](L4B-10-public-pages-privacy-and-delete/spec.md) | Public pages: `/privacy` and `/delete-account` | 1.5 h | L4B-04, L4B-09 | no |
| [L4B-11](L4B-11-mcp-oauth-consent-page/spec.md) | MCP OAuth consent page | 2 h | L4B-04 | no |
| [L4B-12](L4B-12-api-tokens-page-only-if/spec.md) | API tokens page (only if S1 is no-go) | 1 h | L4B-04, L6-10 | no |
| [L4B-13](L4B-13-lane-done-check/spec.md) | Lane done check | 1.75 h | C-01, L4B-02, L4B-03, L4B-04, L4B-05a, L4B-05b, L4B-06, L4B-07, L4B-08, L4B-09, L4B-10, L4B-11, L4B-14, L4B-15, L4B-12 | no |
| [L4B-14](L4B-14-posthog-page-views-taps-errors/spec.md) | PostHog: page views, taps, errors, 'Share usage data' | 1.5 h | L4B-04, L4B-05a, L4B-05b, L4B-06, L4B-07, L4B-08, L4B-09, L4B-10, L4B-11, L4B-15 | no |
| [L4B-15](L4B-15-signed-out-landing-page-at/spec.md) | Signed-out landing page at the web root | 1.25 h | L4B-03, L4B-04, L4B-05b | no |
| [L4B-16](L4B-16-marketing-site-apps-site/spec.md) | Marketing site (apps/site) | 3 h | A-01 | yes |
| [L4B-17](L4B-17-edge-worker-one-host-for-site-and-web/spec.md) | Edge Worker: one host for the site and the web app (router, API origin, DNS, deploy) | 2.5 h | A-07b, A-10, L4B-03, L4B-16 | no |

## Lane 5: extension and shared UI (21.5 h)

Overview: [docs/plans/lane-5-extension.md](../plans/lane-5-extension.md)

| Ticket | Title | Size | Waits for | After Phase A |
|---|---|---|---|---|
| [L5-01](L5-01-scaffold-manifest-and-builds/spec.md) | Scaffold, manifest and builds | 1.5 h | A-GATE, L5-11 | no |
| [L5-02](L5-02-s2-spike-what-an-mv3/spec.md) | S2 spike: what an MV3 extension can capture | 2.5 h | A-GATE, L5-01 | no |
| [L5-03a](L5-03a-server-connection/spec.md) | Server connection | 1 h | L5-01 | no |
| [L5-03b](L5-03b-google-sign-in-and-background/spec.md) | Google sign-in and background messages | 1.75 h | L5-03a | no |
| [L5-04a](L5-04a-extract-core-limits-web/spec.md) | Extract core, limits and web pages | 1.5 h | L5-01 | no |
| [L5-04b](L5-04b-instagram-tiktok-youtube-extractors/spec.md) | Instagram, TikTok and YouTube extractors | 1 h | L5-02, L5-04a | no |
| [L5-04c](L5-04c-linkedin-x-reddit-extractors/spec.md) | LinkedIn, X and Reddit extractors | 1 h | L5-02, L5-04a | no |
| [L5-05a](L5-05a-save-plan-audio-rule-and/spec.md) | Save plan, audio rule and error codes | 1.25 h | L5-02, L5-04a | no |
| [L5-05b](L5-05b-save-flow-badge-and-handlers/spec.md) | Save flow, badge and message handlers | 1.75 h | L5-03a, L5-03b, L5-04a, L5-05a | no |
| [L5-06](L5-06-popup/spec.md) | Popup | 2.5 h | L5-11, L5-01, L5-03a, L5-03b, L5-05a, L5-05b | no |
| [L5-07](L5-07-context-menu-save-link-to/spec.md) | Context menu 'Save link to Snipple' | 0.5 h | L5-05b | no |
| [L5-09](L5-09-store-package/spec.md) | Store package | 1.75 h | L5-06 | no |
| [L5-10](L5-10-lane-done-check/spec.md) | Lane done check | 2 h | L5-01, L5-02, L5-03a, L5-03b, L5-04a, L5-04b, L5-04c, L5-05a, L5-05b, L5-06, L5-07, L5-09, L5-11, C-01 | no |
| [L5-11](L5-11-packages-ui-components-moved-from/spec.md) | `packages/ui` components (moved from Lane 4b as L4B-01, D49) | 1.5 h | A-GATE | yes |

## Lane 6: find and resurface (24.25 h)

Overview: [docs/plans/lane-6-find-resurface.md](../plans/lane-6-find-resurface.md)

| Ticket | Title | Size | Waits for | After Phase A |
|---|---|---|---|---|
| [L6-01](L6-01-lane-6-migration-digest-scheduling/spec.md) | Lane 6 migration (digest scheduling, device claim) | 1 h | A-GATE | yes |
| [L6-02a](L6-02a-collections-crud-and-items/spec.md) | Collections CRUD and items | 2.25 h | A-GATE | yes |
| [L6-02b](L6-02b-folder-outcomes/spec.md) | Folder outcomes (shopping list, map) | 1.25 h | L6-02a, L7-03 | no |
| [L6-03](L6-03-publish-unpublish-public-page-c/spec.md) | Publish, unpublish, public page `/c/{slug}` | 2 h | L6-02a | no |
| [L6-04](L6-04-ask/spec.md) | Ask | 2.5 h | A-GATE, L1-15 | no |
| [L6-05](L6-05-pkg-mcpgw-block-oauth-protected/spec.md) | `pkg/mcpgw` block (OAuth-protected MCP server) | 2 h | A-GATE | yes |
| [L6-06](L6-06-internal-mcp-snipple-tools-on/spec.md) | `internal/service/mcp`: Snipple tools on the gateway | 2.25 h | L6-05, L1-15 | no |
| [L6-07](L6-07-pkg-notify-fcm-block/spec.md) | `pkg/notifications/fcm` block | 1.5 h | A-GATE | yes |
| [L6-08a](L6-08a-devices-and-reminder-endpoints/spec.md) | Devices and reminder endpoints | 1.25 h | L6-01, L1-01 | no |
| [L6-08b](L6-08b-push-helper-and-reminder-worker/spec.md) | Push helper and reminder worker | 1.5 h | L6-08a, L6-07 | no |
| [L6-09a](L6-09a-digest-item-picking/spec.md) | Digest item picking | 1 h | L6-08a | no |
| [L6-09b](L6-09b-digest-tick-and-send/spec.md) | Digest tick and send | 1.75 h | L6-09a, L6-08b | no |
| [L6-09c](L6-09c-latest-digest-and-opened/spec.md) | Latest digest and opened | 0.5 h | L6-08a | no |
| [L6-10](L6-10-conditional-only-if-s1-results/spec.md) | (conditional, only if `s1-results.md` says OAuth no-go): per-user API tokens for MCP | 2.5 h | L6-01, L6-06 | no |
| [L6-11](L6-11-lane-done-check/spec.md) | Lane done check | 1 h | L6-02b, L6-03, L6-04, L6-06, L6-09b, L6-09c | no |

## Lane 7: billing, account, export (20.5 h)

Overview: [docs/plans/lane-7-billing.md](../plans/lane-7-billing.md)

| Ticket | Title | Size | Waits for | After Phase A |
|---|---|---|---|---|
| [L7-01](L7-01-migration-and-sql/spec.md) | Migration and SQL | 1.5 h | A-GATE | yes |
| [L7-02a](L7-02a-payments-types-webhook-verify/spec.md) | `pkg/payments` types and webhook verification | 1.5 h | A-GATE | yes |
| [L7-02b](L7-02b-payments-dodo-api-calls/spec.md) | `pkg/payments` Dodo API calls, fake server and module | 1.5 h | L7-02a | no |
| [L7-03](L7-03-domain-service-and-plan-decision/spec.md) | Domain service and plan decision | 1.25 h | L7-01, L7-02a, L7-02b | no |
| [L7-04](L7-04-checkout-and-portal/spec.md) | Checkout and portal | 1.5 h | L7-01, L7-03 | no |
| [L7-05a](L7-05a-webhook-handler-and-apply/spec.md) | Webhook handler and `applySubscription` | 1.75 h | L7-01, L7-03 | no |
| [L7-05b](L7-05b-webhook-ordering-failures-gate/spec.md) | Webhook ordering, failures and deploy gate | 1.25 h | L7-05a | no |
| [L7-06](L7-06-requeue-over-quota-worker/spec.md) | `requeue_over_quota` worker | 1.5 h | L7-01, L7-03 | no |
| [L7-07](L7-07-monthly-quota-reset-and-lapsed/spec.md) | `monthly_quota_reset` and lapsed-plan sync | 1.75 h | L7-05a, L7-06 | no |
| [L7-08](L7-08-cancelsubscription-account-deletion/spec.md) | `CancelSubscription` (account deletion) | 0.5 h | L7-03 | no |
| [L7-09](L7-09-lane-done-check/spec.md) | Lane done check | 1.5 h | L7-04, L7-05b, L7-06, L7-07, L7-08, L7-10, L7-11, L7-12 | no |
| [L7-10](L7-10-account-was-l1-11-getconfig/spec.md) | Account (was L1-11) (getConfig, getMe, updateMe, deleteMe, assetlinks.json) | 2 h | A-GATE | yes |
| [L7-11](L7-11-export-was-l1-12-json/spec.md) | Export (was L1-12) (JSON and CSV) | 1 h | A-GATE | yes |
| [L7-12](L7-12-adapters-metadatasource-was-l2-09/spec.md) | Adapters' `MetadataSource` (was L2-09) | 2 h | A-GATE | yes |

## Phase C: integrate and ship (19 h)

Overview: [docs/plans/phase-c-integrate-ship.md](../plans/phase-c-integrate-ship.md)

| Ticket | Title | Size | Waits for | After Phase A |
|---|---|---|---|---|
| [C-01](C-01-day-1-checkpoint-merge-and/spec.md) | Day-1 checkpoint merge, first VPS setup and staging deploy | 2.5 h | A-GATE | — |
| [C-02](C-02-final-merge-and-every-gate/spec.md) | Final merge and every gate test | 2 h | C-01, L1-14, L2-06, L2-15, L3-10, L4A-17, L4B-13, L5-10, L6-11, L7-09 | — |
| [C-03](C-03-end-to-end-paths-on/spec.md) | End-to-end paths on the deployed instance | 2.5 h | C-04a | — |
| [C-04d](C-04d-build-sign-and-publish-images/spec.md) | Build, sign and publish images | 1 h | C-02 | — |
| [C-04a](C-04a-deploy-job-and-production-settings/spec.md) | Staging and production deploy pipeline, and production settings | 1.5 h | C-02, C-04d | — |
| [C-04b](C-04b-zero-error-deploy-under-load/spec.md) | Zero-error deploy under load | 0.75 h | C-04a | — |
| [C-04c](C-04c-monitoring-river-dashboard-and-backups/spec.md) | Monitoring, River dashboard and backups | 1.25 h | C-04a | — |
| [C-05](C-05-self-host-check/spec.md) | Self-host check | 1.5 h | C-04a, C-04c | — |
| [C-06b](C-06b-benchmark-runner-and-results/spec.md) | Benchmark runner and results | 2.5 h | C-04a, L1-10 | — |
| [C-07](C-07-telegram-cutover-and-legacy-move/spec.md) | Telegram cutover and legacy move | 0.75 h | C-04a, L3-10 | — |
| [C-08a](C-08a-privacy-policy-page/spec.md) | Privacy policy page | 0.5 h | C-04a | — |
| [C-08b](C-08b-google-play-closed-test/spec.md) | Google Play closed test | 2 h | C-08a | — |
| [C-08c](C-08c-chrome-firefox-submissions/spec.md) | Chrome and Firefox submissions | 0.5 h | C-08a | — |
| [C-08d](C-08d-dodo-live/spec.md) | Dodo live | 0.75 h | C-03 | — |
| [C-09](C-09-go-live/spec.md) | Go-live | 0.5 h | C-03, C-04b, C-04c, C-05, C-06b, C-07 | — |

## Split tickets

Older docs may name these IDs; each became the parts listed.

- A-07 → A-07a, A-07b
- C-04 → C-04a, C-04b, C-04c; C-04a → C-04d (build) and C-04a (staging and production pipeline), decision 62
- C-06 → C-06b
- C-08 → C-08a, C-08b, C-08c, C-08d
- L1-03 → L1-03a, L1-03b
- L1-07 → L1-07a, L1-07b
- L1-08 → L1-08a, L1-08b, L1-08c
- L2-13 → L2-13a, L2-13b, L2-13c
- L3-03 → L3-03a, L3-03b
- L3-05 → L3-05a, L3-05b
- L3-07 → L3-07a, L3-07b
- L4A-04 → L4A-04a, L4A-04b, L4A-04c
- L4A-06 → L4A-06a, L4A-06b
- L4A-13 → L4A-13a, L4A-13b
- L4B-05 → L4B-05a, L4B-05b
- L5-03 → L5-03a, L5-03b
- L5-04 → L5-04a, L5-04b, L5-04c
- L5-05 → L5-05a, L5-05b
- L6-02 → L6-02a, L6-02b
- L6-08 → L6-08a, L6-08b
- L6-09 → L6-09a, L6-09b, L6-09c
- L7-02 → L7-02a, L7-02b
- L7-05 → L7-05a, L7-05b

## Conventions that supersede older ticket wording

Where a ticket or lane plan still reads differently, these win (architecture decisions 54 to 57 and AGENTS.md):

- **Layout:** services in `internal/service/<feature>`, models and repository interfaces in `internal/domain/<feature>/model.go`, repositories in `internal/repository/postgres/<feature>/` with `queries.sql` and `dbgen` beside them, handlers in `internal/api/v1/<feature>`, request and response types in `internal/api/dto`; `Handlers`, `Merge`, `Register` and the `<Op>Op()` functions live in `internal/api`.
- **Ids:** `<prefix>_<ULID>` text from `types.GenerateUIDWithPrefix` only; id columns are `text` with no default; only `users.id` and `devices.id` stay `uuid`.
- **Errors:** `internal/errors` (`ierr`) holds every code; services and repositories return `*ierr.Error`; handlers return it; one middleware renders it. A lane adds a code to the registry, never its own.
- **Wiring:** no `Module()` per lane and no fx groups. A lane adds its constructor to `app.ServiceModule` and its handlers, routes, workers, periodic jobs and background services to `provideHandlers`, `provideRoutes`, `provideWorkers`, `providePeriodic` and `provideBackground` in `internal/app/services.go`. Blocks under `pkg/` keep a `Module()` function.
- **Tests:** a ticket's test list is a proposal, written only when the human asks and justified in the PR. A service test runs the real service over `testutil.Stores`; SQL and RLS behaviour runs on `testdb`; no tests for DTOs, static schema, defaults, tags or constants.
- **Go style:** no comments (a why goes in the commit, PR or docs; a known limit goes in the PR); no `any` as a type; money and exact values are `decimal.Decimal`; prefer `samber/lo` to hand-written loops.
- **Names:** `pkg/notifications` (`notifications.Sender`, `notifications/fcm`, `notifications/telegram`); `domain/ports` returns `items.Card`; `auth.NewVerifier` takes a `domain/auth` Repository and `Forget` is a method on the Verifier.
