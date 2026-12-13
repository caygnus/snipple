# Lane 6: Find+ and resurfacing Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Ask your saves with citations, read-only search over MCP for Claude and ChatGPT, the weekly digest and reminders over FCM push and Telegram, and public folders at `/c/<slug>`.

**Architecture:** Two generic blocks (decision 33), each with its own `fx.Module`, README and database-free tests: `pkg/mcpgw`, an OAuth-protected MCP server over `pkg/authjwt`; and `pkg/notifications/fcm`, a `notifications.Sender` for FCM HTTP v1. Five domain packages fill their Phase A modules: `ask` and `collections` supply `api.Handlers`; `resurface` supplies handlers, three River workers and the hourly periodic job, and builds the push payload; `mcp` implements `mcpgw.Tools` and mounts the gateway; `public` supplies a raw route. Product events go through `(*analytics.Client).Track`, with the client passed into each constructor that emits one, and deletes archive rows (decision 37). Search, AI and quota come only through `ports.Searcher`, `ports.AI` and `ports.Quota`, and Telegram through `ports.TelegramSender`. Cross-user work goes only through two SECURITY DEFINER functions in block 00600 (three if S1 is no-go) and the Phase A view `app.public_collection_items`.

**Tech Stack:** Go 1.27.1, Huma v2.41.0 (humatest), fx, pgx v5 + sqlc, goose, River v0.51.2 (+ `rivertest`), `github.com/modelcontextprotocol/go-sdk` v1.9.1 (`mcp`), `golang.org/x/oauth2` v0.38.0 (`google`), zap, `internal/analytics` (PostHog, Phase A), jwx v3 (test token signing only), stdlib `html/template`, `crypto/rand`, `math/rand/v2`, `crypto/sha256`.

**Spec:** `docs/architecture.md` (API server: public pages, MCP endpoint, untrusted content; Search: Ask; Resurfacing; Push notifications; Logging; Blocks and layers; Platform-neutral data layer; decisions 13, 20, 33, 34, 35, 37), `docs/plans/phase-a-foundation.md` (Block and package ownership; Push payload; A-02 `internal/analytics`; A-03 schemas and operations, raw routes; A-04 `00004`, `00006`, `00009`; SECURITY DEFINER rule; A-06; A-07 jobs, ports, groups), `docs/roadmap.md` Lane 6, `docs/product.md` §4 public folders.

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
- Blocks: `pkg/mcpgw` imports only the stdlib, go-sdk and `pkg/authjwt`; `pkg/notifications/fcm` imports only the stdlib, `golang.org/x/oauth2` and its own interface package `pkg/notifications`. Neither imports `internal/*` or Snipple types, nor logs (depguard, A-01).
- Platforms are free-text slugs `^[a-z0-9][a-z0-9-]{0,39}$` (decision 34). No code in this lane branches on a platform name. `ItemCard.author` is `Author{id?, name?, handle?, url?, avatar_url?}` (README D43); this lane passes on only `{name, handle, url}`.
- Soft delete (decision 37): `deleteCollection`, `removeCollectionItem`, `deleteReminder` and `unregisterDevice` set `record_status = 'archived'`, as does an FCM `gone` outcome. Every read in this lane filters `record_status = 'active'` on `items`, `collections`, `collection_items`, `reminders` and `devices`, which A-09's `TestQueriesFilterArchived` checks. Each package has `TestArchived…` tests.
- Analytics (decision 35): `an.Track` on the `*analytics.Client` that `ask.New`, `mcp.NewTools`, `resurface.NewHandlers` and the resurface notifier take as a parameter right before `logger` (tests pass `analytics.Nop()`, or `analytics.New` against a fake PostHog server to assert an event), with only the frozen events and props: `ask {result_count, fell_back}`, `mcp_tool_called {tool}`, `digest_sent {item_count, channels}`, `digest_opened {}`, `reminder_set {source}`, `reminder_sent {channel}`. Never content.
- `TestModesResolve` stays green after every ticket that touches a `internal/app/services.go`. `TestWorkerPeriodicKinds` stays red until every lane merges: no Lane 6 ticket runs it (C-01 and C-02 do).
- Item cards: any card this lane builds from item ids (reminders, the latest digest) comes from Lane 1's `items.Cards` (L1-01).
- Hostile text: the Ask question and the MCP `search_saves` query go through `textclean.Clean` (L1-15) first; NUL-only input → the empty result, never a 500.

