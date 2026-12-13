# L2-13a: `fetch_item` worker: fetcher path and outcomes Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `fetch_item` worker: fetcher path and outcomes

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-2-fetcher-import.md](../../plans/lane-2-fetcher-import.md) ("Global Constraints" apply to this ticket).

---

### L2-13a: `fetch_item` worker: fetcher path and outcomes
Split from L2-13 (part 1 of 3). Depends on: L2-01, L2-07, L2-12, L2-16 · Blocks: L2-13b, L2-13c, L2-14 · Parallel with: L2-02…L2-06, L2-11 · Size: 2.25 h · Features: F02

**Files** Create `server/internal/service/fetcher/{worker.go,worker_test.go}`, `server/internal/repository/postgres/fetcher/queries.sql`.

**Interfaces:** `FetchWorker{river.WorkerDefaults[jobs.FetchItem]; GapFor func(slug string) fetch.Gap; pool *pgxpool.Pool; client *fetch.Client; reg *sources.Registry; pacing *Pacing; hc *http.Client; an *analytics.Client; logger *zap.Logger}`, with a 6 min timeout, built by `NewFetchWorker(pool *pgxpool.Pool, client *fetch.Client, reg *sources.Registry, pacing *Pacing, hc *http.Client, an *analytics.Client, logger *zap.Logger) *FetchWorker` (exported: L2-14's module and L2-15's lane test call it). `GapFor` is nil in production, which means `policyGap`; tests set it to `func(string) fetch.Gap { return fetch.Gap{Max: time.Nanosecond} }`, which is not the zero `Gap`, so the table is used and pauses still apply, but is not serial and waits at most 1 ns. Per-call timeouts come from `fetch.Client` (L2-01); the worker sets none. Helpers that read capabilities by type assertion:
- `policyGap(slug) fetch.Gap`: from `FetchPolicy.Pace()` with `Serial: true`, else the zero `Gap`
- `hasMedia(slug) bool`: `Info.HasMedia`, false for unknown slugs
- `mapper(slug) (sources.FetchMapper, bool)`: the adapter's `FetchMapper` (L2-16, A-08), found by type assertion on the registry's adapter.
- `writePost(tx, item, p sources.SavedPost)`: the one place both paths write a post. It follows A-04's mapping (Global Constraints) and fills only empty columns (`coalesce`; `source_tags` only when `{}`; `sensitive` only from false to true; `text_partial` only together with the `caption` it describes). A value the user's client sent (a title, a language) is never overwritten by a fetch.

`Work`:
1. **Load.** `WithUser(UserID)`: read the active items in `ItemIDs`. None found → nil. Another user's ids and archived items are no-ops. Items whose status is not `queued` or `fetching` were finished by an earlier run: drop them; none left → nil. This check comes before pacing, so a finished re-run never takes a slot.
2. **Choose the path.**
   - `Want=prepare` → no pacing.
   - Otherwise the fetcher, key `<slug>`, `gap := w.GapFor(slug)` when `GapFor` is set, else `policyGap(slug)`. (The `MetadataSource` path is L2-13b.)
   - Then `release, wait, err := pacing.Acquire(ctx, key, gap, Live)`. If `wait > 0` → `river.JobSnooze(wait)`, and nothing is written to the item (`release` is nil then).
   - Right after a granted acquire: `ok := false; defer func() { release(ok) }()`. Every later return, early or not, releases exactly once; `ok` is set true only on outcome ok.
3. **Start the attempt.** One tx: `update app.items set status = 'fetching', fetch_attempts = case when status = 'queued' then 1 else fetch_attempts + 1 end, updated_at = now() where id = any(@ids) and status in ('queued','fetching') and record_status = 'active' returning id, fetch_attempts`. No row → another run finished the item meanwhile → return nil.
   - Re-run safety: a run cut off by the worker's graceful stop (Phase A, 110 s) is rescued by River and runs again. The status check above makes a finished item a no-op. An interrupted one counts as one attempt, the media files are overwritten, the `process_item` insert is unique among unfinished jobs, and the pacing slot frees itself after `InFlightHold`.
4. **Resolve short links.** If `reg.Parse(url).NeedsResolve`:
   - Call `client.Resolve`, then `reg.Parse(final)`. Still `NeedsResolve` → `failed unsupported`. Otherwise update `canonical_url` and `external_id`.
   - On a `23505` unique violation, the canonical URL already belongs to item B. Merge into B, in one tx:
     - copy A's active collection links to B (`on conflict do nothing`);
     - give B A's note if B has none;
     - archive A;
     - if B is `failed`/`needs_retry`/`blocked`, set B `queued` and insert `FetchItem{[B], Want, Live}`;
     - log `fetch_resolved_duplicate`.
   - If B is archived, A is archived and B stays archived.
