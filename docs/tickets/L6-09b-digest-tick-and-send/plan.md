# L6-09b: Digest tick and send Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Digest tick and send (hourly periodic job and the two digest workers)

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-6-find-resurface.md](../../plans/lane-6-find-resurface.md) ("Global Constraints" apply to this ticket).

---

### L6-09b: Digest tick and send
Split from L6-09. Depends on: L6-09a, L6-08b · Blocks: L6-11 · Parallel with: L6-02a … L6-06, L6-09c · Size: 1.75 h · Features: F13

**Files:** create `server/internal/service/resurface/{digest.go,digest_worker.go}`; modify `server/internal/service/resurface/{digest_test.go,queries.sql,module.go}`; regenerate `dbgen/`.

**Interfaces:**
- Consumes `pick`, `parseWeights`, `seedFor` and `DigestCandidates` from L6-09a; `pushAll`, `pushMessage` and the notifier from L6-08b; `app.users_due_for_digest` from L6-01.
- `type hourly struct{}` with `Next(t time.Time) time.Time { return t.Truncate(time.Hour).Add(time.Hour) }`. `module.go` provides the periodic job as a slice, the shape Phase A pins: `fx.Provide(fx.Annotate(func() []*river.PeriodicJob { return []*river.PeriodicJob{river.NewPeriodicJob(hourly{}, func() (river.JobArgs, *river.InsertOpts) { return jobs.DigestTick{}, nil }, nil)} }, fx.ResultTags(`group:"periodic,flatten"`)))`. A single `*river.PeriodicJob`, or the group without `flatten`, would be silently ignored.
- `DigestTickWorker{pool *pgxpool.Pool; now func() time.Time; logger *zap.Logger}` (`now` defaults to `time.Now`; tests set it):
  1. Inside `db.WithSystem`: `select app.users_due_for_digest($1)` with `$1 = w.now()`.
  2. Get the client with `river.ClientFromContext[pgx.Tx](ctx)` (avoids an fx cycle) and call `InsertManyTx` of `jobs.WeeklyDigest{UserID}`, each with `&river.InsertOpts{UniqueOpts: river.UniqueOpts{ByArgs: true, ByPeriod: time.Hour}}`. This replaces A-07's `ByState` list for these inserts on purpose: within the hour, a completed `weekly_digest` also counts, so a second tick can't send twice.
  3. Log `digest_tick` with `due`.
- `WeeklyDigestWorker{n *notifier; pool *pgxpool.Pool; now func() time.Time; logger *zap.Logger}`. No network call runs inside a transaction; every state change commits on its own, so a returned error never rolls back what was already sent:
  1. `db.WithUser` tx 1, committed before any send: query `RecentDigest` (`select id, item_ids, channels from app.digest_events where sent_at > @now::timestamptz - interval '6 days' order by sent_at desc limit 1`); found → reuse it (retry path). Otherwise `DigestCandidates(@now)`, then `pick(cands, now, parseWeights(w.n.an.FlagString(ctx, "digest_weights", userID, "2,1,2")), seedFor(now, userID), 5)`. 0 picks → log `digest_skipped`, return nil. Else `InsertDigest` (the `id` is `types.GenerateUIDWithPrefix(types.PrefixDigest)`; `insert into app.digest_events (id, user_id, item_ids) values (@id, app.current_user_id(), @item_ids) returning id, channels`). Then query `DigestItems` (`select id, title, url from app.items where id = any(@ids) and record_status = 'active'`), ordered in Go by `item_ids`.
  2. Copy: `count := len(items)`; `head := fmt.Sprintf("%d things you saved and forgot", count)`, or `"1 thing you saved and forgot"` when `count == 1`; `body := first + " and " + strconv.Itoa(count-1) + " more"`, or `first` when `count == 1`; any null title reads `A saved post`.
  3. If `"push"` is not in `channels`: `delivered, pushErr := w.n.pushAll(ctx, userID, pushMessage("digest", digestID, head, body, "snipple://digest/"+digestID.String()))`. `delivered > 0` → `AddDigestChannel` (`update app.digest_events set channels = array_append(channels, @ch) where id = @id and not (@ch = any(channels))`) with `push`, in its own `WithUser`.
  4. If `"telegram"` is not in `channels` (sent even when `pushErr != nil`): `sent, tgErr := w.n.tg.SendToUser(ctx, userID, head + ":\n\n1. <title>\n<url>\n\n2. …")`; `sent` → `AddDigestChannel` with `telegram`, in its own `WithUser`.
  5. `err := errors.Join(pushErr, tgErr)`. `err != nil` and `job.Attempt < job.MaxAttempts` → return `err` (River retries; Phase A sets `MaxAttempts` 5 for `weekly_digest`). On the last attempt → log `digest_send_failed` at error level and return nil.
  6. If `channels` was empty when this run started and is non-empty now → `w.n.an.Track(ctx, userID, "digest_sent", map[string]any{"item_count": count, "channels": channels})`. Nothing delivered and no error (no device, Telegram not linked) → the row stays with `channels = {}` and no event; L6-09c's digest screen still shows it. Log `digest_sent` with `digest_id`, `items`, `push_delivered` and `telegram`.

- [ ] **Step 1: Failing tests** (`now` fixed at `2026-12-13T03:30Z`, the L6-01 fixture's due moment; FCM `httptest` and `FakeTelegram` as in L6-08b; fake PostHog where named):
  - `TestDigestFiresEndToEnd`: a user due at that `now` (timezone `Asia/Kolkata`, `digest_dow 0`, `digest_hour 9`) with 5 processed items saved 30 days before it; run the tick worker → `rivertest.RequireInserted` finds `jobs.WeeklyDigest{UserID}`. Run that worker → one `digest_events` row with 3 ≤ `len(item_ids)` ≤ 5 and `channels = {push,telegram}`; 1 FCM call with `data.link = "snipple://digest/<id>"` and title `"<n> things you saved and forgot"`; 1 Telegram message starting with the same heading and containing each picked item's fixture `url`; fake PostHog got `digest_sent {item_count: n, channels: [push, telegram]}` once.
  - `TestWeeklyDigestRetryNoSecondTelegram`: run 1 with FCM 503 and Telegram OK → non-nil error, and as owner the row is committed with `channels = {telegram}`; run 2 with FCM OK → nil error, still 1 row, `channels = {telegram,push}`, 1 Telegram message in total, FCM called twice, and `digest_sent` tracked once (in run 1).
  - `TestDigestNoChannels`: no devices and FakeTelegram returning `sent = false` → nil error, one row with `channels = {}`, no `digest_sent` event. A single pick → push body is that item's title alone and the heading reads `1 thing you saved and forgot`.
  - `TestDigestTickUniquePerHour`: run the tick twice in the same hour → one `weekly_digest` job.
  - `TestHourlyNext`: `Next(10:17)` = `11:00`.
- [ ] **Step 2:** FAIL. **Step 3:** Implement and register both workers plus the periodic job in `module.go`. **Step 4:** `cd server && go test ./internal/service/resurface/ -count=1` → PASS; `go test ./cmd/snipple/ -run TestModesResolve` → PASS. Do not run `TestWorkerPeriodicKinds` here: it stays red until every lane merges (C-01 and C-02 run it).

**Done when:** `cd server && go test ./internal/service/resurface/ -run 'DigestFiresEndToEnd|WeeklyDigestRetryNoSecondTelegram|DigestNoChannels|DigestTickUniquePerHour|HourlyNext' -count=1` → `ok`.
