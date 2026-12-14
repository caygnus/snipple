# Tickets

Each open ticket has its own folder: `spec.md` says what and why, `plan.md` gives the build steps and proposed tests. A ticket is done when its GitHub issue is closed, and its folder is then removed; this board lists what is left. Edit the specs, not this table.

**Picking a ticket:** run `bun tooling/tickets/claim.ts`, read the ticket's `spec.md`, then check every ticket in "Waits for" is merged into `main`. Write tests only when the human asks (AGENTS.md, Rules), and finish when the spec's "Done when" passes. Lane rules (global constraints) live in the lane overview the spec links to; `docs/architecture.md` wins any disagreement.

29 tickets, 38 h left. Lanes are suggested owners, not walls.

## Lane 1: server core (1 h)

Overview: [docs/plans/lane-1-server-core.md](../plans/lane-1-server-core.md)

| Ticket | Title | Size | Waits for |
|---|---|---|---|
| [L1-10](L1-10-rerank/spec.md) | Rerank | 1 h | C-02 |

## Lane 4a: Android (3.75 h)

Overview: [docs/plans/lane-4a-android.md](../plans/lane-4a-android.md)

| Ticket | Title | Size | Waits for |
|---|---|---|---|
| [L4A-04c](L4A-04c-why-saved-chips/spec.md) | "Why I saved this" chips (D48) | 0.5 h | nothing |
| [L4A-14](L4A-14-posthog-analytics-errors-and-the/spec.md) | PostHog analytics, errors and the 'Share usage data' switch | 0.75 h | L4A-13b |
| [L4A-15](L4A-15-signing-and-the-android-release/spec.md) | Signing and the `android-release` workflow | 1 h | nothing |
| [L4A-16](L4A-16-day-2-checkpoint-verification-against/spec.md) | Day-2 checkpoint verification against staging | 0.75 h | C-01, L4A-04c, L4A-14, L4A-13b |
| [L4A-17](L4A-17-lane-done-check/spec.md) | Lane done check | 0.75 h | L4A-15, L4A-16, L4C-03 |

## Lane 4c: Android features (3.75 h)

Overview: [docs/plans/lane-4c-android-features.md](../plans/lane-4c-android-features.md)

| Ticket | Title | Size | Waits for |
|---|---|---|---|
| [L4A-13b](L4A-13b-telegram-billing-export-account-deletion/spec.md) | You: Telegram, billing, export, account deletion | 1.25 h | nothing |
| [L4C-03](L4C-03-lane-done-check/spec.md) | Lane done check | 0.75 h | C-01, L4A-13b, L4C-04 |
| [L4C-04](L4C-04-appearance-themes-d50/spec.md) | Appearance: themes (D50) | 1.75 h | nothing |

## Lane 4b: web app (2.75 h)

Overview: [docs/plans/lane-4b-web.md](../plans/lane-4b-web.md)

| Ticket | Title | Size | Waits for |
|---|---|---|---|
| [L4B-12](L4B-12-api-tokens-page-only-if/spec.md) | API tokens page (only if S1 is no-go) | 1 h | L6-10 |
| [L4B-13](L4B-13-lane-done-check/spec.md) | Lane done check | 1.75 h | C-01, L4B-12 |

## Lane 5: extension and shared UI (3.75 h)

Overview: [docs/plans/lane-5-extension.md](../plans/lane-5-extension.md)

| Ticket | Title | Size | Waits for |
|---|---|---|---|
| [L5-09](L5-09-store-package/spec.md) | Store package | 1.75 h | nothing |
| [L5-10](L5-10-lane-done-check/spec.md) | Lane done check | 2 h | L5-09, C-01 |

## Lane 6: find and resurface (2.5 h)

Overview: [docs/plans/lane-6-find-resurface.md](../plans/lane-6-find-resurface.md)

| Ticket | Title | Size | Waits for |
|---|---|---|---|
| [L6-10](L6-10-conditional-only-if-s1-results/spec.md) | (conditional, only if `s1-results.md` says OAuth no-go): per-user API tokens for MCP | 2.5 h | nothing |

## Phase C: integrate and ship (20.5 h)

Overview: [docs/plans/phase-c-integrate-ship.md](../plans/phase-c-integrate-ship.md)

