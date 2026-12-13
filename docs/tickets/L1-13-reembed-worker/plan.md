# L1-13: Reembed worker Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Reembed worker

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-1-server-core.md](../../plans/lane-1-server-core.md) ("Global Constraints" apply to this ticket).

---

### L1-13: Reembed worker

Depends on: L1-08a · Blocks: L1-14 · Size: 0.5 h · Features: F09

**Files**
- Create: `server/internal/service/pipeline/reembed.go`, `server/internal/service/pipeline/reembed_test.go`
- Modify: `server/internal/app/services.go`, `server/internal/repository/postgres/pipeline/queries.sql`

**Interfaces**
- `reembedWorker` (`jobs.Reembed`): `ItemIDs` empty = all the user's active items with `understood_depth is not null` (given ids: active only); batches of 64: read `EmbedText` fields (`WithUser`), `Embed(texts, "document")`, upsert (with the item's `user_id`, composite FK) with the current `MODEL_EMBED`. Missing ids skipped. `AIUnavailableError` → `JobSnooze`; other errors → River retry (upserts already done stay done).

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR): `TestReembedOne` (note changed → new vector differs, model updated); `TestReembedAllBatches` (130 items → 3 `Embed` calls); `TestReembedSnoozes`; `TestArchivedNotReembedded`; `TestIsolationReembed` (`{UserID: A, ItemIDs: [B's]}` → B's vector untouched).
- [ ] Step 2: FAIL. Step 3: implement. Step 4: PASS.

**Done when:** `cd server && go test ./internal/service/pipeline/ -run Reembed -count=1` → `ok`.
