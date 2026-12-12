---
id: L4A-02
title: "ApiClient and contract models"
lane: lane-4a-android
size_h: 1.75
waits_for: [L4A-01]
blocks: [L4A-03, L4A-04a, L4A-06a, L4C-01, L4C-02]
features: []
---

# L4A-02: ApiClient and contract models

## Why

Every screen talks to the server through one client that adds the sign-in token and decodes errors the same way. This ticket builds that client and the Kotlin types for the items the API returns, so later tickets only add methods.

## What it must do

- `ApiClient` with `get`, `post`, `patch`, `delete` and `send` (multipart and streams), on `Dispatchers.IO`, shaped like Runable's `RpcClient` but REST.
- `path` must start with `/v1/`; anything else throws before a request is made, so the token never leaves the server.
- Add `Authorization: Bearer <token>`. On 401, call `refresh()` once and retry once; a second 401 throws.
- 204 and empty bodies decode to `Unit`.
- Error bodies decode to `ApiError(status, code, message)`; a non-JSON error gives `code = null` and "Request failed with status <n>".
- The thumbnail client (`AppServices.network`) has no interceptors.
- `ApiJson` ignores unknown keys and omits nulls; every field uses `@SerialName("snake_case")`; times are `Instant`; ids are `String`.
- `platform` is a `String` (an unknown platform such as `bluesky` is kept); `ItemStatus`, `Depth`, `SearchMode` are Kotlin enums.
- `author.id` stays a string (TikTok and X ids are 19 digits); `extra` stays a `JsonObject`.
- `ItemCard` (and so `Item`) has `opened_at: Instant?` (always sent, null = never opened; architecture decision 51) and `source_gone_at: Instant?` (the original was deleted; the badge in L4A-07).
- `ItemsApi.updateNote` (`PATCH /v1/items/{id}` `{"note": ...}`) and `ResurfaceApi.createReminder` (`POST /v1/reminders` with `item_id` and exactly one of `days` or `due_at`) live here, not in L4A-07, because L4A-04c's chips call them before L4A-07 lands.
- `CreateItemRequest` sends only `url`, `text`, `source`, `thumbnail_url`, `note`, `collection_id`; all but `url` nullable.
- Hand-written JSON fixtures for every listed response, each optional field present in at least one file; every fixture round-trips.

## Gives

- `ApiError`, `ApiClient(http, baseUrl, token, refresh)` with `get`, `post`, `patch`, `delete`, `send`.
- `ApiJson`, `api/Timestamps.kt`.
- In `item/ItemsApi.kt`: `Author`, `ItemStatus`, `Depth`, `ItemCard`, `LinkCard`, `PostRef`, `Item`, `ItemDetail`, `Structured`, `CreateItemRequest`, `CreateItemResponse`, `ItemPage`, and `ItemsApi(api)` with `updateNote(id, note): ItemCard` (other methods come in later tickets).
- In `resurface/ResurfaceApi.kt`: `Reminder`, `CreateReminderRequest`, `ResurfaceApi(api)` with `createReminder(itemId, days = null, dueAt = null): Reminder` (L4A-10 adds the rest).
- Fixtures in `apps/android/app/src/test/resources/contract/` (`platforms`, `item_card`, `item_detail`, `create_item_response`, `item_page`, `search_response`, `ask_response`, `me`, `server_config`, `import`, `collection`, `reminder`, `digest`, `telegram_link_code`, `url_response`, `error_429`, `error_422`).

## Uses

- Project, `AppServices` and `BuildConfig` from L4A-01.
- `api/openapi.yaml` and the A-03 schemas (behind A-GATE).

## Out of scope

- Server config, Supabase session and the token source: L4A-03.
- `ItemsApi` methods: `create` (L4A-04a), `list`/`transcribe` (L4A-06a), `get`/`open`/`delete` (L4A-07).

## Done when

`./gradlew testDebugUnitTest --tests '*ApiClientTest*' --tests '*ContractJsonTest*'` → `BUILD SUCCESSFUL`, 15+ tests.

## Read first

- Lane overview: [docs/plans/lane-4a-android.md](../../plans/lane-4a-android.md)
- Plan: [plan.md](plan.md)
- Lane 4a "Global Constraints" and "Review Focus" item 4 (bearer token leaving the server).
- `docs/architecture.md`: "Android app (`apps/android`, Kotlin + Jetpack Compose)", "Platform-neutral data layer"; decisions 30, 34, 45.
- `docs/plans/phase-a-foundation.md` A-03 (schemas and operations); `docs/plans/README.md` D43.