| Ticket | Title | Size | Waits for |
|---|---|---|---|
| [C-01](C-01-day-1-checkpoint-merge-and/spec.md) | Day-1 checkpoint merge, first VPS setup and staging deploy | 2.5 h | nothing |
| [C-02](C-02-final-merge-and-every-gate/spec.md) | Final merge and every gate test | 2 h | C-01, L4A-17, L4B-13, L5-10 |
| [C-03](C-03-end-to-end-paths-on/spec.md) | End-to-end paths on the deployed instance | 2.5 h | C-04a |
| [C-04a](C-04a-deploy-job-and-production-settings/spec.md) | Staging and production deploy pipeline, and production settings | 1.5 h | C-02, C-04d |
| [C-04b](C-04b-zero-error-deploy-under-load/spec.md) | Zero-error deploy under load | 0.75 h | C-04a |
| [C-04c](C-04c-monitoring-river-dashboard-and-backups/spec.md) | Monitoring, River dashboard and backups | 1.25 h | C-04a |
| [C-04d](C-04d-build-sign-and-publish-images/spec.md) | Build, sign and publish images | 1 h | C-02 |
| [C-05](C-05-self-host-check/spec.md) | Self-host check | 1.5 h | C-04a, C-04c |
| [C-06b](C-06b-benchmark-runner-and-results/spec.md) | Benchmark runner and results | 2.5 h | C-04a, L1-10 |
| [C-07](C-07-telegram-cutover-and-legacy-move/spec.md) | Telegram cutover and legacy move | 0.75 h | C-04a |
| [C-08a](C-08a-privacy-policy-page/spec.md) | Privacy policy page | 0.5 h | C-04a |
| [C-08b](C-08b-google-play-closed-test/spec.md) | Google Play closed test | 2 h | C-08a |
| [C-08c](C-08c-chrome-firefox-submissions/spec.md) | Chrome and Firefox submissions | 0.5 h | C-08a |
| [C-08d](C-08d-dodo-live/spec.md) | Dodo live | 0.75 h | C-03 |
| [C-09](C-09-go-live/spec.md) | Go-live | 0.5 h | C-03, C-04b, C-04c, C-05, C-06b, C-07 |

## Split tickets

Older docs may name these IDs; each became the parts listed.

- C-04 → C-04a, C-04b, C-04c; C-04a → C-04d (build) and C-04a (staging and production pipeline), decision 62
- C-06 → C-06b
- C-08 → C-08a, C-08b, C-08c, C-08d
- L4A-04 → L4A-04c
- L4A-13 → L4A-13b

## Conventions that supersede older ticket wording

Where a ticket or lane plan still reads differently, these win (architecture decisions 54 to 57 and AGENTS.md):

- **Layout:** services in `internal/service/<feature>`, models and repository interfaces in `internal/domain/<feature>/model.go`, repositories in `internal/repository/postgres/<feature>/` with `queries.sql` and `dbgen` beside them, handlers in `internal/api/v1/<feature>`, request and response types in `internal/api/dto`; `Handlers`, `Merge`, `Register` and the `<Op>Op()` functions live in `internal/api`.
- **Ids:** `<prefix>_<ULID>` text from `types.GenerateUIDWithPrefix` only; id columns are `text` with no default; only `users.id` and `devices.id` stay `uuid`.
- **Errors:** `internal/errors` (`ierr`) holds every code; services and repositories return `*ierr.Error`; handlers return it; one middleware renders it. A lane adds a code to the registry, never its own.
- **Wiring:** no `Module()` per lane and no fx groups. A lane adds its constructor to `app.ServiceModule` and its handlers, routes, workers, periodic jobs and background services to `provideHandlers`, `provideRoutes`, `provideWorkers`, `providePeriodic` and `provideBackground` in `internal/app/services.go`. Blocks under `pkg/` keep a `Module()` function.
- **Tests:** a ticket's test list is a proposal, written only when the human asks and justified in the PR. A service test runs the real service over `testutil.Stores`; SQL and RLS behaviour runs on `testdb`; no tests for DTOs, static schema, defaults, tags or constants.
- **Go style:** no comments (a why goes in the commit, PR or docs; a known limit goes in the PR); no `any` as a type; money and exact values are `decimal.Decimal`; prefer `samber/lo` to hand-written loops.
- **Names:** `pkg/notifications` (`notifications.Sender`, `notifications/fcm`, `notifications/telegram`); `domain/ports` returns `items.Card`; `auth.NewVerifier` takes a `domain/auth` Repository and `Forget` is a method on the Verifier.
