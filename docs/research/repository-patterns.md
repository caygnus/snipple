# Repository layer: interfaces, a factory and shared filters

Status: approved by the owner on 2026-12-16, with the recommended answer to each question in section 9. The base filter and shared paging were added at the owner's request the same day. Decisions 72 to 74 and 77 in `docs/architecture.md` are the binding form. Decision 75 later made `db.WithTx` the only function that opens a transaction, so where this page says `db.WithUser`, read `db.WithTx`.

## The answer

Use **one repository interface per feature**, one factory file that builds them all, and a transaction that travels in the context. Keep **sqlc** for the queries. Build the one set of filters that list, search, ask and MCP share in a small Go function. Keep **row-level security (RLS)** as the user guard, and add a start-up check that it's really on.

| You asked for | Where it gets solved once |
| --- | --- |
| User isolation | Postgres RLS, as today. New: the server refuses to start with a database role that skips RLS |
| Repeated `user_id` conditions | Removed. They pick the same index as RLS does and aren't a real second guard (section 3) |
| What every list needs: active rows, order, page | `types.BaseFilter`, turned into SQL by one package, `listquery` |
| Platform, author, tag, folder and date filters | One type `items.Filter` and one function `Conds`, used by list and search |
| Not-found and ownership checks | In the repository, which returns the finished `ierr` error |
| Opening transactions | The repository opens its own. A service opens one only to group several steps |
| Building repositories | `internal/repository/factory.go`, one `Params` struct |

## 1. The pattern we compared with

Many Go servers put every database call behind a repository interface and build those repositories in one factory file. This is the usual form when queries come from an ORM:

```mermaid
flowchart LR
  main["main.go<br/>lists the constructors"] --> factory["repository/factory.go<br/>one Params struct"]
  factory --> repo["repository<br/>returns a domain interface"]
  service["service"] -->|"List(ctx, filter)"| repo
  repo --> base["shared filters<br/>tenant, status, sort, page"]
  repo --> own["this entity's filters"]
  base --> pg[("Postgres")]
  own --> pg
```

- **Factory.** One params struct goes into every constructor, and each returns a domain interface.
- **Filters.** A base filter holds limit, offset, status and sort. Each entity embeds it and adds its own fields.
- **Transactions.** `WithTx(ctx, fn)` puts the transaction in the context, so a nested call joins it.

**The pattern doesn't solve isolation once.** The tenant condition is still added query by query, and one forgotten line shows another tenant's data. RLS covers the forgotten line too, so we keep it.

| Pattern | Us | Why |
| --- | --- | --- |
| Domain interface per entity | Yes | `AGENTS.md` already asks for it. 5 of 13 hand-written repositories have it |
| Factory with one params struct | Yes | One file shows every repository |
| Transaction in the context | Yes, with a user check | Domain interfaces can't mention `pgx.Tx` |
| One filter struct per entity | Yes, for items | List, search, ask and MCP share six filters |
| Tenant filter added by each repository | No | RLS does this for every query |
| Generic `{field, operator, value}` search | No | Nobody needs it, and it lets a client filter on any column |
| Base filter that every entity embeds | Yes | Active rows, order, limit, cursor and offset work the same for every table |
| Cache and read replica inside repositories | No | We have neither |
| `fx.In` on the params struct | No | Decision 69 |

## 2. What we repeat today

Counted on `main` at `2bd0562`, without tests or generated code. Paths are under `server/internal/`.

| Repetition | Count | Where |
| --- | --- | --- |
| Explicit `user_id` condition | 51 in 50 queries | pipeline 12, fetcher 12, items 9, imports 9, export 5, four others 1 each |
| `userID := types.UserID(ctx)` in repositories | 39 | only there to fill that condition |
| `record_status = 'active'` | 84 in 65 queries | collections 18, items 18, resurface 11, export 9, imports 8, others 20; 2 more in `service/search/service.go:38` and `:242` |
| Services opening a transaction | 68 in 19 files | 40 of them make exactly one repository call |
| Job inserted in a service's transaction | 18 calls | for example `service/items/service.go:170` and `:213` |
| "No rows" turned into an error or a flag | 23 checks | 13 in repositories, 9 in services, 1 in `app/modules.go` |
| Services using generated `dbgen` directly | 8 files | ai, billing (2), fetcher, ops, quota, telegram (2) |
| Cursor condition | 2 queries | `items/queries.sql:103`, `export/queries.sql:17` |

