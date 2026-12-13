# L1-15: `pkg/hybridsearch` block Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `pkg/hybridsearch` block

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-1-server-core.md](../../plans/lane-1-server-core.md) ("Global Constraints" apply to this ticket).

---

### L1-15: `pkg/hybridsearch` block

Depends on: A-GATE · Blocks: L1-09, L1-14 · Parallel with: L1-01, L1-03a, L1-03b · Size: 1.25 h · Features: F09, F06

**Files**
- Create: `server/pkg/hybridsearch/{builder.go,builder_test.go,pg_test.go}`, `server/pkg/textclean/{textclean.go,textclean_test.go,README.md}`
- Modify: `server/pkg/hybridsearch/module.go`, `server/pkg/hybridsearch/README.md` (tables it expects, how scoping and filters work, the RRF formula)

**Interfaces** (block; stdlib + pgvector-go; returns SQL text and args, never touches a connection)

```go
type Schema struct {
    Docs    string // e.g. "app.items"
    ID, Owner, TSV, Sort string        // "id", "user_id", "search_tsv", "saved_at"
    Vecs    string // e.g. "app.item_embeddings"
    VecDoc, VecOwner, Vec string       // "item_id", "user_id", "embedding"
    TSConfig string                    // "simple"
    DocScope string                    // static SQL over alias d always applied, e.g. "d.record_status = 'active'"
}
type Mode string // "keyword" | "embedding" | "hybrid"
type Cond struct{ SQL string; Args []any } // SQL over alias d (the docs table) with ? placeholders
type Query struct {
    Mode Mode; Text string; Vector []float32; Owner any
    Where []Cond; Limit int /* > 0, else error */; Pool int /* 0 means 50 */; K int /* 0 means 60 */
}
func (s Schema) Build(q Query) (sql string, args []any, err error) // rows: (id, score float8), best first
func Terms(text string) []string // strings.ToValidUTF8(text, "") and NUL bytes removed, then whitespace split; empty and punctuation-only dropped by the SQL; at most 32
func Module() fx.Option { return fx.Module("hybridsearch") }
```

```go
package textclean // server/pkg/textclean: stdlib only, no fx.Module (a pure function has nothing to provide)

// Clean removes NUL bytes and invalid UTF-8, which Postgres refuses in a text parameter.
func Clean(s string) string { return strings.ReplaceAll(strings.ToValidUTF8(s, ""), "\x00", "") }
```

`pkg/hybridsearch` may not import `pkg/textclean` (blocks import no other `pkg/*`), so `Terms` repeats the same two calls (name the duplication in the PR, no code comment).

- Placeholders: `$1` is always `Owner`; then the terms in order (`$2` …); then the vector (keyword-less embedding mode: `$2`); then each `Cond`'s args in `Where` order. `Limit`, `Pool` and `K` are written as integer literals (they are ints, never user text).

- Keyword: each term is its own bind parameter; the tsquery is `(plainto_tsquery(cfg, $a) || plainto_tsquery(cfg, $b) || …)`: OR of terms like legacy `store.keyword_search`, and user text is never parsed as tsquery syntax. No terms → keyword part returns no rows. Order `ts_rank_cd(tsv, q) desc, sort desc`; score = rank.
- Embedding: `order by v.vec <=> $vec`; score `1 - distance`; `Vector == nil` with mode embedding → error.
- Hybrid: two CTEs of `Pool` rows each, `row_number()` ranks, `sum(1.0/(K + r))` grouped by id, `order by score desc, id`; an empty vector side gives keyword order (legacy `hybrid` with no embeddings).
- Every CTE has `d.<Owner> = $owner` (and `v.<VecOwner> = $owner`), `DocScope` (the vector CTE joins the docs table so it applies there too) plus every `Cond` (placeholders renumbered); identifiers come only from `Schema`, never from input.

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR):
  - `builder_test.go` (no DB): `TestBuildKeywordParams` (`"ramen tokyo"` → SQL contains `plainto_tsquery('simple', $2) || plainto_tsquery('simple', $3)` and args hold the terms verbatim); `TestBuildRenumbersConds` (two `Cond`s with `?` → `$n` in order); `TestTermsCap` (40 words → 32); `TestTermsCleans` (`Terms("a\x00b \xff\xfe c")` → `["ab", "c"]`); `TestBuildDefaults` (`Pool: 0, K: 0` hybrid → SQL has `limit 50` and `60 + r`; `Limit: 0` → error); `TestBuildEmbeddingParams` (mode embedding, two `Cond`s → owner `$1`, vector `$2`, conds `$3`, `$4`); `textclean_test.go` `TestClean` (`"a\x00b"` → `"ab"`; `"ok \xff\xfeपोहे"` → `"ok पोहे"`; valid text unchanged); `TestBuildHybridShape` (golden SQL with `limit 50` twice and `1.0 / (60 + r)`).
  - `pg_test.go` (skips without `HYBRIDSEARCH_TEST_DATABASE_URL`; CI points it at the local Supabase owner URL and the test creates and drops its own schema `hybridsearch_test` with a docs and a vecs table, so no Snipple tables are used): `TestKeywordHostileInput` (each of `'`, `a & b`, `foo:*`, `!x`, `a <-> b`, `\`, `)(`, `"; DROP`, `...`, 500 × `|`, `a\x00b`, `\xff\xfe` executes without error); `TestKeywordOrSemantics` ("stripe ramen" finds both docs); `TestKeywordDevanagari` ("पाककृती" finds "मराठी पाककृती पोहे"); `TestHybridRRF` (a doc first in keyword and third in vectors outranks one only in vectors; ids unique; ≤ limit); `TestOwnerScoped` (owner B's matching doc never returned for owner A in any mode); `TestDocScopeApplied` (a doc excluded by `DocScope` never returned in any mode, including the vector side).
- [ ] Step 2: FAIL. Step 3: implement. Step 4: `go test ./pkg/hybridsearch/ ./pkg/textclean/` → PASS; depguard clean.

**Done when:** `cd server && HYBRIDSEARCH_TEST_DATABASE_URL=postgresql://postgres:postgres@127.0.0.1:54322/postgres go test ./pkg/hybridsearch/ ./pkg/textclean/ -count=1` → `ok`.
