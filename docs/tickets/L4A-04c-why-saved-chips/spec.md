---
id: L4A-04c
title: "\"Why I saved this\" chips (D48)"
lane: lane-4a-android
size_h: 0.5
waits_for: [L4A-04a, L4A-04b]
blocks: [L4A-16]
features: [F03]
split_from: L4A-04
---

# L4A-04c: "Why I saved this" chips (D48)

## Why

People forget why they saved a post. One tap on a chip right after saving writes the reason into the note, which search and the auto-filer read, and can set a weekend reminder (architecture decision 48).

## What it must do

- The saved toast ("Saved to Snipple") and the offline toast gain the optional `Add a note` action (architecture decision 51; D24 still holds: nothing is required). Tapping it stops the 2.5 s auto-close and shows five chips: "Recipe to try", "Place to visit", "Buy later", "Watch later", "Remind me this weekend".
- A chip's words go into the item's `note`.
- "Remind me this weekend" also calls `createReminder` for the coming Saturday 10:00 local time.
- One tap, then the screen closes.
- A chip on a queued share (`ShareState.Queued`, no item id yet) is stored on the queued entry (`QueuedShare.note`, `QueuedShare.remindAt`, computed at tap time) and applied by `ShareQueue.flush()` after `createItem` returns the item id: `PATCH` the note, then `POST /v1/reminders` when `remindAt` is set.
- Tests (added at the split): tapping "Recipe to try" after `Saved` sends `PATCH /v1/items/<id>` with `{"note":"Recipe to try"}`; tapping the remind chip on a Wednesday also sends `POST /v1/reminders` with `due_at` the coming Saturday 10:00 local; a chip on a queued share sends nothing until `flush()`, which then sends `POST /v1/items`, `PATCH /v1/items/<returned id>` and (remind chip) `POST /v1/reminders`, in that order.

## Gives

- The `Add a note` action and chips on `ShareSheet`, handled in `ShareViewModel`; `note` and `remindAt` on `QueuedShare`. Nothing other tickets use.

## Uses

- `ShareViewModel`, `ShareSheet` and `Saved(itemId)` from L4A-04a.
- `ShareQueue`, `QueuedShare` and `ShareState.Queued` from L4A-04b.
- `ItemsApi.updateNote` (`updateItem`) and `ResurfaceApi.createReminder` from L4A-02 (moved there from L4A-07 so this ticket does not wait for the item view).

## Out of scope

- Editing the note later: the item view's note editor (L4A-07).
- Reminder lists and push: L4A-10, L4A-11. The offline queue: L4A-04b.

## Done when

`./gradlew testDebugUnitTest --tests '*ShareChips*'` passes.

## Read first

- Lane overview: [docs/plans/lane-4a-android.md](../../plans/lane-4a-android.md)
- Plan: [plan.md](plan.md)
- `docs/architecture.md`: "Clean-up, folder outcomes, offline saves, "original deleted" (decision 48)", "Resurfacing"; decision 48.
- `docs/plans/README.md`: D24, D48.
- `docs/brand/journeys.md` (J3), `docs/brand/voice.md` ("Share-sheet toast", "Tone rules"), `docs/brand/colour.md`.
