---
id: L1-08c
title: "Auto-filing into folders"
lane: lane-1-server-core
size_h: 0.5
waits_for: [L1-08b]
blocks: [L1-14]
features: []
split_from: L1-08
---

# L1-08c: Auto-filing into folders

## Why

People rarely sort their saves. The understand call that already runs on every save also picks the best folder for the item, or names a new one, at almost no extra cost, so saves land in folders on their own.

## What it must do

- Give the understand prompt the user's active folder names (up to 200, newest first by `created_at`; `app.collections` has no `updated_at`) inside `<folders>`, marked as the owner's data.
- Add `folder: {name: string}` to `understandSchema`; an empty name means no good fit. The server decides new versus existing by matching the name, so the model is not asked.
- Run on every understand (text or full) when `users.auto_file` is true and the item has no `collection_items` row at all, active or archived. So an item is filed at most once; an item left unfiled at its text pass is tried again at deepen; an item the owner removed from a folder is never auto-filed again.
- Clean the name first: control characters removed, whitespace collapsed, the first 4 words kept, then cut to 40 runes and trimmed; empty after cleaning → unfiled.
- Cleaned name matches an active folder (case-insensitive) → insert `collection_items` with `added_by = 'auto'`.
- No match → new folder: insert with `origin = 'auto'` using `on conflict (user_id, lower(name)) where record_status = 'active' do nothing`, then link. Two items naming the same new folder at once → one folder, two links.
- A user with 50 active `origin = 'auto'` folders gets no new auto folder: file into an existing one or leave unfiled.
- Same transaction as the understand write. An error is logged as `auto_file_failed` and never fails the job.

## Gives

- Nothing other tickets use: the `folder` field in `understandSchema` and auto-filed `collection_items` rows.

## Uses

- The understand step and its transaction from L1-08b; the prompt and schema from L1-08a.
- `collections.origin`, `collection_items.added_by`, `users.auto_file` and the `(user_id, lower(name))` unique index from A-04.

## Out of scope

- The "Auto" label and the auto-file setting screens (L4A-09, L4B-08); folder CRUD (L6-02a).
- `updateMe` for `auto_file` (L7-10).

## Done when

`cd server && go test ./internal/service/pipeline/ -run AutoFile -count=1` → `ok`.

## Read first

- Lane overview: [docs/plans/lane-1-server-core.md](../../plans/lane-1-server-core.md)
- Plan: [plan.md](plan.md)
- Architecture ([docs/architecture.md](../../architecture.md)): "Folders and auto-filing", "Processing pipeline (`process_item`)"; decision 47.
- Planning decisions ([docs/plans/README.md](../../plans/README.md)): D46.
