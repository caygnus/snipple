---
id: L6-02b
title: "Folder outcomes (shopping list, map)"
lane: lane-6-find-resurface
size_h: 1.25
waits_for: [L6-02a, L7-03]
blocks: [L6-11]
features: []
split_from: L6-02
---

# L6-02b: Folder outcomes (shopping list, map)

## Why

A folder of recipes should become one shopping list, and a folder of places should become a route in Google Maps. This is a paid feature on hosted (decision 48) and the strongest payment signal from the demand research. This ticket adds the one endpoint that builds both from data the pipeline already extracted.

## What it must do

- `GetFolderOutcome` (`GET /v1/collections/{id}/outcome?kind=shopping_list|map`) works over the folder's active items (active link, active item) only. `kind` missing or not in the enum → 422 (A-03's enum tag).
- Order of checks: load the folder under RLS (unknown or foreign → 404, as in L6-02a), build both outcomes, then the paid check. So a free user probing a foreign id gets 404, and a free user on their own folder gets 402 with counts.
- `shopping_list`:
  - merge the `structured.recipe.ingredients` strings (A-03's `Structured`) of every item in the folder that has them;
  - split each string in Go (`regexp`, the exact pattern in the plan) into a leading quantity (numbers, fractions such as `1/2` or `½`, and an optional unit from a fixed list) and a name;
  - group by a normalised name: lowercase, trimmed, inner spaces collapsed, singular by the rule list in the plan ("Onion" and "onions" are one row, named `onion`);
  - keep each quantity string as written (no unit maths in v1; an ingredient without a quantity adds none) and the source item ids.
- `map`: one row per `structured.places[]` entry (A-03: `{name, address?, city?, country?}`); `address` is the entry's `address`, else its `city` and `country` joined with ", ". `maps_urls` are Google Maps directions URLs; each URL holds up to 10 places: the last is `destination`, the others (up to 9) are `waypoints`; no `origin` (Maps starts from the phone's location). So 10 places give 1 URL, 11 give 2, 25 give 3. No geocoding API is called.
- Response 200 `FolderOutcome {kind, items: OutcomeItem[], maps_urls: string[]}`, where every `OutcomeItem` has all four fields `{name, quantities: string[], address: string, item_ids: string[]}`: `shopping_list` rows have `address = ""`; `map` rows have `quantities = []` and `item_ids` = the one item. `maps_urls` is `[]` for `shopping_list`. A kind the folder has no data for → 200 with `items = []`.
- Counts (always computed): `recipes` = active items with at least one ingredient string; `ingredients` = rows the shopping list would have; `places` = place entries. `kinds` = the folder's outcomes, the same rule and order as L6-02a's `Collection.outcomes`.
- The paid check is L7-03's `billing.IsPaid(ctx, userID)` (decision 51): error → 500; `false` → 402 with body `{status: 402, code: "paid_feature", message, kinds: ["shopping_list","map"], counts: {ingredients, recipes, places}}`, so Android shows "12 ingredients from 4 recipes" without the list (L4C-02). A free user on hosted (`BILLING=on`) gets 402; self-host and paid users get the result.
- Tests: `TestShoppingListMerges`, `TestSplitQuantity`, `TestSingular`, `TestMapUrlsChunked`, `TestOutcomePaidOnly`, `TestOutcomeIsolation`.

## Gives

- `collections.NewOutcome(pool *pgxpool.Pool, bill *billing.Service) api.Handlers`, which sets only `GetFolderOutcome` (merged with `collections.New`'s handlers by `api.Merge`).
- Package-internal `splitQuantity(s string) (qty, name string)`, `singular(name string) string`, `mapsURLs(places []string) []string`.

## Uses

- `collections.New`, the collection lookup and `newTestAPI` from L6-02a.
- The `getFolderOutcome` operation from A-03 (D48), with the schemas and error type the lane overview lists in "Contract changes requested" 2: `FolderOutcome`, `OutcomeItem`, `OutcomeCounts`, and `ierr.CodePaidFeature` (already in the registry). A-03 owns `internal/api`; this ticket does not edit it.
- `items.structured`, filled by L1-08b with L1-08a's schema, in A-03's `Structured` shape: `structured.recipe.ingredients` (string[]) and `structured.places[]` (`{name, address?, city?, country?}`).
- `(*billing.Service).IsPaid` from L7-03 (decision 51's one paid check; `true` when `BILLING=off`).

## Out of scope

- The outcome screens on Android: L4C-02.
- Folder CRUD and items: L6-02a. Publishing: L6-03. Unit maths and geocoding (not in v1).

## Done when

`cd server && go test ./internal/service/collections/ -run 'ShoppingList|SplitQuantity|Singular|MapUrls|Outcome' -count=1` → `ok`.

## Read first

- Lane overview: [docs/plans/lane-6-find-resurface.md](../../plans/lane-6-find-resurface.md)
- Plan: [plan.md](plan.md)
- [docs/architecture.md](../../architecture.md): "Clean-up, folder outcomes, offline saves, "original deleted" (decision 48)", "Billing and quotas (hosted only)"; decisions 37, 48, 51.
- [docs/plans/phase-a-foundation.md](../../plans/phase-a-foundation.md): "A-03: Huma contract, `openapi` mode, TS client" (`Structured`, `getFolderOutcome`).
- [docs/plans/README.md](../../plans/README.md): D48.
