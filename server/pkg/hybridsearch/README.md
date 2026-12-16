# pkg/hybridsearch

Keyword, vector and hybrid search over a user's rows. A block: stdlib and `samber/lo` only (the vector goes in as a `[1,2,3]` text parameter cast to `vector`, so it needs no pgvector-go), no Snipple code, no other block. `Schema.Build(Query)` returns SQL text and args and never touches a connection; the caller runs them. Rows are `(id, score float8)`, best first.

## Tables it expects

| Schema field | Meaning | Snipple example |
| --- | --- | --- |
| `Docs`, `ID`, `Owner`, `TSV`, `Sort` | the documents table, its id, owner column, `tsvector` column and a tiebreak sort column | `app.items`, `id`, `user_id`, `search_tsv`, `saved_at` |
| `Vecs`, `VecDoc`, `VecOwner`, `Vec` | one embedding row per document: its table, the document id, the owner column and the `vector` column | `app.item_embeddings`, `item_id`, `user_id`, `embedding` |
| `TSConfig` | text search config, `simple` so Devanagari terms match | `simple` |
| `DocScope` | static SQL over alias `d`, always applied | `d.record_status = 'active'` |

Identifiers come only from `Schema`, never from input. Keyword mode needs only the docs fields.

## Scoping and filters

- `$1` is always `Query.Owner`, then the terms in order, then the vector, then each `Cond`'s args in `Where` order. `Limit`, `Pool` and `K` are integer literals.
- Every query filters `d.<Owner> = $1`; the vector side also filters `v.<VecOwner> = $1` and joins the docs table, so `DocScope` and every `Cond` apply there too.
- A `Cond` is SQL over alias `d` with `?` for each arg; `?` is renumbered to `$n`. `Where` numbers a list of conditions the same way for a query of your own. A `?` count that differs from `len(Args)` is an error, and a literal `?` (a jsonb operator) must be avoided.
- `Terms` drops NUL bytes and invalid UTF-8, splits on whitespace and keeps at most 32 terms. Each term is its own bind parameter in `plainto_tsquery(cfg, $n) || ...`, so user text is never parsed as tsquery syntax. No terms means no keyword rows.

## Modes

- `keyword`: order `ts_rank_cd desc, sort desc`; score is the rank.
- `embedding`: order by `vec <=> $vec`; score `1 - distance`; no vector is an error.
- `hybrid`: reciprocal rank fusion over a keyword CTE and a vector CTE of `Pool` rows each (0 means 50). With rank `r` in each, `score = sum(1.0 / (K + r))` (`K` 0 means 60), grouped by id, ordered `score desc, id`. With no vector it is the keyword query.

`Limit <= 0` is an error.