The shared item filters exist twice, in two languages:

| Filter | `ListItemIDs` in `items/queries.sql` | `conds` in `service/search/service.go` |
| --- | --- | --- |
| Platform | line 93 | line 225 |
| Author name or handle | line 94 | line 229 |
| Tag | line 95 | line 236 |
| Folder | lines 96-98 | line 240 |
| From and to | lines 99-100 | lines 247, 251 |
| Status, opened, cursor | lines 101-105 | not in search |

The same question is also asked in several places:

- "Is this folder mine and active?" is `OwnedFolderExists` (items) and `CollectionActive` (collections).
- "Lock the item with this URL" and "archive this item" each exist in items and in fetcher.
- `PausedFetchKeys` is the same query in fetcher and in imports.
- A missing item is `ErrItemNotFound` in pipeline, `errNotFound` in MCP, `pgx.ErrNoRows` in items and `found bool` in search.
- `author`, `optionalTime` and `decode` are copied between the items and export repositories.

## 3. Are the explicit `user_id` conditions useful?

**No. Remove them, and check the database role at start-up instead.**

I measured this on a throwaway local database, through the server's own role `app_rw`: 119,500 items, 200 users, one heavy user with 20,000 items (about 18,000 active). The same index is used with and without the condition, because RLS adds `user_id = (current user)` as an index condition.

| Query, heavy user | Index, both ways | With `user_id` | RLS only |
| --- | --- | --- | --- |
| First page of the list | `items_saved_idx` | 0.011 ms | 0.007 ms |
| Two items by id | `items_id_user_id_key` | 0.009 ms | 0.007 ms |
| Find by URL and lock | `items_user_id_canonical_url_key` | same plan | same plan |
| Keyword search | `items_platform_idx` | 3.4 ms | 4.2 ms |
| Vector search | `item_embeddings_user_idx` | 40 ms | 29 ms |

These are single warm runs, so read small gaps as noise. The one real difference: with the literal id, Postgres guesses the heavy user's row count well (17,696 against 538). No query picked a worse index because of it.

**It isn't a second guard either.** Of the 117 queries on user tables:

```mermaid
pie showData
  title If RLS were off, what would still hold?
  "Names the user" : 62
  "Only inserts" : 18
  "Nothing: any user's rows" : 37
```

I tried it. Telegram's `LastItem` returns user 5's newest save as `app_rw`. Run through a role that skips RLS, the same query returns user 1's save.

So the real risk is a wrong `SNIPPLE_DATABASE_URL`, for example a self-hoster who pastes the `postgres` URL. Today nothing notices. This check covers all 117 queries:

```sql
select rolsuper or rolbypassrls from pg_roles where rolname = current_user
```

It should also refuse a role that owns the `app` tables, because an owner skips RLS too.

Keep the owner condition inside `pkg/hybridsearch`. It's a generic block that can't assume RLS.

## 4. Options for shared filters

The example is the same each time: filter by platform, in the list and in search.

**A. sqlc optional parameters (the list today).**

```sql
and (cardinality(@platforms::text[]) = 0 or i.platform = any(@platforms::text[]))
```

The build checks it. But sqlc can't share a piece of SQL between two queries, and search is built at runtime for three modes, so the line must be written again there.

**B. A shared Go function (search today, moved down a layer).**

```go
add(len(f.Platforms) > 0, "d.platform = any(?)", f.Platforms)
```

List and search both call it. Values are always bind parameters. The cost: the build no longer checks this one list query.

**C. A SQL view or function.**

