# Lane 6: Find+ and resurfacing Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Ask your saves with citations, read-only search over MCP for Claude and ChatGPT, the weekly digest and reminders over FCM push and Telegram, and public folders at `/c/<slug>`.

**Architecture:** Two generic blocks (decision 33), each with its own `fx.Module`, README and database-free tests: `pkg/mcpgw`, an OAuth-protected MCP server over `pkg/authjwt`; and `pkg/notifications/fcm`, a `notifications.Sender` for FCM HTTP v1. Five domain packages under `server/internal/service/` each supply an `fx.Module`: `ask` and `collections` supply `api.Handlers`; `resurface` supplies handlers, three River workers and the hourly periodic job, and builds the push payload; `mcp` implements `mcpgw.Tools` and mounts the gateway; `public` supplies a raw route. Product events go through `(*analytics.Client).Track`, with the client passed into each constructor that emits one, and deletes archive rows (decision 37). Search, AI and quota come only through `ports.Searcher`, `ports.AI` and `ports.Quota`, and Telegram through `ports.TelegramSender`. Cross-user work goes only through two SECURITY DEFINER functions in block 00600 (three if S1 is no-go) and the view `app.public_collection_items`.

**Tech Stack:** Go 1.27.5, Huma v2.41.0 (humatest), fx, pgx v5 + sqlc, goose, River v0.51.2 (+ `rivertest`), `github.com/modelcontextprotocol/go-sdk` v1.9.1 (`mcp`), `golang.org/x/oauth2` v0.38.0 (`google`), zap, `internal/analytics` (PostHog), jwx v3 (test token signing only), stdlib `html/template`, `crypto/rand`, `math/rand/v2`, `crypto/sha256`.

**Spec:** `docs/architecture.md` (API server: public pages, MCP endpoint, untrusted content; Search: Ask; Resurfacing; Push notifications; Logging; Blocks and layers; Platform-neutral data layer; decisions 13, 20, 33, 34, 35, 37), `docs/plans/contracts.md` (Block and package ownership; Push payload; Migration-number blocks; the SECURITY DEFINER rule), `internal/analytics`, the contract in `api/openapi.yaml` (schemas and operations, raw routes), migrations `00004`, `00006`, `00009`, `internal/auth` and `pkg/authjwt`, `internal/domain/{jobs,ports}` and the fx groups in `internal/app`, `docs/roadmap.md` Lane 6, `docs/product.md` §4 public folders.

## Global Constraints

- Migrations only in `server/internal/db/migrations/006xx_*.sql`; additive; any new table has RLS, an owner policy and `metadata jsonb not null default '{}'` (decision 44).
- Every user query runs inside `db.WithUser`. Cross-user access goes only through `app.users_due_for_digest`, `app.claim_device`, `app.user_for_api_token` (no-go branch only) and `app.public_collection_items`. Each function is `security definer`, `set search_path = app, pg_temp`, with `revoke execute … from public, anon, authenticated; grant execute … to app_rw`.
- MCP tools: `search_saves` and `get_save` only, both `ReadOnlyHint: true`. No write tools (decision 13).
- Links shown to users (Ask citations, MCP results, digest and reminder messages, public page) come from `items.url` rows, never from model output.
- Ask: hybrid search, top 8, model `cfg.AI.Models.Ask` (`claude-sonnet-5-5`), `Purpose: "ask"`, reserve 1 `asks` before the AI call. Never log the question.
- Push: `POST https://fcm.googleapis.com/v1/projects/<FIREBASE_PROJECT_ID>/messages:send`, scope `https://www.googleapis.com/auth/firebase.messaging`, one message per device, 10 s timeout, channels `digest` and `reminders`, `android.priority` `high`. With `PUSH=off`, Telegram only.
- Public slug: `strings.ToLower(rand.Text())` from `crypto/rand`, which gives 26 characters of `[a-z2-7]` (128 bits). The page is `html/template` with no JS and reads only from `app.public_collection_items`.
- Entity ids are `<prefix>_<ulid>` strings (README D11, decision 55): new tables have a `text` id with no default, and Go code that mints an id uses `types.GenerateUIDWithPrefix(types.Prefix<Kind>)`, never `uuid.New*`. Secrets stay fully random from `crypto/rand`: public slugs and API tokens are never ids. ULIDs carry their creation time and are partly guessable, so every id-based lookup still relies on RLS (Review Focus 1).
- Never log: Ask questions, MCP queries, FCM tokens, API tokens, public slugs, item titles, URLs or text. Log `user_id`, `item_id`, `digest_id`, `reminder_id`, `device_id`, counts and outcomes.
- Blocks: `pkg/mcpgw` imports only the stdlib, go-sdk and `pkg/authjwt`; `pkg/notifications/fcm` imports only the stdlib, `golang.org/x/oauth2` and its own interface package `pkg/notifications`. Neither imports `internal/*` or Snipple types, nor logs (depguard).
- Platforms are free-text slugs `^[a-z0-9][a-z0-9-]{0,39}$` (decision 34). No code in this lane branches on a platform name. `ItemCard.author` is `Author{id?, name?, handle?, url?, avatar_url?}` (README D43); this lane passes on only `{name, handle, url}`.
- Soft delete (decision 37): `deleteCollection`, `removeCollectionItem`, `deleteReminder` and `unregisterDevice` set `record_status = 'archived'`, as does an FCM `gone` outcome. Every read in this lane filters `record_status = 'active'` on `items`, `collections`, `collection_items`, `reminders` and `devices`, which `TestQueriesFilterArchived` (`internal/db`) checks. Each package has tests for archived rows.
- Analytics (decision 35): `an.Track` on the `*analytics.Client` that `ask.New`, `mcp.NewTools`, `resurface.NewHandlers` and the resurface notifier take as a parameter right before `logger` (tests pass `analytics.Nop()`, or `analytics.New` against a fake PostHog server to assert an event), with only the frozen events and props: `ask {result_count, fell_back}`, `mcp_tool_called {tool}`, `digest_sent {item_count, channels}`, `digest_opened {}`, `reminder_set {source}`, `reminder_sent {channel}`. Never content.
- `TestModesResolve` (`cmd/snipple`) stays green after every change to `internal/app/services.go`.
- Item cards: any card this lane builds from item ids (reminders, the latest digest) comes from Lane 1's `items.Cards`.
- Hostile text: the Ask question and the MCP `search_saves` query go through `textclean.Clean` first; NUL-only input → the empty result, never a 500.