## Review Focus

1. **Foreign ids slip past RLS through foreign keys.** FK checks ignore RLS, so without a guard, `collection_items` with B's `item_id` or `collection_id` could be inserted under A's `user_id`. The result would be B's item on A's public page, or A's item on B's page. The same applies to `reminders.item_id`. Phase A's composite same-owner foreign keys on `(id, user_id)` now reject these rows in the schema. Lane 6 keeps its code guards anyway: inserts go through an RLS-filtered select, and the target row is checked first, which gives a clean 404 or a silent drop instead of a 500 from the FK error. Tests: `TestAddCollectionItemsIsolation` and `TestCreateReminderIsolation` (L6-02a, L6-08a).
2. **Prompt injection through saved text.** A caption tells the model to print a link, or closes the data block. Tests: `TestAskStripsModelURLs`, `TestAskDropsOutOfRangeCitations`, `TestAskItemTextCannotCloseBlock` (L6-04), and `TestGetSaveLabelsAndCaps` (L6-06).
3. **One bad user row stops everyone's digest.** For example, a timezone name Postgres doesn't know makes `at time zone` raise, and the whole tick fails. Test: `TestUsersDueSkipsBadTimezone` (L6-01).
4. **A payload bug in our own FCM message deletes every device.** FCM answers `INVALID_ARGUMENT` for a bad message too, not only for a bad token. Test: `TestInvalidMessageIsNotGone` (L6-07).
5. **Duplicate sends on retry or on a double tick.** The user gets two digests or two Telegram reminders. Tests: `TestWeeklyDigestRetryNoSecondTelegram`, `TestDigestTickUniquePerHour` (L6-09b), and `TestSendReminderNoopWhenSentOrDeleted` (L6-08b).

## Feature coverage

| Feature | Tickets |
|---|---|
| F11 Ask your saves | L6-04 |
| F12 Search from Claude/ChatGPT (MCP) | L6-05, L6-06; L6-10 (only if S1 is no-go) |
| F13 Weekly digest and `/remind` (sending) | L6-01, L6-07, L6-08a/b, L6-09a–c |
| F17 Public folders | L6-02a/b, L6-03 |

## What this lane needs from others

| Needs | From | Until then |
|---|---|---|
| `contract` types, `Handlers` fields (`Ask`, `ListCollections` … `UnregisterDevice`), `ierr.New` | Phase A A-03 | (frozen at A-GATE) |
| `pkg/authjwt` (`Verifier.Verify` → `Claims` with `ClientID`, `Role`, `Subject`); `auth.UserID`, `auth.WithUserID` for REST | Phase A A-06 | (frozen) |
| `pkg/notifications` (`Sender`, `Recipient`, `Message`, `Outcome`); `mcpgw` and `notifications/fcm` skeleton modules listed in api and worker modes | Phase A A-07 | (frozen) |
| `*analytics.Client` (`Track`, `FlagString`), `analytics.Nop()` | Phase A A-02 | a no-op client (empty `posthog.key`) |
| `items.Cards` (L1-01); `textclean.Clean` (L1-15) | Lane 1 | none: L6-08a waits for L1-01, L6-04 and L6-06 wait for L1-15 |
| `db.WithUser`, `db.WithSystem`, `testdb.New`, `Env.NewUser`, `Env.Owner` | Phase A A-05 | (frozen) |
| `jobs.DigestTick`, `jobs.WeeklyDigest`, `jobs.SendReminder`; `app.Route`, `app.WorkerReg`, `providePeriodic`; insert-only `*river.Client[pgx.Tx]` in api mode | Phase A A-07 | (frozen) |
| `ports.Searcher.Search` (hybrid mode, filters) | Lane 1 `search` | `portstest.FakeSearcher` returning fixture items inserted with `Env.Owner` |
| `ports.AI.Complete` (refusal → `Refused`, `ErrAIDisabled`, `AIUnavailableError`) | Lane 1 `ai` | `portstest.FakeAI` |
| `ports.Quota.Reserve(…, "asks", 1)` | Lane 1 `quota` | `portstest.FakeQuota` |
| `items.processed_at`, `title`, `summary` written by the pipeline; `users.timezone` / `digest_*` written by `updateMe`; `ServerConfig.mcp_url = PUBLIC_URL + "/mcp"` | Lane 1 | fixtures written as owner |
| `ports.TelegramSender.SendToUser`; `/remind` inserts the `reminders` row and enqueues `jobs.SendReminder{ScheduledAt: due_at}` | Lane 3 | `portstest.FakeTelegram`; tests insert reminder rows directly |
| Android: registers the FCM token (`registerDevice`) and unregisters it on sign-out; creates channels `digest` and `reminders`; handles deep links `snipple://item/<id>` and `snipple://digest/<id>`; calls `markDigestOpened`. Web: MCP consent page, plus a tokens page on the no-go branch | Lane 4 | `httptest` FCM server; C-03 on a real phone |
| S1 go/no-go and the client-id claim name (feeds `authjwt.Claims.ClientID`) | A-12 (`docs/research/s1-results.md`, not yet written) | tokens signed in tests with `client_id` |

