---
id: L6-02a
title: "Collections CRUD and items"
lane: lane-6-find-resurface
size_h: 2.25
waits_for: [A-GATE]
blocks: [L6-02b, L6-03]
features: [F17]
split_from: L6-02
---

# L6-02a: Collections CRUD and items

## Why

People group saves into Folders (called `collections` in the API) and later share one as a public page. This ticket gives the server the folder endpoints: create, list, rename, delete, and add or remove items, with each user seeing only their own.

## What it must do

- `collections.New` sets `ListCollections`, `CreateCollection`, `UpdateCollection`, `DeleteCollection`, `AddCollectionItems` and `RemoveCollectionItem`, returned from `provideHandlers` (`internal/app/services.go`).
- List: active collections only, newest first (`created_at desc`). `item_count` counts active links whose item is also active.
- `public_url = cfg.Server.PublicURL + "/c/" + slug`.
- Every lookup filters `record_status = 'active'`; an archived collection answers 404.
- Delete and remove archive the row (decision 37). Doing it twice → 404. Archiving a collection leaves its links and slug alone.
- Errors: a duplicate active name → 409 `name_taken` (an archived name can be reused); unknown or foreign collection → 404; a name empty after trimming → 422.
- Add items: load the collection under RLS first (404 if not visible), then insert through an RLS-filtered `select` from `app.items`. Another user's item ids are dropped silently; the answer is 204. Re-adding an archived link reactivates it, and any add (new or re-add) sets `added_by = 'user'`: the owner chose it, so an `auto` link becomes `user`.
- Folders (D46, architecture decision 47): responses include `origin`; create sets `origin='user'`; rename keeps `origin`; add sets `added_by='user'`.
- Every `Collection` response (list, create, rename, and L6-03's publish and unpublish) carries `outcomes`: `"shopping_list"` when at least one active item in the folder has a non-empty `structured.recipe.ingredients` array, `"map"` when at least one has a non-empty `structured.places` array, in that order; `[]` otherwise. Android uses it to show the outcome buttons (L4C-02). L6-02b builds the outcomes themselves.
- Tests: the eight in the plan plus `TestOriginReturned` and `TestCollectionOutcomes`. `TestModesResolve` stays green.

## Gives

- `collections.New(pool *pgxpool.Pool, cfg *config.Configuration, logger *zap.Logger) api.Handlers`
- `internal/app/services.go`: adding `New` to `app.ServiceModule` and its handlers to `provideHandlers` (`internal/app/services.go`)
- Test helper `newTestAPI(t, h api.Handlers, userID uuid.UUID) humatest.TestAPI` in `testapi_test.go` (L6-02b and L6-03 reuse it in the same package).

## Uses

- `api.Handlers`, `Collection` (with `origin`, and `outcomes` from the lane overview's "Contract changes requested" 2), `ierr.New`, `api.Register` from A-03.
- `auth.WithUserID` from A-06; `db.WithUser`, `testdb` from A-05.
- The `collections` and `collection_items` tables, their partial unique index and same-owner foreign keys from A-04.
- The empty `collections` module from A-07.

## Out of scope

- `PublishCollection`, `UnpublishCollection` and the public page: L6-03.
- Folder outcomes (`GetFolderOutcome`): L6-02b.
- Auto-filing into folders: Lane 1 (L1-08c). Folder screens: L4A-09.

## Done when

`cd server && go test ./internal/service/collections/ -run 'Collection|AddRemoveItems|ArchivedItemNotCounted|OriginReturned' -count=1` → `ok`.

## Read first

- Lane overview: [docs/plans/lane-6-find-resurface.md](../../plans/lane-6-find-resurface.md) ("Review Focus" 1)
- Plan: [plan.md](plan.md)
- [docs/architecture.md](../../architecture.md): "Folders and auto-filing", "Tenant isolation (applies to every component)", "Data model (schema `app`)"; decisions 37, 47.
- [docs/plans/README.md](../../plans/README.md): D46.
