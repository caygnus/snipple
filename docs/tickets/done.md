# Done tickets

A ticket is done when its GitHub issue is closed. Its folder is then removed from `docs/tickets/` (the removal is in commit `f4a7027`, PR 392), and the spec and plan stay in git history. This page lists every done ticket, with the issue, the PR that closed it and the folder name it had.

To read a done ticket's spec or plan: `git show f4a7027^:docs/tickets/<folder>/spec.md` (or `plan.md`). The files are history: their links and ticket references are not kept current. `bun tooling/tickets/claim.ts` reads done-ness from the issue state alone, so this page and the missing folders change nothing for it.

138 tickets done. A few of the first foundation tickets were merged before the repository moved, so their row names a merge commit, not a PR.

| Ticket | Title | Issue | Closed by | Folder |
|---|---|---|---|---|
| A-01 | Toolchain and repo skeleton | [#38](https://github.com/omkar273/snipple/issues/38) | `4e197c3` | `A-01-toolchain-and-repo-skeleton` |
| A-02 | Config, logging, fx modes | [#41](https://github.com/omkar273/snipple/issues/41) | `1f90636` | `A-02-config-logging-fx-modes` |
| A-03 | Huma contract, `openapi` mode, TS client | [#43](https://github.com/omkar273/snipple/issues/43) | `6e81864` | `A-03-huma-contract-openapi-mode-ts` |
| A-04 | Migrations and the `migrate` mode | [#46](https://github.com/omkar273/snipple/issues/46) | `f7ee055` | `A-04-migrations-and-the-migrate-mode` |
| A-05 | `WithUser`, sqlc layout, test harness | [#48](https://github.com/omkar273/snipple/issues/48) | `c819936` | `A-05-withuser-sqlc-layout-test-harness` |
| A-06 | Auth | [#51](https://github.com/omkar273/snipple/issues/51) | `39b1633` | `A-06-auth` |
| A-07a | Job kinds, ports, media and notifications | [#53](https://github.com/omkar273/snipple/issues/53) | `89bf2e0` | `A-07a-job-kinds-ports-media-notify` |
| A-07b | Lane modules, HTTP and worker wiring, modes | [#55](https://github.com/omkar273/snipple/issues/55) | `e669408` | `A-07b-lane-modules-http-worker-wiring` |
| A-08 | Platform sources core (`pkg/sources`) | [#58](https://github.com/omkar273/snipple/issues/58) | `8f68a25` | `A-08-platform-sources-core-pkg-sources` |
| A-09 | Isolation tests (deploy gate) | [#33](https://github.com/omkar273/snipple/issues/33) | `6d94e7f` | `A-09-isolation-tests-deploy-gate` |
| A-10 | Kamal (hosted), Compose (self-host), Dockerfiles, Infisical | [#34](https://github.com/omkar273/snipple/issues/34) | [#85](https://github.com/omkar273/snipple/pull/85) | `A-10-kamal-hosted-compose-self-host` |
| A-11 | CI | [#35](https://github.com/omkar273/snipple/issues/35) | [#96](https://github.com/omkar273/snipple/pull/96) | `A-11-ci` |
| A-12 | S1 spike: AI Gateway and Supabase OAuth | [#36](https://github.com/omkar273/snipple/issues/36) | [#117](https://github.com/omkar273/snipple/pull/117) | `A-12-s1-spike-ai-gateway-and` |
| A-13 | S3 spike: fetching from the VPS (background) | [#37](https://github.com/omkar273/snipple/issues/37) | [#132](https://github.com/omkar273/snipple/pull/132) | `A-13-s3-spike-fetching-from-the` |
| A-14 | Contract freeze and lane kickoff (A-GATE) | [#39](https://github.com/omkar273/snipple/issues/39) | [#214](https://github.com/omkar273/snipple/pull/214) | `A-14-contract-freeze-and-lane-kickoff` |
| L1-01 | Migration 00100 and shared item cards | [#62](https://github.com/omkar273/snipple/issues/62) | [#221](https://github.com/omkar273/snipple/pull/221) | `L1-01-migration-00100-and-shared-item` |
| L1-02 | Atomic quota reservation | [#63](https://github.com/omkar273/snipple/issues/63) | [#273](https://github.com/omkar273/snipple/pull/273) | `L1-02-atomic-quota-reservation` |
| L1-03a | `pkg/ai` block: Gateway client and prices | [#64](https://github.com/omkar273/snipple/issues/64) | [#232](https://github.com/omkar273/snipple/pull/232) | `L1-03a-pkg-ai-gateway-client` |
| L1-03b | `pkg/ai` block: spend cap, kill switch, breaker | [#65](https://github.com/omkar273/snipple/issues/65) | [#246](https://github.com/omkar273/snipple/pull/246) | `L1-03b-pkg-ai-spend-cap-breaker` |
| L1-04 | `internal/service/ai` domain adapter (ports.AI) | [#66](https://github.com/omkar273/snipple/issues/66) | [#279](https://github.com/omkar273/snipple/pull/279) | `L1-04-internal-ai-domain-adapter-ports` |
| L1-05 | createItem and ItemSaver.SaveURL | [#67](https://github.com/omkar273/snipple/issues/67) | [#260](https://github.com/omkar273/snipple/pull/260) | `L1-05-createitem-and-itemsaver-saveurl` |
| L1-06 | uploadItem (multipart) | [#68](https://github.com/omkar273/snipple/issues/68) | [#293](https://github.com/omkar273/snipple/pull/293) | `L1-06-uploaditem-multipart` |
| L1-07a | Item reads, note, delete, open, transcribe, deepen_item | [#69](https://github.com/omkar273/snipple/issues/69) | [#263](https://github.com/omkar273/snipple/pull/263) | `L1-07a-item-reads-open-deepen` |
| L1-07b | Bulk item actions for Clean-up mode | [#70](https://github.com/omkar273/snipple/issues/70) | [#316](https://github.com/omkar273/snipple/pull/316) | `L1-07b-bulk-item-actions` |
| L1-08a | Understand prompt, schema and EmbedText | [#71](https://github.com/omkar273/snipple/issues/71) | [#303](https://github.com/omkar273/snipple/pull/303) | `L1-08a-understand-prompt-and-embedtext` |
| L1-08b | Pipeline (process_item) worker | [#72](https://github.com/omkar273/snipple/issues/72) | [#307](https://github.com/omkar273/snipple/pull/307) | `L1-08b-process-item-worker` |
| L1-08c | Auto-filing into folders | [#73](https://github.com/omkar273/snipple/issues/73) | [#333](https://github.com/omkar273/snipple/pull/333) | `L1-08c-auto-filing-into-folders` |
| L1-09 | Search (modes, filters) and Related on `pkg/hybridsearch` | [#74](https://github.com/omkar273/snipple/issues/74) | [#255](https://github.com/omkar273/snipple/pull/255) | `L1-09-search-modes-filters-and-related` |
| L1-13 | Reembed worker | [#76](https://github.com/omkar273/snipple/issues/76) | [#309](https://github.com/omkar273/snipple/pull/309) | `L1-13-reembed-worker` |
| L1-14 | Lane done check | [#77](https://github.com/omkar273/snipple/issues/77) | [#359](https://github.com/omkar273/snipple/pull/359) | `L1-14-lane-done-check` |
| L1-15 | `pkg/hybridsearch` block | [#78](https://github.com/omkar273/snipple/issues/78) | [#247](https://github.com/omkar273/snipple/pull/247) | `L1-15-pkg-hybridsearch-block` |
| L2-01 | `pkg/fetch` API types, client, server skeleton | [#79](https://github.com/omkar273/snipple/issues/79) | [#225](https://github.com/omkar273/snipple/pull/225) | `L2-01-pkg-fetch-api-types-client` |
| L2-02 | Proxy-only client, page text, resolve | [#80](https://github.com/omkar273/snipple/issues/80) | [#258](https://github.com/omkar273/snipple/pull/258) | `L2-02-proxy-only-client-page-text` |
| L2-03 | yt-dlp runner, outcome classification, ffmpeg media, `/prepare` | [#81](https://github.com/omkar273/snipple/issues/81) | [#265](https://github.com/omkar273/snipple/pull/265) | `L2-03-yt-dlp-runner-outcome-classification` |
| L2-04 | Adapters' `FetchPolicy` and `fetcher.ServerModule` | [#82](https://github.com/omkar273/snipple/issues/82) | [#329](https://github.com/omkar273/snipple/pull/329) | `L2-04-adapters-fetchpolicy-and-fetcher-servermodule` |
| L2-05 | Fetcher image and egress-proxy image | [#83](https://github.com/omkar273/snipple/issues/83) | [#311](https://github.com/omkar273/snipple/pull/311) | `L2-05-fetcher-image-and-egress-proxy` |
| L2-06 | SSRF gate suite (deploy-blocking) | [#84](https://github.com/omkar273/snipple/issues/84) | [#334](https://github.com/omkar273/snipple/pull/334) | `L2-06-ssrf-gate-suite-deploy-blocking` |
| L2-07 | Migration 00200: attempts, import picking, finishing | [#86](https://github.com/omkar273/snipple/issues/86) | [#302](https://github.com/omkar273/snipple/pull/302) | `L2-07-migration-00200-attempts-import-picking` |
| L2-08 | Export parsers in the adapters, and `sources.ParsePostFile` | [#87](https://github.com/omkar273/snipple/issues/87) | [#317](https://github.com/omkar273/snipple/pull/317) | `L2-08-export-parsers-in-the-adapters` |
| L2-10 | `createImport`, `listImports`, `getImport`, `listPlatforms`, platform icons | [#88](https://github.com/omkar273/snipple/issues/88) | [#339](https://github.com/omkar273/snipple/pull/339) | `L2-10-createimport-listimports-getimport-listplatforms-platform` |
| L2-11 | `import_file` worker | [#89](https://github.com/omkar273/snipple/issues/89) | [#345](https://github.com/omkar273/snipple/pull/345) | `L2-11-import-file-worker` |
| L2-12 | Pacing: rules in `pkg/fetch`, state in `app.fetch_pacing` | [#90](https://github.com/omkar273/snipple/issues/90) | [#314](https://github.com/omkar273/snipple/pull/314) | `L2-12-pacing-rules-in-pkg-fetch` |
| L2-13a | `fetch_item` worker: fetcher path and outcomes | [#91](https://github.com/omkar273/snipple/issues/91) | [#328](https://github.com/omkar273/snipple/pull/328) | `L2-13a-fetch-item-fetcher-path` |
| L2-13b | `fetch_item` worker: `MetadataSource` path | [#92](https://github.com/omkar273/snipple/issues/92) | [#340](https://github.com/omkar273/snipple/pull/340) | `L2-13b-fetch-item-metadata-path` |
| L2-13c | `fetch_item` worker: captions before transcription | [#93](https://github.com/omkar273/snipple/issues/93) | [#344](https://github.com/omkar273/snipple/pull/344) | `L2-13c-fetch-item-captions` |
| L2-14 | `import_tick`, `media_sweep`, module wiring | [#94](https://github.com/omkar273/snipple/issues/94) | [#349](https://github.com/omkar273/snipple/pull/349) | `L2-14-import-tick-media-sweep-module` |
| L2-15 | Lane done check | [#95](https://github.com/omkar273/snipple/issues/95) | [#357](https://github.com/omkar273/snipple/pull/357) | `L2-15-lane-done-check` |
| L2-16 | Adapters' `FetchMapper` (yt-dlp output and page metadata → `SavedPost`) | [#97](https://github.com/omkar273/snipple/issues/97) | [#274](https://github.com/omkar273/snipple/pull/274) | `L2-16-adapters-fetchmapper-yt-dlp-output` |
| L3-01 | SECURITY DEFINER functions for chat lookup and code redemption | [#98](https://github.com/omkar273/snipple/issues/98) | [#321](https://github.com/omkar273/snipple/pull/321) | `L3-01-security-definer-functions-for-chat` |
| L3-02 | `createTelegramLinkCode` and `unlinkTelegram` | [#99](https://github.com/omkar273/snipple/issues/99) | [#327](https://github.com/omkar273/snipple/pull/327) | `L3-02-createtelegramlinkcode-and-unlinktelegram` |
| L3-03a | Block `pkg/notifications/telegram` | [#100](https://github.com/omkar273/snipple/issues/100) | [#239](https://github.com/omkar273/snipple/pull/239) | `L3-03a-notify-telegram-block` |
| L3-03b | The `ports.TelegramSender` adapter | [#101](https://github.com/omkar273/snipple/issues/101) | [#331](https://github.com/omkar273/snipple/pull/331) | `L3-03b-telegram-sender-adapter` |
| L3-04 | Text parsing (port of `message_text`, `URL_RE`, command split) | [#102](https://github.com/omkar273/snipple/issues/102) | [#226](https://github.com/omkar273/snipple/pull/226) | `L3-04-text-parsing-port-of-message` |
| L3-05a | Message handler: linking, strangers, groups, `/find`, help | [#103](https://github.com/omkar273/snipple/issues/103) | [#337](https://github.com/omkar273/snipple/pull/337) | `L3-05a-handler-linking-find-help` |
| L3-05b | Message handler: saves, notes, panic recovery | [#104](https://github.com/omkar273/snipple/issues/104) | [#348](https://github.com/omkar273/snipple/pull/348) | `L3-05b-handler-saves-and-notes` |
| L3-06 | `/remind <days>` | [#105](https://github.com/omkar273/snipple/issues/105) | [#353](https://github.com/omkar273/snipple/pull/353) | `L3-06-remind-days` |
| L3-07a | Long-poller (`app.Background`) and end-to-end bot tests | [#106](https://github.com/omkar273/snipple/issues/106) | [#354](https://github.com/omkar273/snipple/pull/354) | `L3-07a-long-poller-and-bot-tests` |
| L3-07b | Poller backoff on 409 Conflict | [#107](https://github.com/omkar273/snipple/issues/107) | [#356](https://github.com/omkar273/snipple/pull/356) | `L3-07b-poll-conflict-backoff` |
| L3-08 | `telegram_item_ready` worker ('ready' reply with related saves) | [#108](https://github.com/omkar273/snipple/issues/108) | [#343](https://github.com/omkar273/snipple/pull/343) | `L3-08-telegram-item-ready-worker-ready` |
| L3-09 | `ops_alerts` periodic job | [#109](https://github.com/omkar273/snipple/issues/109) | [#245](https://github.com/omkar273/snipple/pull/245) | `L3-09-ops-alerts-periodic-job` |
| L3-10 | Lane done check and the C-07 cutover runbook | [#110](https://github.com/omkar273/snipple/issues/110) | [#366](https://github.com/omkar273/snipple/pull/366) | `L3-10-lane-done-check-and-the` |
| L4A-01 | Project skeleton and build | [#111](https://github.com/omkar273/snipple/issues/111) | [#252](https://github.com/omkar273/snipple/pull/252) | `L4A-01-project-skeleton-and-build` |
| L4A-02 | ApiClient and contract models | [#112](https://github.com/omkar273/snipple/issues/112) | [#256](https://github.com/omkar273/snipple/pull/256) | `L4A-02-apiclient-and-contract-models` |
| L4A-03 | Server URL, Supabase connection, sign-in | [#113](https://github.com/omkar273/snipple/issues/113) | [#259](https://github.com/omkar273/snipple/pull/259) | `L4A-03-server-url-supabase-connection-sign` |
| L4A-04a | Share sheet: save and first run (F03) | [#114](https://github.com/omkar273/snipple/issues/114) | [#378](https://github.com/omkar273/snipple/pull/378) | `L4A-04a-share-sheet-save` |
| L4A-04b | Offline share queue (D48) | [#115](https://github.com/omkar273/snipple/issues/115) | [#386](https://github.com/omkar273/snipple/pull/386) | `L4A-04b-offline-share-queue` |
| L4A-04c | \"Why I saved this\" chips (D48) | [#116](https://github.com/omkar273/snipple/issues/116) | [#391](https://github.com/omkar273/snipple/pull/391) | `L4A-04c-why-saved-chips` |
| L4A-05 | S2 spike: what each app's share intent delivers | [#118](https://github.com/omkar273/snipple/issues/118) | [#365](https://github.com/omkar273/snipple/pull/365) | `L4A-05-s2-spike-what-each-app` |
| L4A-06a | Library: browse, filters, \"transcribe these\ | [#119](https://github.com/omkar273/snipple/issues/119) | [#272](https://github.com/omkar273/snipple/pull/272) | `L4A-06a-library-browse-filters-transcribe` |
| L4A-06b | Find: search-first home and search modes | [#120](https://github.com/omkar273/snipple/issues/120) | [#286](https://github.com/omkar273/snipple/pull/286) | `L4A-06b-find-search-home` |
| L4A-07 | Item view | [#121](https://github.com/omkar273/snipple/issues/121) | [#296](https://github.com/omkar273/snipple/pull/296) | `L4A-07-item-view` |
| L4A-08 | Ask | [#122](https://github.com/omkar273/snipple/issues/122) | [#298](https://github.com/omkar273/snipple/pull/298) | `L4A-08-ask` |
| L4A-09 | Collections and public links | [#123](https://github.com/omkar273/snipple/issues/123) | [#312](https://github.com/omkar273/snipple/pull/312) | `L4A-09-collections-and-public-links` |
| L4A-10 | Reminders and digest | [#124](https://github.com/omkar273/snipple/issues/124) | [#324](https://github.com/omkar273/snipple/pull/324) | `L4A-10-reminders-and-digest` |
| L4A-11 | Push: channels, registration, deep links | [#125](https://github.com/omkar273/snipple/issues/125) | [#364](https://github.com/omkar273/snipple/pull/364) | `L4A-11-push-channels-registration-deep-links` |
| L4A-12 | Import upload | [#126](https://github.com/omkar273/snipple/issues/126) | [#374](https://github.com/omkar273/snipple/pull/374) | `L4A-12-import-upload` |
| L4A-13a | You: account, usage, digest, notifications | [#127](https://github.com/omkar273/snipple/issues/127) | [#383](https://github.com/omkar273/snipple/pull/383) | `L4A-13a-you-account-usage-digest-notifications` |
| L4A-13b | You: Telegram, billing, export, account deletion | [#128](https://github.com/omkar273/snipple/issues/128) | [#390](https://github.com/omkar273/snipple/pull/390) | `L4A-13b-telegram-billing-export-account-deletion` |
| L4A-14 | PostHog analytics, errors and the 'Share usage data' switch | [#129](https://github.com/omkar273/snipple/issues/129) | [#394](https://github.com/omkar273/snipple/pull/394) | `L4A-14-posthog-analytics-errors-and-the` |
| L4B-02 | Web skeleton and static build | [#134](https://github.com/omkar273/snipple/issues/134) | [#250](https://github.com/omkar273/snipple/pull/250) | `L4B-02-web-skeleton-and-static-build` |
| L4B-03 | Runtime: config, Supabase and API clients | [#135](https://github.com/omkar273/snipple/issues/135) | [#254](https://github.com/omkar273/snipple/pull/254) | `L4B-03-runtime-config-supabase-and-api` |
| L4B-04 | Sign-in, auth callback, session guard, sign-out | [#136](https://github.com/omkar273/snipple/issues/136) | [#261](https://github.com/omkar273/snipple/pull/261) | `L4B-04-sign-in-auth-callback-session` |
| L4B-05a | Search result row | [#137](https://github.com/omkar273/snipple/issues/137) | [#275](https://github.com/omkar273/snipple/pull/275) | `L4B-05a-search-result-row` |
| L4B-05b | Search page, URL state and filters | [#138](https://github.com/omkar273/snipple/issues/138) | [#285](https://github.com/omkar273/snipple/pull/285) | `L4B-05b-search-page-and-filters` |
| L4B-06 | Item detail (minimal) | [#139](https://github.com/omkar273/snipple/issues/139) | [#284](https://github.com/omkar273/snipple/pull/284) | `L4B-06-item-detail-minimal` |
| L4B-07 | Import upload with progress | [#140](https://github.com/omkar273/snipple/issues/140) | [#295](https://github.com/omkar273/snipple/pull/295) | `L4B-07-import-upload-with-progress` |
| L4B-08 | Settings: timezone, digest, Telegram, usage | [#141](https://github.com/omkar273/snipple/issues/141) | [#299](https://github.com/omkar273/snipple/pull/299) | `L4B-08-settings-timezone-digest-telegram-usage` |
| L4B-09 | Export and billing | [#142](https://github.com/omkar273/snipple/issues/142) | [#305](https://github.com/omkar273/snipple/pull/305) | `L4B-09-export-and-billing` |
| L4B-10 | Public pages: `/privacy` and `/delete-account` | [#143](https://github.com/omkar273/snipple/issues/143) | [#347](https://github.com/omkar273/snipple/pull/347) | `L4B-10-public-pages-privacy-and-delete` |
| L4B-11 | MCP OAuth consent page | [#144](https://github.com/omkar273/snipple/issues/144) | [#264](https://github.com/omkar273/snipple/pull/264) | `L4B-11-mcp-oauth-consent-page` |
| L4B-14 | PostHog: page views, taps, errors, 'Share usage data' | [#147](https://github.com/omkar273/snipple/issues/147) | [#355](https://github.com/omkar273/snipple/pull/355) | `L4B-14-posthog-page-views-taps-errors` |
| L4B-15 | Signed-out landing page at the web root | [#148](https://github.com/omkar273/snipple/issues/148) | [#318](https://github.com/omkar273/snipple/pull/318) | `L4B-15-signed-out-landing-page-at` |
| L4B-16 | Marketing site (apps/site) on Cloudflare Pages | [#190](https://github.com/omkar273/snipple/issues/190) | [#251](https://github.com/omkar273/snipple/pull/251) | `L4B-16-marketing-site-apps-site` |
| L4B-17 | CDN hosting for apps/web (CORS, API origin, DNS, deploy) | [#192](https://github.com/omkar273/snipple/issues/192) | [#270](https://github.com/omkar273/snipple/pull/270) | `L4B-17-edge-worker-one-host-for-site-and-web` |
| L4C-01 | Clean-up mode | [#149](https://github.com/omkar273/snipple/issues/149) | [#367](https://github.com/omkar273/snipple/pull/367) | `L4C-01-clean-up-mode` |
| L4C-02 | Folder outcomes (shopping list, map) | [#150](https://github.com/omkar273/snipple/issues/150) | [#346](https://github.com/omkar273/snipple/pull/346) | `L4C-02-folder-outcomes-shopping-list-map` |
| L4C-04 | Appearance: themes (D50) | [#152](https://github.com/omkar273/snipple/issues/152) | [#389](https://github.com/omkar273/snipple/pull/389) | `L4C-04-appearance-themes-d50` |
| L5-01 | Scaffold, manifest and builds | [#153](https://github.com/omkar273/snipple/issues/153) | [#262](https://github.com/omkar273/snipple/pull/262) | `L5-01-scaffold-manifest-and-builds` |
| L5-02 | S2 spike: what an MV3 extension can capture | [#154](https://github.com/omkar273/snipple/issues/154) | [#368](https://github.com/omkar273/snipple/pull/368) | `L5-02-s2-spike-what-an-mv3` |
| L5-03a | Server connection | [#155](https://github.com/omkar273/snipple/issues/155) | [#283](https://github.com/omkar273/snipple/pull/283) | `L5-03a-server-connection` |
| L5-03b | Google sign-in and background messages | [#156](https://github.com/omkar273/snipple/issues/156) | [#304](https://github.com/omkar273/snipple/pull/304) | `L5-03b-google-sign-in-and-background` |
| L5-04a | Extract core, limits and web pages | [#157](https://github.com/omkar273/snipple/issues/157) | [#319](https://github.com/omkar273/snipple/pull/319) | `L5-04a-extract-core-limits-web` |
| L5-04b | Instagram, TikTok and YouTube extractors | [#158](https://github.com/omkar273/snipple/issues/158) | [#376](https://github.com/omkar273/snipple/pull/376) | `L5-04b-instagram-tiktok-youtube-extractors` |
| L5-04c | LinkedIn, X and Reddit extractors | [#159](https://github.com/omkar273/snipple/issues/159) | [#375](https://github.com/omkar273/snipple/pull/375) | `L5-04c-linkedin-x-reddit-extractors` |
| L5-05a | Save plan, audio rule and error codes | [#160](https://github.com/omkar273/snipple/issues/160) | [#372](https://github.com/omkar273/snipple/pull/372) | `L5-05a-save-plan-audio-rule-and` |
| L5-05b | Save flow, badge and message handlers | [#161](https://github.com/omkar273/snipple/issues/161) | [#380](https://github.com/omkar273/snipple/pull/380) | `L5-05b-save-flow-badge-and-handlers` |
| L5-06 | Popup | [#162](https://github.com/omkar273/snipple/issues/162) | [#385](https://github.com/omkar273/snipple/pull/385) | `L5-06-popup` |
| L5-07 | Context menu 'Save link to Snipple' | [#163](https://github.com/omkar273/snipple/issues/163) | [#384](https://github.com/omkar273/snipple/pull/384) | `L5-07-context-menu-save-link-to` |
| L5-09 | Store package | [#164](https://github.com/omkar273/snipple/issues/164) | [#388](https://github.com/omkar273/snipple/pull/388) | `L5-09-store-package` |
| L5-11 | `packages/ui` components (moved from Lane 4b as L4B-01, D49) | [#166](https://github.com/omkar273/snipple/issues/166) | [#249](https://github.com/omkar273/snipple/pull/249) | `L5-11-packages-ui-components-moved-from` |
| L6-01 | Lane 6 migration (digest scheduling, device claim) | [#167](https://github.com/omkar273/snipple/issues/167) | [#301](https://github.com/omkar273/snipple/pull/301) | `L6-01-lane-6-migration-digest-scheduling` |
| L6-02a | Collections CRUD and items | [#168](https://github.com/omkar273/snipple/issues/168) | [#294](https://github.com/omkar273/snipple/pull/294) | `L6-02a-collections-crud-and-items` |
| L6-02b | Folder outcomes (shopping list, map) | [#169](https://github.com/omkar273/snipple/issues/169) | [#315](https://github.com/omkar273/snipple/pull/315) | `L6-02b-folder-outcomes` |
| L6-03 | Publish, unpublish, public page `/c/{slug}` | [#170](https://github.com/omkar273/snipple/issues/170) | [#306](https://github.com/omkar273/snipple/pull/306) | `L6-03-publish-unpublish-public-page-c` |
| L6-04 | Ask | [#171](https://github.com/omkar273/snipple/issues/171) | [#267](https://github.com/omkar273/snipple/pull/267) | `L6-04-ask` |
| L6-05 | `pkg/mcpgw` block (OAuth-protected MCP server) | [#172](https://github.com/omkar273/snipple/issues/172) | [#238](https://github.com/omkar273/snipple/pull/238) | `L6-05-pkg-mcpgw-block-oauth-protected` |
| L6-06 | `internal/service/mcp`: Snipple tools on the gateway | [#173](https://github.com/omkar273/snipple/issues/173) | [#276](https://github.com/omkar273/snipple/pull/276) | `L6-06-internal-mcp-snipple-tools-on` |
| L6-07 | `pkg/notifications/fcm` block | [#174](https://github.com/omkar273/snipple/issues/174) | [#228](https://github.com/omkar273/snipple/pull/228) | `L6-07-pkg-notify-fcm-block` |
| L6-08a | Devices and reminder endpoints | [#175](https://github.com/omkar273/snipple/issues/175) | [#310](https://github.com/omkar273/snipple/pull/310) | `L6-08a-devices-and-reminder-endpoints` |
| L6-08b | Push helper and reminder worker | [#176](https://github.com/omkar273/snipple/issues/176) | [#341](https://github.com/omkar273/snipple/pull/341) | `L6-08b-push-helper-and-reminder-worker` |
| L6-09a | Digest item picking | [#177](https://github.com/omkar273/snipple/issues/177) | [#338](https://github.com/omkar273/snipple/pull/338) | `L6-09a-digest-item-picking` |
| L6-09b | Digest tick and send | [#178](https://github.com/omkar273/snipple/issues/178) | [#350](https://github.com/omkar273/snipple/pull/350) | `L6-09b-digest-tick-and-send` |
| L6-09c | Latest digest and opened | [#179](https://github.com/omkar273/snipple/issues/179) | [#342](https://github.com/omkar273/snipple/pull/342) | `L6-09c-latest-digest-and-opened` |
| L6-11 | Lane done check | [#181](https://github.com/omkar273/snipple/issues/181) | [#363](https://github.com/omkar273/snipple/pull/363) | `L6-11-lane-done-check` |
| L7-01 | Migration and SQL | [#182](https://github.com/omkar273/snipple/issues/182) | [#282](https://github.com/omkar273/snipple/pull/282) | `L7-01-migration-and-sql` |
| L7-02a | `pkg/payments` types and webhook verification | [#183](https://github.com/omkar273/snipple/issues/183) | [#248](https://github.com/omkar273/snipple/pull/248) | `L7-02a-payments-types-webhook-verify` |
| L7-02b | `pkg/payments` Dodo API calls, fake server and module | [#184](https://github.com/omkar273/snipple/issues/184) | [#253](https://github.com/omkar273/snipple/pull/253) | `L7-02b-payments-dodo-api-calls` |
| L7-03 | Domain service and plan decision | [#185](https://github.com/omkar273/snipple/issues/185) | [#297](https://github.com/omkar273/snipple/pull/297) | `L7-03-domain-service-and-plan-decision` |
| L7-04 | Checkout and portal | [#186](https://github.com/omkar273/snipple/issues/186) | [#308](https://github.com/omkar273/snipple/pull/308) | `L7-04-checkout-and-portal` |
| L7-05a | Webhook handler and `applySubscription` | [#187](https://github.com/omkar273/snipple/issues/187) | [#323](https://github.com/omkar273/snipple/pull/323) | `L7-05a-webhook-handler-and-apply` |
| L7-05b | Webhook ordering, failures and deploy gate | [#188](https://github.com/omkar273/snipple/issues/188) | [#332](https://github.com/omkar273/snipple/pull/332) | `L7-05b-webhook-ordering-failures-gate` |
| L7-06 | `requeue_over_quota` worker | [#189](https://github.com/omkar273/snipple/issues/189) | [#326](https://github.com/omkar273/snipple/pull/326) | `L7-06-requeue-over-quota-worker` |
| L7-07 | `monthly_quota_reset` and lapsed-plan sync | [#191](https://github.com/omkar273/snipple/issues/191) | [#330](https://github.com/omkar273/snipple/pull/330) | `L7-07-monthly-quota-reset-and-lapsed` |
| L7-08 | `CancelSubscription` (account deletion) | [#193](https://github.com/omkar273/snipple/issues/193) | [#322](https://github.com/omkar273/snipple/pull/322) | `L7-08-cancelsubscription-account-deletion` |
| L7-09 | Lane done check | [#195](https://github.com/omkar273/snipple/issues/195) | [#360](https://github.com/omkar273/snipple/pull/360) | `L7-09-lane-done-check` |
| L7-10 | Account (was L1-11) (getConfig, getMe, updateMe, deleteMe, assetlinks.json) | [#196](https://github.com/omkar273/snipple/issues/196) | [#266](https://github.com/omkar273/snipple/pull/266) | `L7-10-account-was-l1-11-getconfig` |
| L7-11 | Export (was L1-12) (JSON and CSV) | [#197](https://github.com/omkar273/snipple/issues/197) | [#300](https://github.com/omkar273/snipple/pull/300) | `L7-11-export-was-l1-12-json` |
| L7-12 | Adapters' `MetadataSource` (was L2-09) | [#198](https://github.com/omkar273/snipple/issues/198) | [#320](https://github.com/omkar273/snipple/pull/320) | `L7-12-adapters-metadatasource-was-l2-09` |
