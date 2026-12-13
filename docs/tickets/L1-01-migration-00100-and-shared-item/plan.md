# L1-01: Migration 00100 and shared item cards Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Migration 00100 and shared item cards

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-1-server-core.md](../../plans/lane-1-server-core.md) ("Global Constraints" apply to this ticket).

---

### L1-01: Migration 00100 and shared item cards

Depends on: A-GATE · Blocks: L1-02, L1-05, L1-09, L1-14 · Parallel with: L1-03a, L1-03b, L1-15 · Size: 0.75 h · Features: F05, F09

**Files**
- Create: `server/internal/db/migrations/00100_lane1_pipeline_steps.sql`, `server/internal/service/items/cards.go`, `server/internal/service/items/cards_test.go`
- Modify: `server/internal/repository/postgres/items/queries.sql` (replace `Ping`)

**Interfaces**
- Produces: columns `app.items.saves_charged_at timestamptz`, `app.items.audio_charged_at timestamptz`, `app.items.understood_depth text check (understood_depth in ('text','full'))` in one `alter table` (additive; `-- +goose Down` drops exactly these). The migration has no function bodies; any PL/pgSQL added to this block later goes between `-- +goose StatementBegin` / `-- +goose StatementEnd`. The OR-keyword tsquery lives in `pkg/hybridsearch` (L1-15), not in a SQL function.
- Produces: `items.Cards(ctx context.Context, tx pgx.Tx, ids []string) ([]items.Card, error)` (order of `ids` kept; ids not visible to the user dropped; `author` object built from `author_name/handle/url/ext_id/avatar_url` as `{name, handle, url, id, avatar_url}`, omitted when all five are null; `kind` from `kind`; `sensitive` from `sensitive`, always present; `source_gone_at` from `source_gone_at`, key omitted when null). Used by `search`, `export`, `Related`, every items handler.

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR) in `cards_test.go`: `TestArchivedNotInCards` (archived id dropped); `TestCardsKeepsOrder` (3 items for user A; `Cards([c, a, b])` returns ids in that order with `tags == []string{}` never nil); `TestCardsDropsUnknown` (`Cards([a, random])` → 1 card); `TestCardsAuthor` (`author_handle` only → `author = {handle}`; `author_ext_id = "6582536342634676230"` only → `author = {id: "6582536342634676230"}` as a JSON string; none → no `author` key in JSON); `TestCardsSourceFlags` (`sensitive = true`, `kind = 'video'` → card `sensitive: true`, `kind: "video"`; `source_gone_at = '2026-12-01T00:00Z'` → card `source_gone_at` equals that time; defaults → `sensitive: false` present, no `kind` key, no `source_gone_at` key).
- [ ] Step 2: `cd server && go test ./internal/service/items/ -run Cards` → FAIL.
- [ ] Step 3: write the migration, `CardsByIDs :many` (`where id = any(@ids::text[]) and record_status = 'active'`), the mapping; `bun run --cwd server gen`.
- [ ] Step 4: `bun run db:reset && go test ./internal/service/items/ -run Cards` → PASS; `go test ./internal/db/ -run RLS` still PASS.

**Done when:** `cd server && go test ./internal/service/items/ -run Cards -count=1` → `ok`.