```sql
create view app.active_items with (security_invoker = true) as
  select * from app.items where record_status = 'active';
create function app.item_matches(i app.items, p_platforms text[], ...) returns boolean ...
```

The view costs nothing at runtime, but it hides one short condition and needs a migration whenever a column is added. A view without `security_invoker` would skip RLS. The function shares the filters, but Postgres calls it once per row.

**D. Ent or another query builder.**

```go
query.Where(item.PlatformIn(f.Platforms...))
```

It has the nicest filters. It also means rewriting 135 queries. Full-text ranking, vector order, `jsonb_to_recordset` and `skip locked` would mostly stay raw SQL, and River inserts need a pgx transaction.

| | A. sqlc optional | **B. Go function** | C. View or function | D. Ent |
| --- | --- | --- | --- | --- |
| One copy for list and search | No | **Yes** | Yes | Yes |
| RLS still guards | Yes | **Yes** | Only with `security_invoker` | Only if every call sets the user |
| Checked by the build | Yes | **No, for 1 query** | Partly | Yes, except raw SQL |
| Platform filter | 0.34 ms | **0.04 to 0.33 ms** | 1.2 ms | like B |
| Folder filter | 0.16 ms | **0.76 ms** | 5.1 ms | like B |
| Author filter | 6.7 ms | **6.7 ms** | 36 ms | like B |
| Effort | None | **1 PR** | 1 PR and migrations | Rewrite |
| Risk | Filters drift apart | **Low** | Slow function, easy RLS mistake | High |

Times are the heavy user's first page; column C is the function. I expected A to slow down once Postgres reuses a plan. It doesn't: over 9 runs it planned for the real values each time. **So B wins because it removes the copy, not because it's faster.**

**Recommendation: B for the six shared item filters, sqlc for everything else.** Paging is shared by every list (section 5), which removes export's copy of the cursor. `record_status = 'active'` also stays in the SQL: some queries read archived rows on purpose, and `TestQueriesFilterArchived` already fails a query that never mentions `record_status`.

I prototyped B in a scratch copy and compared it with today's list query: 1,600 filter combinations, both sort orders, with and without a cursor. All 1,600 returned the same rows (7,144 in total).

## 5. Target shape

```mermaid
flowchart TB
  main["cmd/snipple/main.go<br/>lists repositories and services"]
  main --> factory["repository/factory.go<br/>NewItemRepository(Params)"]
  factory -->|returns| iface["domain/items.Repository<br/>no pgx, no tx"]
  svc["service/items"] --> iface
  svc --> tx["db.WithGroupTx<br/>groups steps"]
  svc --> queue["ports.JobQueue<br/>inserts jobs"]
  iface -.implemented by.-> pg["repository/postgres/items<br/>dbgen and Conds"]
  pg --> wu["db.WithUser<br/>opens or joins, sets app.user_id"]
  queue --> wu
  tx --> wu
  wu --> rls[("Postgres RLS")]
```

### The factory

```go
package repository

type Params struct{ Pool *pgxpool.Pool }

func NewParams(pool *pgxpool.Pool) Params { return Params{Pool: pool} }

func NewItemRepository(p Params) items.Repository             { return itemspostgres.New(p.Pool) }
func NewCollectionRepository(p Params) collections.Repository { return collectionspostgres.New(p.Pool) }
func NewSearchRepository(p Params) search.Repository          { return searchpostgres.New(p.Pool) }
```

`Params` starts with one field. Its value today is one file and one habit; a cache or a logger gets added when a repository needs one. The `fx.Annotate(..., fx.As(...))` lines for repositories in `main.go` go away.

### Who opens the transaction

| Case | Who |
| --- | --- |
| One repository call | The repository method |
| Several queries that answer one question (page keys, then cards) | Still one repository method |
| Several steps that must all succeed, or a job with a write | The service, with `db.WithGroupTx` |

