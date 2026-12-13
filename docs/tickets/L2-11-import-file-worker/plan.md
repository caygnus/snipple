# L2-11: `import_file` worker Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `import_file` worker

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-2-fetcher-import.md](../../plans/lane-2-fetcher-import.md) ("Global Constraints" apply to this ticket).

---

### L2-11: `import_file` worker
Depends on: L2-10 · Blocks: L2-14 · Parallel with: L2-12, L2-13a–c · Size: 1.75 h · Features: F02

**Files** Create `server/internal/service/imports/{importfile.go,importfile_test.go,limitfs.go,limitfs_test.go}`, and add queries to `queries.sql`.

**Interfaces:**
- `limitFS{zip *zip.Reader}` implements `fs.FS`. A non-zip upload gets a single-file FS whose one file is named the import's stored `filename` (`path.Base` of the uploaded name, ≤200 runes, or `"export"`; L2-10's `detect` checked that same name), so `Detect` and `Parse` see one name. Both share the limits:
  - It refuses any entry whose `UncompressedSize64 > 64 MB`.
  - Each file is wrapped in an `io.LimitReader` of 64 MB + 1; reaching the extra byte → `errExportTooLarge` (`var errExportTooLarge = errors.New("imports: export too large")` in `limitfs.go`; named apart from `media.ErrTooLarge`).
  - It counts opens (the 501st → `errExportTooLarge`) and bytes read across all files (past 256 MB → `errExportTooLarge`).
  - Names are passed through as `fs.ValidPath`, so `..` is refused; nothing touches disk.
