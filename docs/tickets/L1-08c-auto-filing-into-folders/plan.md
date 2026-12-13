# L1-08c: Auto-filing into folders Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Auto-filing into folders

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-1-server-core.md](../../plans/lane-1-server-core.md) ("Global Constraints" apply to this ticket).

---

### L1-08c: Auto-filing into folders

Split from L1-08 (part 3 of 3). Depends on: L1-08b · Blocks: L1-14 · Size: 0.5 h · Features: folders (D46)

**Files**
- Modify: `server/internal/service/pipeline/understand.go` (`<folders>` in the prompt, `folder` in `understandSchema`), `server/internal/service/pipeline/process.go` (filing in the understand transaction), `server/internal/repository/postgres/pipeline/queries.sql`, `server/internal/service/pipeline/process_test.go` (tests below)

**Interfaces**
- Consumes: the understand step and its transaction from L1-08b; the prompt and schema from L1-08a; `collections.origin`, `collection_items.added_by`, `users.auto_file` (A-04).

**Auto-filing into folders (D46, architecture decision 47):**
- The understand prompt also gets the user's active folder names (`select name from app.collections where record_status='active' order by created_at desc limit 200`; `app.collections` has no `updated_at`, inside `<folders>` marked as the owner's data) and `understandSchema` gains `folder: {name: string}` (required, `additionalProperties: false`; empty name = no good fit) and `understandOut` gains `Folder struct{ Name string }`; the server decides existing versus new by name.
- Runs on every understand (text or full) when `users.auto_file` is true and the item has no `collection_items` row at all (`not exists (select 1 from app.collection_items where item_id = @id)`, active or archived): an item is filed at most once, an item left unfiled at its text pass is tried again at deepen, and an item the owner removed from a folder is never auto-filed again.
- `cleanFolderName(s string) string`: drop runes with `unicode.IsControl`, collapse whitespace (`strings.Fields`), keep the first 4 words joined by one space, cut to 40 runes, `strings.TrimSpace`. Empty → unfiled.
- Cleaned name matches an active folder (`lower(name) = lower(@name)`) → insert `collection_items(added_by='auto')`. No match → new folder: `insert … on conflict (user_id, lower(name)) where record_status='active' do nothing` with `origin='auto'`, then link. A user who already has 50 active `origin='auto'` folders gets no new auto folder: the item is filed only into an existing one, or left unfiled.
- Same transaction as the understand write; an auto-filing error is logged (`auto_file_failed`) and never fails the job.
- Tests: `TestAutoFileExisting` (folders "Recipes", "Travel"; FakeAI `folder {name:"recipes"}` → linked to "Recipes", `added_by='auto'`); `TestAutoFileNew` (folders "Recipes"; FakeAI `folder {name:"Indian breakfast"}` → folder "Indian breakfast" created with `origin='auto'`, item linked); `TestAutoFileNoFit` (`folder {name:""}` → no folder created, no link); `TestAutoFileConcurrent` (two items, same new name, parallel → one folder, two links); `TestAutoFileRespectsRemoval` (archived link → no refile); `TestAutoFileOff` (`auto_file=false` → no link); `TestAutoFileCap` (50 auto folders, an unmatched name → no new folder, no link; a name matching one of them → linked); `TestAutoFileNameSanitised` (`cleanFolderName("Quick\nIndian  breakfast\tideas for kids")` → `"Quick Indian breakfast ideas"`; a 300-rune single word → 40 runes; `"\x00\n "` → `""`); `TestAutoFileRetriedAtDeepen` (text pass `folder {name:""}` → unfiled; full pass `folder {name:"Recipes"}` → linked once).

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR) above. Step 2: `go test ./internal/service/pipeline/ -run AutoFile` → FAIL. Step 3: implement. Step 4: PASS; `go test ./internal/service/pipeline/ -count=1` still PASS.

**Done when:** `cd server && go test ./internal/service/pipeline/ -run AutoFile -count=1` → `ok`.