## Ticket graph

```mermaid
graph LR
  G[A-GATE] --> L01[L6-01 migration: definer functions]
  G --> L02[L6-02a/b collections CRUD]
  L02 --> L03[L6-03 publish + /c/slug]
  L703[L7-03 billing.IsPaid] --> L02
  G --> L04[L6-04 Ask]
  G --> L05[L6-05 pkg/mcpgw]
  L05 --> L06[L6-06 internal/service/mcp tools]
  G --> L07[L6-07 pkg/notifications/fcm]
  L01 --> L08a[L6-08a device + reminder endpoints]
  L08a --> L08b[L6-08b push helper + reminder worker]
  L07 --> L08b
  L08a --> L09[L6-09a–c digest]
  L08b --> L09
  L06 -. S1 no-go .-> L10[L6-10 API tokens]
  L01 --> L10
  L03 & L04 & L06 & L09 --> L11[L6-11 lane done check]
  L10 -.-> L11
```

| Track | Tickets in order | Hours |
|---|---|---|
| A (blocks + resurfacing) | L6-05 → L6-01 → L6-07 → L6-08a → L6-08b → L6-09a–c → (L6-10 if no-go) | 10.5 (+2.5) |
| B (find + share) | L6-02a/b (L6-02b after L7-03) → L6-03 → L6-04 → L6-06 (after L6-05) | 10.25 |
| Both | L6-11 | 1 |

Total: 21.75 h (with L6-11), or 24.25 h with L6-10. L6-05 runs first on track A so track B finds the gateway ready when it reaches L6-06.

## Tickets

Each ticket is its own folder under [docs/tickets/](../tickets/README.md): `spec.md` (what and why) and `plan.md` (build steps and proposed tests). The front-matter in each `spec.md` is the source for sizes and dependencies; IDs in the graph above that end in a letter range (for example `L1-08a–c`) were split.