## Review Focus

1. **Foreign ids slip past RLS through foreign keys.** FK checks ignore RLS, so without a guard, `collection_items` with B's `item_id` or `collection_id` could be inserted under A's `user_id`. The result would be B's item on A's public page, or A's item on B's page. The same applies to `reminders.item_id`. The composite same-owner foreign keys on `(id, user_id)` reject these rows in the schema. Lane 6 keeps its code guards anyway: inserts go through an RLS-filtered select, and the target row is checked first, which gives a clean 404 or a silent drop instead of a 500 from the FK error. Tests: `TestAddCollectionItemsIsolation` and `TestCreateReminderIsolation`.
2. **Prompt injection through saved text.** A caption tells the model to print a link, or closes the data block. Tests: `TestAskCitesItems` (model URLs and out-of-range citations are dropped), `TestAskItemTextCannotCloseBlock`, and `TestMCPGetSave`.
3. **One bad user row stops everyone's digest.** For example, a timezone name Postgres doesn't know makes `at time zone` raise, and the whole tick fails. Test: `TestUsersDueSkipsBadTimezone`.
4. **A payload bug in our own FCM message deletes every device.** FCM answers `INVALID_ARGUMENT` for a bad message too, not only for a bad token. Test: `TestInvalidMessageIsNotGone`.
5. **Duplicate sends on retry or on a double tick.** The user gets two digests or two Telegram reminders. Tests: `TestWeeklyDigestRetryNoSecondSend` and `TestSendReminderNoopWhenSentOrDeleted`; no test covers a double tick yet.

## Feature coverage

| Feature | Where it lives |
|---|---|
| F11 Ask your saves | `internal/service/ask` |
| F12 Search from Claude/ChatGPT (MCP) | `pkg/mcpgw`, `internal/service/mcp`; L6-10 (only if S1 is no-go) |
| F13 Weekly digest and `/remind` (sending) | `internal/service/resurface`, `pkg/notifications/fcm`, migration 00600 |
| F17 Public folders | `internal/service/collections`, `internal/service/public` |

## What this lane builds on