- `ImportFileWorker` (timeout 5 min). Each step in order:
  1. **Load.** Read the active import; missing → `JobCancel`. If its status isn't `uploaded`/`parsing`, return nil. Otherwise set `parsing`.
  2. **Open.** `store.Open(upload_path)`; missing → `failed` E5.
  3. **Parse.**
     - Format `snipple.post.v1` → `sources.ParsePostFile`; otherwise the adapter's `ExportParser.Parse(ctx, limitFS, emit)`.
     - Every emitted post runs through `sources.Normalize(p, reg)`, then `clampPost`. A Normalize error skips the post and adds to `skipped`.
     - `clampPost(p sources.SavedPost) sources.SavedPost` (in `importfile.go`; nothing in A-03 or A-08 clamps) cuts by runes, never inside a UTF-8 sequence: `Title` 500, `Text` and `Transcript` 200,000, `Summary` 2,000; `Tags` to the first 50, each to 100; `Collections` to the first 20, each to 100; `Media` to the first 20; `Captions` to the first 10.
     - The emit callback counts posts and returns an error at the 20,001st, which stops `Parse`.
     - Posts are deduped in memory by canonical URL: collections are unioned and the earliest `SavedAt` is kept.
     - More than 20,000 → `failed` E4. 0 posts → `failed` E3. `errors.Is(err, errExportTooLarge)` → `failed` E4.
  4. **Insert (one `WithUser` tx).**
     - Items, in batches of 1,000:

       ```sql
       insert into app.items (user_id, import_id, url, canonical_url, platform, external_id, source,
         kind, subtype, title, caption, text_partial, source_summary, language, source_tags,
         author_name, author_handle, author_url, author_ext_id, author_avatar_url, community, site_name,
         published_at, edited_at, saved_at, sensitive, note, transcript,
         extra, media_hints, caption_hints, relations, status)
       select … from unnest(…)
       on conflict (user_id, canonical_url) do update
         set record_status = 'active', updated_at = now()
         where app.items.record_status = 'archived'
       returning id, canonical_url, (xmax <> 0) as restored
       ```

       Per D37, an archived item is restored and keeps its content, status and `import_id`; it counts as `restored`. An active duplicate returns no row and counts as a duplicate. `saved_at` defaults to `now()`.
     - Collections:

       ```sql
       insert into app.collections (id, user_id, name, origin) select t.id, @user_id, t.n, 'import' from unnest(@ids::text[], @names::text[]) as t(id, n)
         on conflict (user_id, lower(name)) where record_status = 'active' do nothing
       ```

       `@ids` holds one `types.GenerateUIDWithPrefix(types.PrefixFolder)` id per name (the id is unused when the row already exists).
       The conflict target is A-04's active-name index `(user_id, lower(name)) where record_status = 'active'`. `@names` is deduped in memory by `strings.ToLower` first (the first spelling wins). Then read the ids back: `select id, lower(name) from app.collections where user_id = @user_id and lower(name) = any(@lowered_names) and record_status = 'active'`, and link each post's collections by their lower-cased name, so an existing `recipes` takes the export's `Recipes`.
     - Links: item ids come from `select id, canonical_url from app.items where canonical_url = any(@c) and record_status = 'active'`. Then `insert into app.collection_items (collection_id, item_id, user_id) … on conflict (collection_id, item_id) do nothing`, so an archived link stays archived.
     - Finally `update imports set status='running', total=<inserted>`.
  5. **Clean up.** After commit, `store.Delete("imports/<id>/")` and set `upload_path = null`. Log `import_parsed` {`import_id`, `platform`, `found`, `inserted`, `restored`, `skipped`, `collections`}. `total` counts inserted rows only, because restored items keep their earlier import's progress.
  6. **Fail.** On a failure status, `Track("import_finished", {platform, count: 0, failed: 0})`. On the last attempt, set `failed` E6, then `CaptureError(err, {kind: "import_file"})`.

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR):
  - `TestLimitFS`:
    - An entry declaring 1 GB → `errExportTooLarge`.
    - A header claiming 10 bytes over 65 MB of data (built with `zip.Writer.CreateRaw`) → `errExportTooLarge`.
    - 501 opens → `errExportTooLarge`.
    - Five deflated entries of 60 MB of zeros, each read to the end: the first four read fine, the fifth fails with `errExportTooLarge` once the total passes 256 MB.
    - A single-file FS for a stored `filename` of `Saved Items.csv` → `fs.ReadFile(fsys, "Saved Items.csv")` returns the bytes; any other name → `fs.ErrNotExist`.
    - `../../saved_posts.json` → refused, and no file is created.
  - `TestImportFileInsertsAndDedupes`: the user already has `https://instagram.com/p/AAA`. Importing the old-dialect fixture gives:
    - `total 3`, `running`;
    - `Recipes` and `Travel` created, with the existing AAA added to `Recipes`;
    - new items with `source import`, `status queued`, verbatim `url`, `author_handle` set and `saved_at` from the export;
    - the upload deleted.
  - `TestImportPostFileUnknownPlatform`: a post with `platform:"my-forum"` and `text` → an item with platform `my-forum`, caption set, and `extra` and `media_hints` stored. L2-08's `full.json` record → `source_tags`, `source_summary`, `relations` (`{card, quote, in_reply_to}`), `caption_hints`, `transcript`, `note`, `sensitive`, `author_ext_id` and `external_id` stored as A-04 maps them, and `tags` (the AI tags) still `{}`.
  - `TestImportFileTwiceNoDuplicates` → `total 0`.
  - `TestImportFileFolderNameAnyCase`: the user has an active folder `recipes`; the old-dialect fixture's `Recipes` creates no new folder, and AAA is linked to `recipes`.
  - `TestImportFileClamps`: a post file with a 600-rune Devanagari `title` and 60 `tags` → the item's `title` is the first 500 runes (valid UTF-8), `source_tags` has 50 entries.
  - `TestImportFileTooManyPosts`: an NDJSON post file with 20,001 lines → `failed` E4, no items inserted.
  - `TestArchivedItemRestoredByImport`: an archived, processed item with the same canonical URL becomes `active`, keeps its `summary` and `status`, is not duplicated, and gets the export's collection link. The log has `restored 1`, and `total` excludes it.
  - `TestArchivedCollectionNotReused`: an archived `Recipes` stays archived, and a new active `Recipes` is created.
  - `TestImportFileNoLinks` → `failed` E3, plus `import_finished` with count 0.
  - `TestImportFileMissingUpload` → E5.
  - `TestImportFileCancelledWhenGone` → `JobCancel`.
- [ ] Step 2: FAIL. **Step 3:** Implement. **Step 4:** PASS.

**Folders (D46):** folders created from an export's `collections` get `origin='import'`, and their links `added_by='import'`. An imported item that already has a folder from its export is not auto-filed.

**Done when:** `cd server && go test ./internal/service/imports/ -run 'LimitFS|ImportFile|ImportPostFile|Archived' -count=1` → `ok`.
