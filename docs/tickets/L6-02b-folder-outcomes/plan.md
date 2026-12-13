# L6-02b: Folder outcomes (shopping list, map) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Folder outcomes (shopping list, map)

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-6-find-resurface.md](../../plans/lane-6-find-resurface.md) ("Global Constraints" apply to this ticket).

---

### L6-02b: Folder outcomes (shopping list, map)
Split from L6-02 (CRUD and items are in L6-02a). Depends on: L6-02a, L7-03 (`billing.IsPaid`) · Blocks: L6-11 · Size: 1.25 h · Features: F17

**Files:** create `server/internal/service/collections/outcome.go`, `server/internal/service/collections/outcome_test.go`; modify `server/internal/repository/postgres/collections/queries.sql`, `server/internal/app/services.go`; regenerate `server/internal/repository/postgres/collections/dbgen/`.

**Interfaces:**
- `collections.NewOutcome(pool *pgxpool.Pool, bill *billing.Service) api.Handlers` sets only `GetFolderOutcome` (A-03's `getFolderOutcome`), so `collections.New` (L6-02a) keeps its signature; `internal/app/services.go` adds adding `NewOutcome` to `app.ServiceModule` and its handlers to `provideHandlers` (`internal/app/services.go`) and `api.Merge` joins the two field-wise. Tests use L6-02a's `newTestAPI` with `NewOutcome`'s handlers.
- Contract types (A-03 adds them; lane overview "Contract changes requested" 2):
  ```go
  type OutcomeItem struct {
      Name       string      `json:"name"`
      Quantities []string    `json:"quantities"` // shopping_list; [] for map
      Address    string      `json:"address"`    // map; "" for shopping_list
      ItemIDs    []string    `json:"item_ids"`   // map: exactly one id
  }
  type OutcomeCounts struct{ Ingredients, Recipes, Places int } // json: ingredients, recipes, places
  // GetFolderOutcomeOutput.Body
  type FolderOutcome struct{ Kind string; Items []OutcomeItem; MapsURLs []string } // json: kind, items, maps_urls
  ierr.New(ierr.CodePaidFeature, message).WithDetails(map[string]any{"kinds": kinds, "counts": counts})
  // → 402 {"status":402,"code":"paid_feature","message":…,"kinds":[…],"counts":{"ingredients":…,"recipes":…,"places":…}}
  ```
- Handler, in order:
  1. `db.WithUser`: load the folder (L6-02a's active-collection lookup; not visible → 404), then query `OutcomeRows`: `select i.id, i.structured->'recipe'->'ingredients' as ingredients, i.structured->'places' as places from app.collection_items ci join app.items i on i.id = ci.item_id where ci.collection_id = @id and ci.record_status = 'active' and i.record_status = 'active' order by i.saved_at, i.id`. Non-array JSON is treated as empty.
  2. Build both outcomes in Go (below) and the counts: `recipes` = rows with at least one ingredient string, `ingredients` = `len(shopping rows)`, `places` = `len(place rows)`; `kinds` = `shopping_list` if `recipes > 0`, then `map` if `places > 0`.
  3. `bill.IsPaid(ctx, auth.UserID(ctx))` (L7-03, decision 51): error → 500; `false` → `ierr.New(ierr.CodePaidFeature, "Folder outcomes are on the paid plan.")` with `kinds` and `counts` as details.
  4. 200 with the requested kind's rows; `maps_urls` set only for `map` (`[]` for `shopping_list`).

**Folder outcomes (D48, architecture decision 48) (paid when `BILLING=on`):**
- `shopping_list`:
  - `splitQuantity(s string) (qty, name string)` uses Go `regexp` (never SQL): `(?i)^\s*((?:[0-9]+(?:[./][0-9]+)?|[½¼¾⅓⅔])(?:\s*(?:g|kg|ml|l|cups?|tbsp|tsp|pinch))?)(?:\s+|$)`. `qty` = group 1 trimmed, `name` = the rest trimmed; no match → `qty = ""`, `name = s` trimmed. `(?:\s+|$)` replaces `\b` (ASCII-only in RE2), so `½ onion` matches and `2 large eggs` keeps `large` in the name.
  - `singular(name string) string`: lowercase, trim, collapse inner whitespace to one space, then the first rule that fits on the last word: ends in `ies` (length > 4) → `y`; ends in `oes`, `ches`, `shes`, `sses` or `xes` → drop `es`; ends in `s` but not `ss`, `us` or `is` → drop `s`; else unchanged.
  - Group by `singular(name)` in first-seen order; each row `{name: singular(name), quantities: non-empty qty in order, address: "", item_ids: unique in first-seen order}`.
- `map`: each `structured.places[]` entry `{name, address?, city?, country?}` → `{name, quantities: [], address, item_ids: [item id]}`, where `address` = the entry's `address`, else `city` and `country` joined with ", " (empty parts skipped). Entries without a `name` are skipped.
  - `mapsURLs(places []string) []string`: each place string is `name` or `name + ", " + address`; chunks of 10 in order; per chunk the last is the destination and the rest are waypoints: `"https://www.google.com/maps/dir/?" + url.Values{"api": {"1"}, "destination": {last}, "waypoints": {strings.Join(rest, "|")}}.Encode()`, with `waypoints` left out when `rest` is empty. No geocoding API is called.

- [ ] **Step 1: proposed tests** (written only when asked, each justified in the PR) (`billing.NewAccount(billing.Params{Cfg: cfg, Pool: pool})` with a `*config.Configuration` whose billing is on or off; `IsPaid` uses neither `Pay` nor `Analytics`):
  - `TestShoppingListMerges`: recipe 1 `structured.recipe.ingredients = ["2 Onion", "salt"]`, recipe 2 `["1 cup onions"]` → one row `name = "onion"`, `quantities = ["2", "1 cup"]`, `item_ids` both, `address = ""`; a `salt` row with `quantities = []`; `maps_urls = []`. `?kind=map` on the same folder → 200, `items = []`. `?kind=pizza` and no `kind` → 422.
  - `TestSplitQuantity` (table): `"½ onion"` → `("½", "onion")`; `"1/2 cup milk"` → `("1/2 cup", "milk")`; `"2 large eggs"` → `("2", "large eggs")`; `"200g paneer"` → `("200g", "paneer")`; `"2 Tbsp oil"` → `("2 Tbsp", "oil")`; `"salt"` → `("", "salt")`.
  - `TestSingular` (table): `onions → onion`, `Tomatoes → tomato`, `berries → berry`, `peaches → peach`, `glass → glass`, `hummus → hummus`, `"  Green   Peppers "` → `green pepper`, `rice → rice`.
  - `TestMapUrlsChunked`: 25 `structured.places` entries across 3 items → 3 URLs, all 25 names present across them; each URL has one `destination` and at most 9 `waypoints` entries. `mapsURLs` with 10 places → 1 URL, with 11 → 2. An entry with only `city: "Pune", country: "India"` → `address = "Pune, India"`, `quantities = []`, `item_ids` = its item.
  - `TestOutcomePaidOnly`: billing on, free user, folder with 4 recipe items holding 12 distinct ingredients and 3 places → 402, body `code = "paid_feature"`, `kinds = ["shopping_list","map"]`, `counts = {ingredients: 12, recipes: 4, places: 3}`, and no `items` key. Billing on, `plan = 'paid'`, `paid_until` = now + 1 day → 200. Billing off, free user → 200.
  - `TestOutcomeIsolation`: A asks for B's folder id → 404 (even with billing on and A free); an archived folder → 404; an archived item's ingredients are not in the list or the counts.
- [ ] **Step 2:** `cd server && go tool sqlc generate && go test ./internal/service/collections/ -run 'ShoppingList|SplitQuantity|Singular|MapUrls|Outcome' -count=1` → FAIL.
- [ ] **Step 3:** Implement the query and handler.
- [ ] **Step 4:** Run again → PASS; `go test ./internal/service/collections/ -count=1` → PASS.

**Done when:** `cd server && go test ./internal/service/collections/ -run 'ShoppingList|SplitQuantity|Singular|MapUrls|Outcome' -count=1` → `ok`.
