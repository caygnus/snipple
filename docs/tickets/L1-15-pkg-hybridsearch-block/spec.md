---
id: L1-15
title: "`pkg/hybridsearch` block"
lane: lane-1-server-core
size_h: 1.25
waits_for: [A-GATE]
blocks: [L1-09, L1-14, L6-04, L6-06]
features: [F09, F06]
---

# L1-15: `pkg/hybridsearch` block

## Why

Keyword, vector and hybrid search over a user's rows is generic, so it lives in a block that builds SQL and knows nothing about Snipple. It must be safe against any user input and must never leak another owner's rows.

## What it must do

- Return SQL text and args only; never touch a connection. Stdlib and pgvector-go only.
- Keyword: each term is its own bind parameter, OR-ed as `plainto_tsquery(cfg, $a) || plainto_tsquery(cfg, $b) || …`. User text is never parsed as tsquery syntax. No terms → no keyword rows. Order `ts_rank_cd desc, sort desc`; score = rank.
- `Terms` first drops NUL bytes and invalid UTF-8 (Postgres refuses both as a text parameter), then splits on whitespace, at most 32 terms.
- Placeholders: the owner is always `$1`, then the terms in order, then the vector, then each `Cond`'s args in `Where` order.
- Zero `Pool` means 50 and zero `K` means 60; `Limit <= 0` is an error.
- Embedding: order by `v.vec <=> $vec`; score `1 - distance`; mode embedding with no vector → error.
- Hybrid: two CTEs of `Pool` (50) rows, `row_number()` ranks, `sum(1.0/(K + r))` with `K` 60, order `score desc, id`. No vector side → keyword order.
- Every CTE has the owner condition (docs and vecs), `DocScope` (the vector CTE joins the docs table) and every `Cond`, with `?` renumbered to `$n`.
- Identifiers come only from `Schema`, never from input.
- Hostile inputs (`'`, `a & b`, `foo:*`, `!x`, `a <-> b`, `\`, `)(`, `"; DROP`, `...`, 500 × `|`, a NUL byte `a\x00b`, invalid UTF-8 `\xff\xfe`) run without error.
- `textclean.Clean(s string) string` in its own stdlib-only package `server/pkg/textclean`: removes NUL bytes and invalid UTF-8. Search (L1-09) and Ask (Lane 6) run user input through it before it reaches Postgres or the AI; `pkg/hybridsearch` cannot import it (blocks import no other `pkg/*`), so `Terms` does the same two stdlib calls itself.
- Devanagari terms match with the `simple` config.
- `pg_test.go` creates and drops its own schema `hybridsearch_test`; it skips without `HYBRIDSEARCH_TEST_DATABASE_URL`.
- `README.md`: expected tables, scoping and filters, the RRF formula.

## Gives

- `Schema`, `Mode`, `Cond`, `Query` types.
- `(Schema).Build(q Query) (sql string, args []any, err error)` (rows `(id, score float8)`, best first).
- `Terms(text string) []string`; `func Module() fx.Option { return fx.Module("hybridsearch") }`.
- `textclean.Clean(s string) string` (`server/pkg/textclean`; used by L1-09 and Lane 6's Ask).

## Uses

- Repo skeleton, module stub and depguard rules from Phase A (A-01, A-07, A-11); local Supabase Postgres with pgvector for `pg_test.go`.

## Out of scope

- The Snipple schema, filters, fallback and the endpoint (L1-09); rerank (L1-10).

## Done when

`cd server && HYBRIDSEARCH_TEST_DATABASE_URL=postgresql://postgres:postgres@127.0.0.1:54322/postgres go test ./pkg/hybridsearch/ ./pkg/textclean/ -count=1` → `ok`.

## Read first

- Lane overview: [docs/plans/lane-1-server-core.md](../../plans/lane-1-server-core.md) (Review Focus 2 and 3)
- Plan: [plan.md](plan.md)
- Architecture ([docs/architecture.md](../../architecture.md)): "Blocks and layers", "Search", "Tenant isolation (applies to every component)"; decisions 8, 33, 46.