```mermaid
sequenceDiagram
  participant S as itemService
  participant T as WithTx
  participant R as itemRepository
  participant Q as JobQueue
  S->>T: WithTx(ctx, fn)
  T->>T: begin, set app.user_id
  T->>S: fn(ctx carrying the transaction)
  S->>R: UpdateNote(ctx, id, note)
  R->>R: WithUser joins
  S->>Q: Insert(ctx, Reembed)
  Q->>Q: WithUser joins
  T->>T: commit, or roll back on error
```

In `db` the group version is `WithGroupTx`. A service calls it with the pool from `service.Params`:

```go
func WithGroupTx(ctx context.Context, pool *pgxpool.Pool, fn func(ctx context.Context) error) error {
	return WithTx(ctx, pool, func(tx pgx.Tx) error {
		return fn(context.WithValue(ctx, openTxKey{}, openTx{tx: tx, userID: types.UserID(ctx)}))
	})
}
```

`db.WithTx` first looks for an open transaction. If the context's user isn't the one who opened it, it returns `ErrOtherUser`. Without that check, a job that switches user inside a transaction would write as the first user. The prototype confirmed the join, the refusal and `ErrNoUser`.

Jobs that work for no single user, such as the digest tick, keep `db.WithSystem`. It should refuse to run inside a user's transaction, and `JobQueue` has to join it as well.

One trap stays: a step that uses the outer `ctx` runs in its own transaction, so it doesn't roll back with the rest. Naming the inner parameter `ctx` too makes that hard to write by accident.

### Writes return their row

A write never reads its own row back (decision 76). The query returns it, and the repository maps it:

| The write | What the query does | What the repository returns |
| --- | --- | --- |
| Creates or changes one record the caller shows | `returning` the record's columns | `*Card`, or not found when no row came back |
| Needs columns from another table too | `with changed as (update ... returning *) select ... from changed join ...` | the full record |
| Changes rows nobody shows, such as an archive | `:execrows` | the count, or not found when one row was expected and none changed |

```sql
-- name: UpdateNote :one
update app.items set note = @note, updated_at = now()
where id = @id and record_status = 'active'
returning id, url, platform, kind, author_name, ..., source_gone_at;
```

In a `with`, the final `select` sees tables as they were before the write. Take changed values from the `returning` rows, never from the table again.

Reading a **different** row after a write is fine. Two cases look like a read-back but aren't: linking folders by name after `on conflict do nothing`, and loading the items of a new digest. `returning` skips the folders that already existed, so their ids need the lookup.

On `main` one real read-back is left. The fetcher makes sure a pacing row exists (`EnsureFetchPacing`) and then selects it for update (`LockFetchPacing`). One `insert ... on conflict (platform) do update ... returning` does both and still locks the row. The fetcher PR changes it.

### `items`, before and after

**List. Before:** the service opens the transaction, fetches keys, then cards. The filters live in `queries.sql`, with a second copy in `service/search`.

```go
err := db.WithUser(ctx, s.pool, func(tx pgx.Tx) error {
	keys, err := repo.ListItemIDs(ctx, tx, f)
	if err != nil {
		return err
	}

	if len(keys) > limit {
		keys = keys[:limit]
		page.NextCursor = encodeCursor(keys[limit-1])
	}

	page.Items, err = repo.Cards(ctx, tx, lo.Map(keys, func(k domain.Cursor, _ int) string { return k.ID }))

	return err
})
```

**After:** one call in the service. The filter carries the page, and the repository returns a `types.Page`.

```go
return s.items.List(ctx, f)
```

```go
package items

type Filter struct {
	Platforms    []string
	Author, Tag  string
	CollectionID string
	From, To     *time.Time
}

type ListFilter struct {
	types.BaseFilter
	Filter

	Statuses []string
	Opened   *bool
}
```

`ports.SearchParams` embeds the same `items.Filter`, so list, search, ask and MCP fill in one type. The repository turns it into SQL once:

```go
func Conds(f domain.Filter) listquery.Conds {
	var out listquery.Conds

	out.Add(len(f.Platforms) > 0, "d.platform = any(?)", f.Platforms)
	out.Add(f.Tag != "", "? = any(d.tags)", f.Tag)
	out.Add(f.From != nil, "d.saved_at >= ?", f.From)
	// author, folder and to follow the same form

	return out
}
```