5. **Fetch and record.**
   - **Prepare path** (`Want=prepare`): `client.Prepare(ctx, PrepareRequest{ItemID})`. No `Page`, no mapping, no `writePost`. `Error == ""` → `audio_seconds = DurationSeconds` (already ≤600) and outcome ok; `Error == "unsupported_media"` → `failed unsupported_media`. Transport errors follow the rule below.
   - **Fetcher path:**
     - Requests `Want` as given, except `media` for an adapter with `!hasMedia` is sent as `metadata` (page text).
     - Builds `base` = the item's `url`, `platform` and `external_id`, plus, when `Page` is set: `title` ← `Title`, `author.name` ← `Byline`, `summary` ← `Excerpt`, `site_name` ← `SiteName`, `language` ← `Language`, `published_at` ← `PublishedAt`, `edited_at` ← `ModifiedAt`, `text_partial` ← `TextPartial`. Then `post = MapFetch(base, Entries)` when the adapter has a mapper, else `base`. A mapper error → `fetch_failed`.
     - Writes `post` with `writePost`, plus `page_text`, and `thumbnail_url` ← the first media item's `thumbnail_url`, else the first image's `url`, else `Page.ImageURL`. Whenever `audio_file` is set, `audio_seconds = min(duration, 600)`.
     - (Captions before transcription: L2-13c.)
   - **Outcomes:**
     - **ok:** `queued` + `ProcessItem{Depth, Live}` and `ok = true`, so the deferred `release(true)` resets the backoff. `Depth` follows the job's requested `Want`: `"full"` for `media` and `prepare`, `"text"` for `metadata`. A `media` job sent as `metadata` for an adapter with `!hasMedia` stays `"full"`: the page is all there is, and Phase A's item lifecycle gives `HasMedia == false` posts `full` (L1-08b keeps `full` for them).
     - **too_large:** metadata kept, `queued` + `ProcessItem{text, Live}`.
     - **blocked:** `pacing.Block(ctx, key)` and log `fetch_paused`. If `fetch_attempts < 3` → `JobSnooze(until − now)`. Otherwise `blocked` with `error = "blocked: <reason>"`, and when `caption` or `page_text` exists, `ProcessItem{text, Live}`.
     - **gone, private, unsupported, no_text, unsupported_media:** `failed <code>`, except `gone` on an item that already has text (D48 below).
     - **timeout, fetch_failed:** below 3 attempts → `JobSnooze(2^attempts min)`. On the third → `failed`, plus `CaptureError(errors.New(code), {kind: "fetch", platform})`.
     - **Transport error or 5xx:** return the error so River retries. On `Attempt == MaxAttempts`, set `failed fetcher_unavailable` and `CaptureError` first.
   - **Telegram replies.** Whenever this worker sets a final status and no `process_item` follows (`failed`, or `blocked` with no caption and no page text), and the item has `source = 'telegram'`, insert `jobs.TelegramItemReady{UserID, ItemID}` in the same transaction (Phase A item lifecycle). Checking `source` is not a platform branch.
6. **Finish.** Log `fetch_done` {`item_id`, `platform`, `source: "fetcher"`, `want`, `outcome`, `duration_ms`}; the deferred `release` runs on return. `outcome` is the code for `ok`, `blocked`, `gone` and `too_large`, and `error` for every other code (`private`, `unsupported`, `no_text`, `unsupported_media`, `timeout`, `fetch_failed`, `fetcher_unavailable`).

