# L3-08: `telegram_item_ready` worker ("ready" reply with related saves) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `telegram_item_ready` worker ("ready" reply with related saves)

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-3-telegram-legacy.md](../../plans/lane-3-telegram-legacy.md) ("Global Constraints" apply to this ticket).

---

### L3-08: `telegram_item_ready` worker ("ready" reply with related saves)

Depends on: L3-03a, L3-03b · Blocks: L3-10 · Parallel with: L3-05a, L3-05b, L3-06, L3-07a, L3-07b, L3-09 · Size: 2 h · Features: F01, F14

**Files**
- Create `server/internal/service/telegram/ready.go`, `server/internal/service/telegram/ready_test.go`.
- Modify `server/internal/repository/postgres/telegram/queries.sql`: `-- name: ItemForReply :one` `select id, url, coalesce(title, '')::text as title, coalesce(summary, '')::text as summary, tags, status, coalesce(error, '')::text as error, (processed_at is not null)::boolean as processed from app.items where id = @id and record_status = 'active';` → `ItemForReplyRow{ID string; Url string; Title string; Summary string; Tags []string; Status string; Error string; Processed bool}`. The casts keep every field a plain Go type, so tests build rows by hand without `pgtype`. (`url`, `tags` and `status` are `not null`, A-04.)
- Modify `server/internal/app/services.go` (an `app.WorkerReg` returned from `provideWorkers`).

**Interfaces**
- `type readyWorker struct { river.WorkerDefaults[jobs.TelegramItemReady]; ... }`.
- `Work(ctx, job *river.Job[jobs.TelegramItemReady]) error`:
  - `ItemForReply` inside `WithUser(args.UserID)`. No row (deleted, or another user's id) → return nil.
  - Build the text with `readyText`, then `SendToUser`.
  - `sent == false` → nil.
  - An error → return it. River retries, and `jobs.TelegramItemReady` already sets `MaxAttempts` 5 (A-07), so a stale "ready" reply is dropped without extra code.
- `readyText(it dbgen.ItemForReplyRow, related []items.Card) string`. Every link comes from DB rows, never from model text. "title or url" is `it.Title` when not empty, else `it.Url`.
  - `cardLabel(c items.Card) string` returns the card's title when set and not empty, else `c.URL`. It is the only code that reads `ItemCard.Title`, typed as A-03 generates it; the tests' `card(title, url string) items.Card` helper is the only other place.
  - `Work` calls `related, err := searcher.Related(ctx, uid, itemID, 3)` only when `it.Status == "ready"`; every other status passes `nil`.
  - `ready`: `<title or url>\n<summary>\n#tag1 #tag2`. Empty lines are dropped; spaces in tags become `_`. Then, when `related` is not empty, add `"\n\nRelated:\n"` and `"n. " + cardLabel(c) + "\n" + c.URL` lines joined with `\n`. When `Related` errors, the reply goes without the related part and `telegram_related_failed` is logged with `user_id`, `item_id` and the error.
  - `blocked`: the `ready` body without any `Related:` section when a title exists, else `<url>` alone (Lane 2 enqueues this job for a text-less block too), then `"\n\nCouldn't download the post itself, so it's searchable by its link and caption. Reply with a note to add context."`
  - `failed` with `Processed == false` (Lane 2 ended it at fetch: gone, private, unsupported URL, or 3 attempts used; Lane 2 enqueues this job): `"Couldn't fetch <url>: <error, first 200 runes>. The post may be deleted, private or unsupported. The link is kept; reply with a note to add context."`
  - `failed` with `Processed == true` (Lane 1): `"Saved <url>, but could not read it: <error, first 200 runes>. To add context, reply with a note."` This is legacy's wording plus the URL, since the reply now arrives later.
  - `over_quota`: `"Saved <url>, but you've used this month's processing allowance, so it isn't summarised yet. It will be when your allowance resets or you upgrade."`
  - `needs_retry` (Lane 1 enqueues this job for it too): `"Saved <url>, but couldn't summarise it yet. It's searchable by its caption; send it again to retry."` Sending the same link again requeues it, per the lifecycle row `failed`/`needs_retry`/`blocked` → `queued`.
  - Any other status (`queued`, `fetching`, `processing`) → no message, return nil.

- [ ] **Step 1: proposed tests** (written only when asked, each justified in the PR) (`testdb` items inserted as owner; `relatedStub{cards []items.Card; err error; calls int}` in `ready_test.go`, implementing `ports.Searcher` with `Search` returning an empty result and `Related` returning `cards, err`; `telegramtest`; pure `readyText` cases build `dbgen.ItemForReplyRow` literals):
  - `TestReadyReplyFormat`: title `T`, summary `S`, tags `{recipe, quick dinner}`, 2 related cards → exactly `"T\nS\n#recipe #quick_dinner\n\nRelated:\n1. R1\nhttps://r/1\n2. R2\nhttps://r/2"`.
  - `TestReadyNoRelated`: no `Related:` section.
  - `TestReadyRelatedErrorStillSends`: `relatedStub{err: errors.New("boom")}` → the reply is sent without `Related:`, `Work` returns nil, and one `telegram_related_failed` entry is logged.
  - `TestReadyBlocked` (also asserts `relatedStub.calls == 0` and no `Related:`), `TestReadyBlockedNoText` (no title → `"<url>\n\nCouldn't download…"`), `TestReadyFailed`, `TestReadyFetchFailed` (`Processed == false`, error `gone` → the "Couldn't fetch" text containing `gone`), `TestReadyOverQuota`, `TestReadyNeedsRetry`: exact texts as above.
  - `TestReadyProcessingSendsNothing`: status `processing` → 0 sends, nil error.
  - `TestReadyUnlinkedUserNoError`: nil error and 0 requests.
  - `TestReadySendErrorRetries`: the fake returns 500 → `Work` returns a non-nil error.
  - `TestIsolationReadyOtherUsersItem`: args `{UserID: A, ItemID: B's item}` → 0 sends, nil error.
  - `TestArchivedItemNoReadyReply`: a `ready` item archived before the job runs → 0 sends, nil error.
- [ ] **Step 2:** `go test ./internal/service/telegram/ -run 'Ready|Isolation|Archived' -count=1` → FAIL.
- [ ] **Step 3:** Implement. **Step 4:** PASS.

**Done when:** the Step 2 command passes.