The list query numbers the placeholders with a new exported `hybridsearch.Where`, around the code `Build` already uses.

### The base filter and paging

Every list embeds one base filter. A table adds only its own conditions:

```mermaid
flowchart LR
  base["types.BaseFilter<br/>limit, cursor or offset, oldest"] --> q["listquery.IDs<br/>active rows, order, page"]
  own["the table's own conditions"] --> q
  q --> page["types.Page of ids<br/>NextCursor, HasMore"]
  page --> rows["sqlc query by ids"]
```

```go
var table = listquery.Table{Name: "app.items", SortBy: "saved_at"}

func ListItemIDs(ctx context.Context, tx pgx.Tx, f domain.ListFilter) (*types.Page[string], error) {
	conds := Conds(f.Filter)
	conds.Add(len(f.Statuses) > 0, "d.status = any(?)", f.Statuses)
	conds.Add(f.Opened != nil, "(d.opened_at is not null) = ?", f.Opened)

	return listquery.IDs(ctx, tx, table, f.BaseFilter, conds)
}
```

| | Cursor | Offset |
| --- | --- | --- |
| The client sends | `next_cursor` from the last page | how many rows to skip |
| New rows while paging | No gaps or repeats | Rows shift, so one can repeat or go missing |
| Page 100 | As fast as page 1 | Slower with every page, because Postgres reads the skipped rows |
| Use it for | Anything a person scrolls, and exports | Small lists with page numbers |

Cursor is the default. Sending both is a 400. No endpoint takes an offset yet.

`listquery` picks the ids for one page, and a sqlc query reads the rows, so sqlc still checks the columns. The base filter suits a table with `id`, `record_status` and a time to sort by. Lists that return everything, such as folders, stay in sqlc until they need pages.

**Update a note. Before** (`service/items/service.go:158`): the service handles the transaction, the missing row, River's transaction and the re-read.

**After:**

```go
err := db.WithGroupTx(ctx, s.pool, func(ctx context.Context) (err error) {
	hasEmbedding, err := s.items.UpdateNote(ctx, id, note)
	if err != nil {
		return err
	}

	if hasEmbedding {
		if err := s.jobs.Insert(ctx, jobs.Reembed{UserID: userID, ItemIDs: []string{id}}, nil); err != nil {
			return err
		}
	}

	card, err = s.items.Card(ctx, id)

	return err
})
```

`UpdateNote` returns `ierr.CodeNotFound` by itself. The SQL drops its user condition where it had one:

```diff
 -- name: LockDeepenTargets :many
 select id, platform, depth, status
 from app.items
-where id = any(@ids::text[]) and user_id = @user_id and record_status = 'active'
+where id = any(@ids::text[]) and record_status = 'active'
 order by id
 for update;
```

The interface:

```go
type Repository interface {
	List(ctx context.Context, f ListFilter) (*types.Page[Card], error)
	Card(ctx context.Context, id string) (*Card, error)
	Cards(ctx context.Context, ids []string) ([]Card, error)
	Detail(ctx context.Context, id string) (*Detail, error)

	Insert(ctx context.Context, n NewItem) (inserted bool, err error)
	LockByURL(ctx context.Context, canonicalURL string) (*Existing, error)
	Fill(ctx context.Context, id string, c PostColumns, restore, requeue bool) (hasText bool, err error)
	LinkFolders(ctx context.Context, id string, folderIDs, names []string) error
	RequireFolder(ctx context.Context, id string) error

	UpdateNote(ctx context.Context, id, note string) (hasEmbedding bool, err error)
	Archive(ctx context.Context, id string) error
	SetRecordStatus(ctx context.Context, ids []string, from, to RecordStatus) (int, error)
	MoveToFolder(ctx context.Context, folderID string, ids []string) (int, error)
	AddReminders(ctx context.Context, itemIDs, reminderIDs []string, dueAt time.Time) (map[string]string, error)

	Open(ctx context.Context, id string) (*DeepenTarget, error)
	LockForDeepen(ctx context.Context, ids []string) ([]DeepenTarget, error)
	MarkDeepenQueued(ctx context.Context, id string) error
}
```

