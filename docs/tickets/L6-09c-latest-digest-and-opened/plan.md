# L6-09c: Latest digest and opened Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Latest digest and opened (`getLatestDigest`, `markDigestOpened`)

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-6-find-resurface.md](../../plans/lane-6-find-resurface.md) ("Global Constraints" apply to this ticket).

---

### L6-09c: Latest digest and opened
Split from L6-09. Depends on: L6-08a · Blocks: L6-11 · Parallel with: L6-02a … L6-06, L6-09a, L6-09b · Size: 0.5 h · Features: F13

**Files:** modify `server/internal/service/resurface/digest_test.go`, `server/internal/api/v1/resurface/handlers.go`, `server/internal/repository/postgres/resurface/queries.sql` (create `digest_test.go` if L6-09a hasn't merged yet).

**Interfaces:** `resurface.NewHandlers(pool, rc, an, logger)` (L6-08a) also sets `GetLatestDigest` and `MarkDigestOpened`. Tests insert `digest_events` rows directly as owner (the digest worker is L6-09b).

- Handlers added:
  - `GetLatestDigest`: query `LatestDigest` (`select id, sent_at, item_ids from app.digest_events order by sent_at desc limit 1`); none → 404; else `items.Cards(ctx, tx, item_ids)` (L1-01) in the same tx, which keeps `item_ids` order and drops items no longer active.
  - `MarkDigestOpened`: query `MarkDigestOpened :one`:
    ```sql
    with prev as (select id, opened_at from app.digest_events where id = @id for update)
    update app.digest_events d set opened_at = coalesce(prev.opened_at, now())
    from prev where d.id = prev.id
    returning (prev.opened_at is null)::bool as first_open, d.sent_at;
    ```
    `pgx.ErrNoRows` (unknown or another user's digest) → 404; else 204. `first_open` → `an.Track(ctx, user, "digest_opened", map[string]any{})`. Logs `digest_opened` with `digest_id` and `hours_after_send` (from `sent_at`).

- [ ] **Step 1: proposed tests (written only when asked, each justified in the PR):**
  - `TestGetLatestDigestAndOpened`: `getLatestDigest` → 200 with cards in order. Mark opened twice → 204 both times, `opened_at` is unchanged after the first, and the fake PostHog server (`analytics.New` against an `httptest` server, as in L1-02) got exactly one `digest_opened` with props `{}`. B's digest id → 404 (`TestDigestIsolation`). With no digest → 404.
  - `TestArchivedItemDroppedFromLatestDigest`: an item archived after a digest was sent is dropped from `getLatestDigest`'s cards.
- [ ] **Step 2:** `cd server && go tool sqlc generate && go test ./internal/service/resurface/ -run 'GetLatestDigest|DigestIsolation|ArchivedItemDropped' -count=1` → FAIL. **Step 3:** Implement. **Step 4:** Run again → PASS.

**Done when:** `cd server && go test ./internal/service/resurface/ -run 'GetLatestDigest|DigestIsolation|ArchivedItemDropped' -count=1` → `ok`.
