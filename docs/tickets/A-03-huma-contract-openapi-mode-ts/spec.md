---
id: A-03
title: "Huma contract, `openapi` mode, TS client"
lane: phase-a-foundation
size_h: 2.0
waits_for: [A-01, A-02, A-08]
blocks: [A-06, A-07a, A-14]
features: []
---

# A-03: Huma contract, `openapi` mode, TS client

## Why

Seven lanes build at once against one frozen API. The contract is Go code with Huma tags; `api/openapi.yaml` and the TypeScript client are generated from it, so the server, web app, extension and Android app can't drift apart.

## What it must do

- One Go file of operations per lane area (`ops_items.go`, `ops_imports.go`, `ops_find.go`, `ops_resurface.go`, `ops_telegram.go`, `ops_billing.go`, `ops_account.go`).
- Every operation in the plan's table (41, including `bulkItems` and `getFolderOutcome`, D48), with the exact routes, schemas, enums, limits and error codes listed. The schemas block includes the folder fields (`origin`, `auto_file`, D46), `source_gone_at` and the `FolderOutcome` shape.
- Every non-2xx status in the table carries its `code`; a lane returns exactly that code (`contract.Err`), so clients can branch on it.
- Clean-up mode (architecture decision 51): `listItems` takes `opened` (bool; `false` = only items never opened, `opened_at is null`) and `sort` (`newest` default | `oldest`, by `saved_at`); `ItemCard` has `opened_at` (nullable date-time); `bulkItems` answers `{done, reminder_ids}` (ids of the reminders action `remind` created, in request order).
- `ServerConfig` has `play_url` (string, optional, empty when unset); Lane 7's `getConfig` (L7-10) fills it from config key `android.play_url` (A-02).
- Security `bearer` on every operation except `getConfig`, `listPlatforms` and `dodoWebhook`.
- Body caps: 1 MB default, `uploadItem` 42 MB, `createImport` 100 MB, `dodoWebhook` 64 KB.
- Conventions: base path `/v1`; ids `format: uuid`; UTC `date-time`; `cursor` + `limit` (default 30, max 100) → `next_cursor`; every JSON field `snake_case`.
- A missing handler answers `501` with code `not_implemented`.
- Two lanes setting the same handler make `Merge` fail and name the operation.
- Every error body is `{status, code, message, errors}`. `code` defaults to the snake-case status text.
- 5xx bodies are always `{status, code: "internal_error", message: "internal error"}`. The cause is logged `api_failed` with `request_id` and the error's Go type.
- 5xx causes also go to PostHog (`analytics.CaptureError`, tagged `request_id` from `reqctx`).
- `snipple openapi` needs no DB and no env. It writes `api/openapi.yaml` (OpenAPI 3.1, with `x-raw-routes`) and `api/schemas/saved-post.v1.json`: a standalone JSON Schema 2020-12 document with `$id` `https://github.com/caygnus/snipple/blob/main/api/schemas/saved-post.v1.json` (decision 43: `$id` under `github.com/caygnus/snipple`; the same URL L4B-07 links), its parts under `$defs` and every `$ref` rewritten to `#/$defs/<Name>`.
- The `SavedPost` schema (and `Author`, `MediaHint`, `CaptionTrack`, `LinkCard`, `PostRef`) is generated from the Go type `sources.SavedPost`, which A-08 owns: its fields, JSON names and limit tags are written only there. `createItem`'s body `CreateItemRequest` embeds `sources.SavedPost` as an anonymous field, so Huma flattens its fields into one schema, a bare SavedPost is a valid body, and the HTTP contract and the published format can't drift. `note` is SavedPost's own field; `CreateItemRequest` adds only `source`, `thumbnail_url` and `collection_id`.
- `bun run gen` also writes `packages/api-client/src/schema.d.ts`. `createApiClient` adds `Authorization: Bearer <token>` only when the getter returns a token.

## Gives

- Per operation: `contract.<Op>Input`, `contract.<Op>Output`, `contract.<Op>Op huma.Operation`; `contract.OperationIDs()`.
- `type contract.Handlers struct` (one field per operationId), `contract.Merge(parts []Handlers) (Handlers, error)`, `contract.Register(api huma.API, h Handlers)`, `contract.NewAPI(mux *http.ServeMux, an *analytics.Client, logger *zap.Logger) huma.API`.
- `contract.APIError`, `contract.Err(status int, code, message string) error`, and every shared schema (`ItemCard`, `Item`, `Me`, `ServerConfig`, `FolderOutcome`, `OutcomeItem`, …).
- The `openapi` mode, `api/openapi.yaml`, `api/schemas/saved-post.v1.json`.
- `@snipple/api-client`: `createApiClient(baseUrl, getAccessToken)` and the `components["schemas"]` types.

## Uses

- `sources.SavedPost`, `Author`, `MediaHint`, `CaptionTrack`, `LinkCard`, `PostRef` from A-08 (the single owner of their field list).
- `analytics.Client` (`CaptureError`, `Nop()`) and `reqctx` from A-02.
- Workspaces, `gen` / `gen:check` scripts and turbo from A-01.

## Out of scope

- Bearer checking: A-06. Mounting handlers and raw routes on the mux: A-07.
- Real handlers: the owning lanes. Android's Kotlin models: L4A-02.
- The API-token operations, only if S1 says no-go: L6-10.

## Done when

`bun run gen:check` is clean after a second run (the `server` `gen` script is still `go run ./cmd/snipple openapi` here; A-05 adds sqlc); `cd server && go test ./internal/contract/` passes (including `TestEveryOperationRegistered` with 41 operations and `TestCleanUpContract`); `bun run --cwd packages/api-client test` passes.

## Read first

- Lane overview: [docs/plans/phase-a-foundation.md](../../plans/phase-a-foundation.md)
- Plan: [plan.md](plan.md)
- Architecture: [docs/architecture.md](../../architecture.md) sections "API server (`server/`, mode `api`)", "Platform-neutral data layer", "Folders and auto-filing", "Clean-up, folder outcomes, offline saves, "original deleted" (decision 48)"; decisions 18, 30, 34, 39, 41, 45, 47, 48, 51.
- SavedPost rules: [docs/research/savedpost-shape.md](../../research/savedpost-shape.md) sections 3-4.
