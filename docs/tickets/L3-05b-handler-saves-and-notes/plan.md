# L3-05b: Message handler: saves, notes, panic recovery Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Message handler: saves, notes, panic recovery

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-3-telegram-legacy.md](../../plans/lane-3-telegram-legacy.md) ("Global Constraints" apply to this ticket).

---

### L3-05b: Message handler: saves, notes, panic recovery (split from L3-05)

Depends on: L3-04, L3-05a · Blocks: L3-06, L3-07a · Parallel with: L3-03a, L3-03b, L3-08 · Size: 1.5 h · Features: F01

**Files**
- Modify `server/internal/service/telegram/handler.go`, `server/internal/service/telegram/handler_test.go` (created in L3-05a).
- Modify `server/internal/repository/postgres/telegram/queries.sql` (add `LastItem` and `AppendNote`).

**Interfaces**
- Consumes `Handler`, `Incoming` and `Handle` from L3-05a, and `extractURLs` from L3-04.
- Queries:
  - `LastItem :one`: `select id, coalesce(title, url)::text as title from app.items where record_status = 'active' order by saved_at desc, id desc limit 1`. The `::text` makes sqlc type `Title` as `string` (a bare `coalesce` can come out as `interface{}`); row `LastItemRow{ID string; Title string}`. This is the user's newest active save from any source, matching legacy `last_id` (README D12). An archived item is never a target.
  - `AppendNote :exec`: `update app.items set note = left(case when coalesce(note,'') = '' then @note::text else note || E'\n' || @note::text end, 5000), updated_at = now() where id = @id and record_status = 'active'` → `AppendNote(ctx, arg AppendNoteParams{Note string; ID string}) error`. `left(…, 5000)` keeps a chain of notes inside the 5000-character cap that `updateItem` enforces (A-03).

**Decision order** in `Handle` (steps 1-4 are L3-05a):

5. URLs present → call `progress()`, then for each URL in order:
   - `reg.Parse(u)` (`*sources.Registry`, A-08) fails → `"Can't save that link: <url>"`. The platform and canonical form are `SaveURL`'s job; the handler only screens out links that can't be saved.
   - Otherwise `saver.SaveURL(ctx, uid, ports.SaveRequest{Post: sources.SavedPost{URL: u}, Source: "telegram"})`. The reply is:
     - `Duplicate && !Requeued` → `"Already saved: <Title or url>"`.
     - `Requeued` → `"Trying again: <url>"`.
     - New → `"Saved: <url>"`.
     - Error → `"Something went wrong saving <url>, try again"`, logged as `telegram_save_failed` with `user_id` and the redacted error. One bad link never loses the rest.
   - Replies are joined with `"\n\n"`.
6. Plain text → `LastItem`.
   - None → `"No saves yet. Send me a link first."`
   - Otherwise `AppendNote`, and in the same transaction `rc.InsertTx(ctx, tx, jobs.Reembed{UserID: uid, ItemIDs: []string{id}}, nil)`, because the note is part of the embedded text (architecture pipeline step 5). Reply `"Note added to: <title>"`.
7. A `recover` around steps 3-6 turns a panic into `"Something went wrong saving that, try again"`, but only once the chat resolved to a user. Strangers never get it. Log `telegram_update_failed`, and call `CaptureError(ctx, err, {"component": "telegram_handler"})`.

- [ ] **Step 1: proposed tests** (written only when asked, each justified in the PR) (`testdb`, `portstest.FakeSaver`, `portstest.FakeSearcher`, set up as in L3-05a; user A linked to chat 42). A `FakeSaver` with no `ErrFor` entry returns a zero `ports.SaveResult` (a new save). Ported cases keep the legacy names:
  - `TestSavesEveryLinkInAMessage`: `saver.Calls` records `Post.URL` values `[a.com/1, b.com/2, c.com/3]`, each with `Source == "telegram"` and every other `Post` field empty; the reply is `"Saved: https://a.com/1\n\nSaved: https://b.com/2\n\nSaved: https://c.com/3"`; `progress` was called once.
  - `TestDuplicateReply`: A-07's `FakeSaver` has no result field, so this test uses a local `stubSaver{res ports.SaveResult}` (`handler_test.go`, implements `ports.ItemSaver`) with `res = SaveResult{Duplicate: true, Title: "Thing"}` → `"Already saved: Thing"`.
  - `TestOneBadLinkDoesNotStopTheOthers`: `FakeSaver{ErrFor: map[string]error{"https://bad.com/x": errors.New("boom")}}` → `"Something went wrong saving https://bad.com/x, try again\n\nSaved: https://good.com/y"`.
  - `TestUnsaveableLink`: `http://localhost:8080/x` → `"Can't save that link: http://localhost:8080/x"` and 0 saver calls.
  - `TestPlainTextBecomesNoteOnLastSave`: an item titled `Thing` → `"Note added to: Thing"`. The note is `"from the podcast"`; a second note gives `"from the podcast\nsecond"`; a `reembed` job is inserted. A 6000-character note leaves the stored note at exactly 5000 characters.
  - `TestNoteWithoutSaves` → contains `"No saves yet"`.
  - `TestPanicRepliesOnlyToLinked`: `FakeSaver{PanicOn: "https://a.com/boom"}`, message `https://a.com/boom` → linked chat gets `"Something went wrong saving that, try again"`; an unlinked chat gets `linkText`; `recTracker.Errors` has one entry `{"component": "telegram_handler"}` (from the linked chat only).
  - `TestIsolationNoteOnlyOwnItems`: B has a newer item than A → A's note lands on A's item.
  - `TestArchivedNewestItemSkippedForNote`: A has item `Old` (active) and a newer item `New` (archived) → `"Note added to: Old"`, and `New`'s note is unchanged. If every item is archived → `"No saves yet. Send me a link first."`
- [ ] **Step 2:** `go test ./internal/service/telegram/ -run 'Saves|Duplicate|Bad|Unsaveable|Note|Panic|Isolation|Archived' -count=1` → FAIL.
- [ ] **Step 3:** Implement. **Step 4:** PASS.

**Done when:** `cd server && go test ./internal/service/telegram/ -run 'Saves|Duplicate|Bad|Unsaveable|Note|Panic|Isolation|Archived' -count=1` passes.
