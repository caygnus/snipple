# L6-02a: Collections CRUD and items Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Collections CRUD and items

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-6-find-resurface.md](../../plans/lane-6-find-resurface.md) ("Global Constraints" apply to this ticket).

---

### L6-02a: Collections CRUD and items
Split from L6-02 (folder outcomes are in L6-02b). Depends on: A-GATE · Blocks: L6-02b, L6-03 · Parallel with: L6-01, L6-04, L6-06, L6-07 · Size: 2.25 h · Features: F17

**Files:** create `server/internal/api/v1/collections/{handlers.go,handlers_test.go,testapi_test.go}`, `server/internal/repository/postgres/collections/queries.sql`; modify `server/internal/app/services.go`; regenerate `server/internal/repository/postgres/collections/dbgen/`.

**Interfaces:**
- Produces `collections.New(pool *pgxpool.Pool, cfg *config.Configuration, logger *zap.Logger) api.Handlers`. It sets `ListCollections`, `CreateCollection`, `UpdateCollection`, `DeleteCollection`, `AddCollectionItems`, `RemoveCollectionItem`, `PublishCollection` and `UnpublishCollection` (the last two in L6-03).
- `internal/app/services.go`: adding `New` to `app.ServiceModule` and its handlers to `provideHandlers` (`internal/app/services.go`).
- `Collection.public_url = cfg.Server.PublicURL + "/c/" + slug`. `item_count` counts active `collection_items` whose item is active. The list shows active collections only, ordered by `created_at desc`. Every collection lookup filters `record_status = 'active'`, so an archived collection answers 404.
- `DeleteCollection` and `RemoveCollectionItem` archive the row (`record_status = 'archived'`); repeating either → 404. Archiving a collection leaves its links and slug alone: the public view already hides archived collections.
- Errors: a unique violation (`23505`) on the partial unique index `(user_id, lower(name)) where record_status = 'active'` (A-04) (an archived collection's name can be reused) → `ierr.New(ierr.CodeNameTaken, …)`. An unknown or foreign collection → 404. A name empty after trimming → 422.
- `AddCollectionItems` first loads the collection under RLS (404 if not visible). It then inserts with `insert into app.collection_items (collection_id, item_id, user_id) select @collection_id, i.id, app.current_user_id() from app.items i where i.id = any(@item_ids) and i.record_status = 'active' on conflict (collection_id, item_id) do update set record_status = 'active', added_by = 'user'`, so re-adding an archived link reactivates it and an owner's add turns an `auto` link into a `user` one. The `select` is filtered by RLS, so another user's item ids are dropped without an error, and the response is 204.
- `outcomes` (A-03 `Collection.outcomes`, `[]string`, always present): every query that returns a collection row selects this column, and the one row → `Collection` mapper copies it, so L6-03's publish and unpublish get it too:
  ```sql
  array_remove(array[
    case when exists (select 1 from app.collection_items ci join app.items i on i.id = ci.item_id
                      where ci.collection_id = c.id and ci.record_status = 'active' and i.record_status = 'active'
                        and jsonb_typeof(i.structured->'recipe'->'ingredients') = 'array'
                        and i.structured->'recipe'->'ingredients' <> '[]'::jsonb) then 'shopping_list' end,
    case when exists (select 1 from app.collection_items ci join app.items i on i.id = ci.item_id
                      where ci.collection_id = c.id and ci.record_status = 'active' and i.record_status = 'active'
                        and jsonb_typeof(i.structured->'places') = 'array'
                        and i.structured->'places' <> '[]'::jsonb) then 'map' end
  ], null)::text[] as outcomes
  ```
- `testapi_test.go`: `newTestAPI(t, h api.Handlers, userID uuid.UUID) humatest.TestAPI`. It registers through `api.Register` and adds a middleware that sets `auth.WithUserID`. Each Lane 6 package keeps its own copy (about 10 lines), because test files can't be imported across packages.

- [ ] **Step 1: proposed tests** (written only when asked, each justified in the PR) (humatest, `testdb`):
  - `TestCreateAndListCollection`: create `"Recipes"` → 201, `item_count 0`, no `public_slug`. A second create with `"Recipes"` → 409 with `code = "name_taken"`. List → 1 entry.
  - `TestAddRemoveItems`: add 2 own items twice → 204 both times, `item_count = 2`. Remove one → 204. Remove it again → 404.
  - `TestAddCollectionItemsIsolation`: A adds B's item id to A's collection → 204, but `item_count = 0`. A adds A's own item to B's collection id → 404, and B's collection is still empty when checked as owner.
  - `TestCollectionIsolation`: rename, delete, add or remove on B's collection id as A → 404 each time. (Publish and unpublish isolation is L6-03's `TestPublishIsolation`: until L6-03 they answer 501.)
  - `TestDeleteCollectionKeepsItems`: delete → 204; the items still exist.
  - `TestArchivedCollectionHidden`: delete `"Recipes"` → it is gone from the list; rename or add on it → 404; creating `"Recipes"` again → 201.
  - `TestArchivedCollectionItemHidden`: remove 1 of 2 items → `item_count = 1`; add it again → `item_count = 2` with the same row reactivated (one `collection_items` row as owner).
  - `TestArchivedItemNotCounted`: an item archived by its owner (as Lane 1's `deleteItem` does) → `item_count` excludes it, and adding it → 204 with no row.
  - `TestCollectionOutcomes`: create → `outcomes = []`. Add an item with `structured = {"kind":"recipe","recipe":{"ingredients":["2 onions"],"steps":[]}}` and one with `{"kind":"place","places":[{"name":"Cafe X","city":"Pune"}]}` → list shows `outcomes = ["shopping_list","map"]`; rename → the response has the same `outcomes`. Archive the recipe item → `["map"]`. An item with `structured` null or `"recipe":{"ingredients":[]}` adds nothing.
- [ ] **Step 2:** `cd server && go tool sqlc generate && go test ./internal/service/collections/ -count=1` → FAIL.
- [ ] **Step 3:** Implement the queries and handlers.
- [ ] **Step 4:** Run again → PASS; `go test ./cmd/snipple -run TestModesResolve` → PASS.

**Folders (D46, architecture decision 47):** `Collection` responses include `origin`; `createCollection` always sets `origin='user'`; renaming keeps `origin` (the badge stays until the owner wants it gone); `addCollectionItems` sets `added_by='user'` on insert and on re-add. Auto folders are never published unless the owner publishes them. Test `TestOriginReturned` (create → `origin = "user"`; an `origin='auto'` folder inserted as owner keeps `"auto"` after rename; an `added_by='auto'` link re-added by the owner → `added_by = 'user'` as owner).

**Done when:** `cd server && go test ./internal/service/collections/ -run 'Collection|AddRemoveItems|ArchivedItemNotCounted|OriginReturned' -count=1` → `ok`.
