---
id: L4A-04b
title: "Offline share queue (D48)"
lane: lane-4a-android
size_h: 0.75
waits_for: [L4A-04a]
blocks: [L4A-04c, L4A-16]
features: [F03]
split_from: L4A-04
---

# L4A-04b: Offline share queue (D48)

## Why

A share made on a train or with a bad signal must not be lost. This part keeps such a share on the phone and sends it once the network is back (architecture decision 48).

## What it must do

- A share with no network, or one that gets a 5xx, goes into a small queue: a JSON list in DataStore, no Room.
- A WorkManager job (`ShareSyncWorker`, unique work `share-sync`, `NetworkType.CONNECTED`, exponential backoff from 30 s) sends the queued shares through `ShareQueue.flush()`.
- The share screen shows `ShareState.Queued(entryId)` with "Saved. Snipple will finish it when you're back online." (exact, `docs/brand/voice.md` "Share-sheet toast" and journeys J3).
- Each queued share is sent once: when the network is back, `createItem` is called once and the queue ends empty.
- The request body is the same as a normal share (`url`, `text`, `source: "app"`).
- Tests: a share in airplane mode is queued; with the network back, `createItem` is called once and the queue is empty.

## Gives

- `QueuedShare`, `ShareQueue` (`add`, `flush`), `ShareSyncWorker` and `ShareState.Queued(entryId)` in `$P/share/`, used by `ShareViewModel` and `ShareSheet`; L4A-04c adds a chip's note and reminder to a queued entry.

## Uses

- `ShareViewModel`, `ShareSheet`, `ShareState` and `ItemsApi.create` from L4A-04a.
- `AppServices.preferences` (DataStore) and WorkManager (`work-runtime-ktx` 2.10.5 in the catalog) from L4A-01.

## Out of scope

- Parsing and the online save path: L4A-04a. Chips: L4A-04c.
- The server's dedupe of a share sent twice: `createItem` (Lane 1).

## Done when

`./gradlew testDebugUnitTest --tests '*ShareQueue*'` passes.

## Read first

- Lane overview: [docs/plans/lane-4a-android.md](../../plans/lane-4a-android.md)
- Plan: [plan.md](plan.md)
- `docs/architecture.md`: "Clean-up, folder outcomes, offline saves, "original deleted" (decision 48)"; decision 48.
- `docs/plans/README.md`: D48.
- `docs/brand/journeys.md` (J3, offline state), `docs/brand/voice.md` ("Share-sheet toast").