| Ticket | Title | Size | Waits for |
|---|---|---|---|
| [L6-01](../tickets/L6-01-lane-6-migration-digest-scheduling/spec.md) | Lane 6 migration (digest scheduling, device claim) | 1.0 h | A-GATE |
| [L6-02a](../tickets/L6-02a-collections-crud-and-items/spec.md) | Collections CRUD and items | 2.25 h | A-GATE |
| [L6-02b](../tickets/L6-02b-folder-outcomes/spec.md) | Folder outcomes (shopping list, map) | 1.25 h | L6-02a, L7-03 |
| [L6-03](../tickets/L6-03-publish-unpublish-public-page-c/spec.md) | Publish, unpublish, public page `/c/{slug}` | 2.0 h | L6-02a |
| [L6-04](../tickets/L6-04-ask/spec.md) | Ask | 2.5 h | A-GATE, L1-15 |
| [L6-05](../tickets/L6-05-pkg-mcpgw-block-oauth-protected/spec.md) | `pkg/mcpgw` block (OAuth-protected MCP server) | 2.0 h | A-GATE |
| [L6-06](../tickets/L6-06-internal-mcp-snipple-tools-on/spec.md) | `internal/service/mcp`: Snipple tools on the gateway | 2.25 h | L6-05, L1-15 |
| [L6-07](../tickets/L6-07-pkg-notify-fcm-block/spec.md) | `pkg/notifications/fcm` block | 1.5 h | A-GATE |
| [L6-08a](../tickets/L6-08a-devices-and-reminder-endpoints/spec.md) | Devices and reminder endpoints | 1.25 h | L6-01, L1-01 |
| [L6-08b](../tickets/L6-08b-push-helper-and-reminder-worker/spec.md) | Push helper and reminder worker | 1.5 h | L6-08a, L6-07 |
| [L6-09a](../tickets/L6-09a-digest-item-picking/spec.md) | Digest item picking | 1.0 h | L6-08a |
| [L6-09b](../tickets/L6-09b-digest-tick-and-send/spec.md) | Digest tick and send | 1.75 h | L6-09a, L6-08b |
| [L6-09c](../tickets/L6-09c-latest-digest-and-opened/spec.md) | Latest digest and opened | 0.5 h | L6-08a |
| [L6-10](../tickets/L6-10-conditional-only-if-s1-results/spec.md) | (conditional, only if `s1-results.md` says OAuth no-go): per-user API tokens for MCP | 2.5 h | L6-01, L6-06 |
| [L6-11](../tickets/L6-11-lane-done-check/spec.md) | Lane done check | 1.0 h | L6-02b, L6-03, L6-04, L6-06, L6-09b, L6-09c |

## Contract changes requested

1. **Only on S1 no-go, done by L6-10 itself with the integration owner's review:** add operations `listTokens` GET `/v1/tokens`, `createToken` POST `/v1/tokens` and `revokeToken` DELETE `/v1/tokens/{id}` (already pre-named in A-03), with schemas `ApiToken {id, name, created_at, last_used_at?}` and `CreatedApiToken {id, name, token}`; add the three ids to `api.OperationIDs()` (44 operations). Also add one A-09 `CrossUser` fixture line for `app.api_tokens`. `TestMigrateIdempotent` stays as it is (it checks `db.PhaseATables` names only); Lane 6 tests its own table. Needed so Claude Desktop and Code can authenticate without OAuth.
2. **Folder outcomes (D48), for A-03 to add before A-GATE:** typed `getFolderOutcome` bodies and the 402 body Android needs, plus `outcomes` on every folder.
   - `Collection` gains `outcomes: ("shopping_list"|"map")[]`, always present (`[]` when none); L6-02a fills it.
   - `OutcomeItem {name: string, quantities: string[], address: string, item_ids: string[]}`, all required; `OutcomeCounts {ingredients: int, recipes: int, places: int}`; `FolderOutcome {kind: shopping_list|map, items: OutcomeItem[], maps_urls: string[]}` as the 200 body of `getFolderOutcome` (replacing `items: [...]`).
   - The 402 body of `getFolderOutcome`: `APIError` plus `kinds: ("shopping_list"|"map")[]` and `counts: OutcomeCounts`, declared in `openapi.yaml`, from `ierr.New(ierr.CodePaidFeature, message).WithDetails(...)` (status 402, code `paid_feature`, already in the `internal/errors` registry) that the error override passes through with its extra fields.
3. **Open owner decision:** the API-token prefix `sb_` (L6-10) predates the rename; AGENTS.md puts `snipple` in code. Recommended: `snp_`.
The push deep links and data keys are no longer a request: Phase A's "Push payload" section pins them, and L6-08b builds them.

## Decisions (README)

| # | Decision | Where in this plan |
|---|---|---|
| D13 | Search engines may index public folder pages (no `noindex`); the cache headers stay | L6-03 headers and `TestPublicPageNeverShowsPrivateFields` |
| D19 | A weekly digest is sent only once the user has at least 3 processed saves | L6-01 `users_due_for_digest` (`offset 2`), `TestUsersDueForDigest` |
| D20 | An Ask that falls back still counts against the user's monthly asks (no refund) | L6-04 flow step 5 |