Any service may take another feature's repository interface, because repositories sit below services. That's how search and resurface get item cards today, only without the interface.

## 6. Decisions

Rows 72 (interfaces, factory, shared filters), 73 (transactions), 74 (RLS as the only user guard) and 77 (the base filter and paging) in the decision log of `docs/architecture.md`.

## 7. Plan

Every PR stands alone and leaves `main` working. All stay far below 100 changed files; the estimates include generated files.

| # | PR | Files | What it proves |
| --- | --- | --- | --- |
| 1 | `docs`: this document, rows 72 to 74, the layout rules, `AGENTS.md` | 4 | The rules are agreed before code |
| 2 | `feat(server)`: refuse a database role that skips RLS | 2 | Starting with the `postgres` URL fails, with `app_rw` it works |
| 3 | `refactor(server)`: the base filter and paging, plus `items.Filter` and `Conds` for list, search, ask and MCP | 20 | One copy of the filters and of paging; list returns the same rows as before |
| 4 | `feat(server)`: `WithTx`, the factory, and the 5 repositories that already have interfaces | 12 | Wiring works with no service change |
| 5 | `refactor(server)`: the items repository and `ports.JobQueue` | 22 | The hardest feature fits the shape. **Stop here and review** |
| 6 | search, ask and MCP | 18 | Readers share item lookups |
| 7 | resurface and Telegram | 18 | One service uses another feature's repository cleanly |
| 8 | imports | 10 | Bulk SQL fits |
| 9 | fetcher | 12 | Workers fit; the duplicate item queries go |
| 10 | pipeline | 8 | The savepoint inside a job fits |
| 11 | billing, quota, AI spend and ops | 20 | No service touches `dbgen` |
| 12 | Delete leftovers | 5 | No service runs its own query. No lint ban: services keep the pool for transactions (decision 79) |

PRs 5 to 11 each drop the `user_id` conditions from their own queries. PRs 2, 3 and 4 don't depend on each other. After 5, the order is free. If you stop after 5, nothing is half broken: the old functions and the new repositories work side by side.

**Tests.** The owner approved three: `Conds` with the list (filters and cursor against the local database, since sqlc stops checking it), `WithTx` (joins, rolls back, refuses another user), and the start-up check.

## 8. Found on the way

**The keyword search index is never used.** `items_search_idx` can't be used under RLS: Postgres must check the owner first, because the text-match operator isn't marked leakproof. With sequential scans turned off it still didn't choose it. As a role that skips RLS, the same search takes 0.1 ms with the index, against about 4 ms through `app_rw` for 18,000 saves. That's fine today, but every save pays to update an index nothing reads. It needs its own small PR: drop it, or keep it knowingly.

## 9. Questions the owner answered

The owner took each recommendation.

1. **Remove the 51 `user_id` conditions?** Recommended: yes, after the start-up check in PR 2 ships. The alternative is to keep them, and add them to the 37 queries that lack them.
2. **Let the list query leave sqlc?** Recommended: yes, so one filter serves list and search. The alternative is two copies and full build checks.
3. **Convert every feature, or stop after items?** Recommended: all of them, with a review after PR 5. A half-converted server has two styles to learn.
4. **Add the three tests in section 7?** Recommended: yes to all three. They cover the code that the build can't check.
5. **Drop `items_search_idx`?** Recommended: yes, in its own PR.

## How this was measured

PostgreSQL 17.12, the version in our local Supabase, in a separate database built by our own migrations and filled with made-up rows. It holds no real data. Each plan came from `explain (analyze, buffers)` on a prepared statement, logged in as `app_rw` with `app.user_id` set, and the second run was kept. Timings are from one laptop with everything in memory, so compare them with each other, not with production.