| Needs | From | In tests |
|---|---|---|
| `contract` types, `Handlers` fields (`Ask`, `ListCollections` … `UnregisterDevice`), `ierr.New` | Shared contract (`api/openapi.yaml`, `internal/api`, `internal/errors`) | — |
| `pkg/authjwt` (`Verifier.Verify` → `Claims` with `ClientID`, `Role`, `Subject`); `auth.UserID`, `auth.WithUserID` for REST | `pkg/authjwt`, `internal/auth` | — |
| `pkg/notifications` (`Sender`, `Recipient`, `Message`, `Outcome`); `mcpgw` and `notifications/fcm` modules listed in api and worker modes | `pkg/notifications`, `internal/app` | — |
| `*analytics.Client` (`Track`, `FlagString`), `analytics.Nop()` | `internal/analytics` | a no-op client (empty `posthog.key`) |
| `items.Cards`; `textclean.Clean` | Lane 1 | — |
| `db.WithUser`, `db.WithSystem`, `testdb.New`, `Env.NewUser`, `Env.Owner` | `internal/db`, `internal/testdb` | — |
| `jobs.DigestTick`, `jobs.WeeklyDigest`, `jobs.SendReminder`; `app.Route`, `app.WorkerReg`, `providePeriodic`; insert-only `*river.Client[pgx.Tx]` in api mode | `internal/domain/jobs`, `internal/app` | — |
| `ports.Searcher.Search` (hybrid mode, filters) | Lane 1 `search` | `portstest.FakeSearcher` returning fixture items inserted with `Env.Owner` |
| `ports.AI.Complete` (refusal → `Refused`, `ErrAIDisabled`, `AIUnavailableError`) | Lane 1 `ai` | `portstest.FakeAI` |
| `ports.Quota.Reserve(…, "asks", 1)` | Lane 1 `quota` | `portstest.FakeQuota` |
| `items.processed_at`, `title`, `summary` written by the pipeline; `users.timezone` / `digest_*` written by `updateMe`; `ServerConfig.mcp_url = PUBLIC_URL + "/mcp"` | Lanes 1 and 7 | fixtures written as owner |
| `ports.TelegramSender.SendToUser`; `/remind` inserts the `reminders` row and enqueues `jobs.SendReminder{ScheduledAt: due_at}` | Lane 3 | `portstest.FakeTelegram`; tests insert reminder rows directly |
| Android: registers the FCM token (`registerDevice`) and unregisters it on sign-out; creates channels `digest` and `reminders`; handles deep links `snipple://item/<id>` and `snipple://digest/<id>`; calls `markDigestOpened`. Web: MCP consent page, plus a tokens page on the no-go branch | Lane 4 | `httptest` FCM server; C-03 on a real phone |
| S1 go/no-go and the client-id claim name (feeds `authjwt.Claims.ClientID`) | S1 results (`docs/research/s1-results.md`, not yet written) | tokens signed in tests with `client_id` |

## Tickets

Each ticket is its own folder under [docs/tickets/](../tickets/README.md): `spec.md` (what and why) and `plan.md` (build steps and proposed tests). The front-matter in each `spec.md` is the source for sizes and dependencies.

| Ticket | Title | Size | Waits for |
|---|---|---|---|
| [L6-10](../tickets/L6-10-conditional-only-if-s1-results/spec.md) | (conditional, only if `s1-results.md` says OAuth no-go): per-user API tokens for MCP | 2.5 h | nothing |

## Contract changes requested

1. **Only on S1 no-go, done by L6-10 itself with the integration owner's review:** add operations `listTokens` GET `/v1/tokens`, `createToken` POST `/v1/tokens` and `revokeToken` DELETE `/v1/tokens/{id}`, with schemas `ApiToken {id, name, created_at, last_used_at?}` and `CreatedApiToken {id, name, token}`; add the three ids to `api.OperationIDs()` (44 operations). Also add one `CrossUser` fixture line for `app.api_tokens` (`internal/db/isolation_test.go`). `db.PhaseATables` stays as it is; Lane 6 tests its own table. Needed so Claude Desktop and Code can authenticate without OAuth.
2. **Folder outcomes (D48), 402 body:** the 402 body of `getFolderOutcome` is `APIError` plus `kinds: ("shopping_list"|"map")[]` and `counts: OutcomeCounts {ingredients: int, recipes: int, places: int}`, from `ierr.New(ierr.CodePaidFeature, message).WithDetails(...)` (status 402, code `paid_feature`, in the `internal/errors` registry) that the error override passes through with its extra fields. `openapi.yaml` does not declare these fields yet.
3. **Open owner decision:** the API-token prefix `sb_` (L6-10) predates the rename; AGENTS.md puts `snipple` in code. Recommended: `snp_`.

`Collection.outcomes` and `FolderOutcome` (the 200 body of `getFolderOutcome`) are in the contract. The push deep links and data keys are pinned in `docs/plans/contracts.md` ("Push payload").

## Decisions (README)

| # | Decision | Where in this plan |
|---|---|---|
| D13 | Search engines may index public folder pages (no `noindex`); the cache headers stay | Public page headers in `internal/service/public`; `TestPublicPageShowsOnlyTitleSummaryNoteAndLink` |
| D19 | A weekly digest is sent only once the user has at least 3 processed saves | `app.users_due_for_digest` (`offset 2`, migration 00600) |
| D20 | An Ask that falls back still counts against the user's monthly asks (no refund) | `internal/service/ask` |