**"Original deleted" (D48, architecture decision 48):** when a fetch returns outcome `gone` for an item that already has text (caption, transcript or page text), set `items.source_gone_at = coalesce(source_gone_at, now())` (once; never cleared automatically). The item is `fetching` at that point, so the outcome tx sets the status explicitly: `ready` when `processed_at` is set (nothing else changes), else `queued` + `ProcessItem{text, Live}` so the text still gets processed. Test `TestGoneAfterSaveSetsBadge`.

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR) (`testdb`, `rivertest`, an httptest fetcher using L2-01's types, `NewPacing` on `testdb`, the worker's `GapFor` set to the 1 ns gap above, a zap observer). A test that needs another run after a block calls the helper `unpause(t, pool, key)` (`update app.fetch_pacing set paused_until = '-infinity', next_allowed_at = '-infinity' where platform = $1`):
  - `TestFetchLiveMediaOK`: instagram `queued`; the fake returns audio, 3 frames, `duration_seconds 75` and one entry `{description: "cap", uploader: "Alice", channel: "alice", uploader_id: "25025320", title: "Video by alice"}`. Result: `queued`, `caption "cap"`, `author_name "Alice"`, `author_handle "alice"`, `author_ext_id "25025320"`, `title` null, `audio_seconds 75`, and `ProcessItem{full, Live:true}` in queue `live` at priority 1. `fetch_done` has `outcome ok` and no field contains `instagram.com`.
  - `TestFetchImportMetadataViaFetcher`: `Live:false`, instagram (no metadata source) → `ProcessItem{text, Live:false}` in `bulk`, priority 3.
  - `TestFetchTextOnlyAdapter`: a linkedin `Want:"media"` → the fetcher is called with `want=metadata`.
  - `TestFetchBlockedPausesAndSnoozes`: blocked → `JobSnoozeError` of about 30 min, `fetch_attempts 1`, `instagram` paused.
  - `TestFetchBlockedThirdAttempt`: the item starts `fetching` with `fetch_attempts 2` (so this run is the third; no pause to wait out). With a caption → `blocked` plus `ProcessItem{text}`; without one → `blocked`, no job.
  - `TestFetchPausedSnoozesWithoutAttempt`: `instagram` paused for 30 min → `JobSnoozeError` of about 30 min, 0 fetcher calls, attempts unchanged.
  - `TestFetchGone`.
  - `TestFetchDoneOutcome`: a `private` answer → `failed private` and `fetch_done` `outcome "error"`; a `too_large` answer → `outcome "too_large"`.
  - `TestGoneAfterSaveSetsBadge` (D48 above): a processed item with a caption → `ready`, `source_gone_at` set, no `ProcessItem`; an unprocessed one with a caption → `queued` + `ProcessItem{text}`; a second `gone` leaves `source_gone_at` unchanged.
  - `TestFetchKeepsSourceFields`: an item saved with `title "Mine"`, `language "mr"` and `sensitive true`; the mapped post has another title, `language "en"` and `sensitive false` → all three unchanged.
  - `TestFetchPageMeta`: a web item; the fake returns `Page{SiteName: "Example", Excerpt: "e", Language: "hi", TextPartial: true}` and page text → `site_name`, `source_summary "e"`, `language "hi"`, `text_partial` and `page_text` set.
  - `TestTelegramFinalStatusNotifies`: a `source telegram` item that ends `gone`, or `blocked` with no text, gets `TelegramItemReady` in the same tx. A `blocked` item with a caption gets `ProcessItem` instead, and Lane 1 notifies later.
  - `TestFetchTooLarge`.
  - `TestFetchPrepare`: the fake answers `/prepare` `{duration_seconds: 42}` → `audio_seconds 42` plus `ProcessItem{full}`, no `/fetch` call, no `app.fetch_pacing` row; a 422 → `failed unsupported_media`.
  - `TestFetchTextOnlyAdapterDepth`: the linkedin `Want:"media"` job that went out as `metadata` → `ProcessItem{full}`; a linkedin `Want:"metadata"` job → `ProcessItem{text}`.
  - `TestShortLinkResolve`: canonical becomes `https://tiktok.com/video/1`.
  - `TestShortLinkCollision`: A is archived, B is requeued, collections and note move to B. When B is archived: A is archived too, B stays archived, and no `FetchItem` is inserted.
  - `TestFetcherDownRetries`: the last attempt → `failed fetcher_unavailable` and one `CaptureError`.
  - `TestArchivedItemSkippedByFetch`: an archived item → nil, no fetcher call.
  - `TestFetchRerunIsSafe`: run the same job twice after it succeeded → the second run changes nothing, inserts no second `ProcessItem` and makes no `Acquire` (the `app.fetch_pacing` row is unchanged). A run killed mid-fetch (context cancelled) and rescued → it completes with `fetch_attempts 2`.
  - `TestFetchIsolation`: B's UserID with A's item → nil, A unchanged.
  - `TestNoPlatformNamesInInternal`: a grep of `internal/service/fetcher` and `internal/service/imports` non-test `.go` files finds none of `"instagram"`, `"tiktok"`, `"youtube"`, `"linkedin"`, `"reddit"`, `"x"`.
- [ ] Step 2: FAIL. **Step 3:** Implement. **Step 4:** PASS.

**Done when:** `cd server && go test ./internal/service/fetcher/ -run 'Fetch|ShortLink|Archived|NoPlatformNames|TelegramFinal|GoneAfterSave' -count=1` → `ok`.
