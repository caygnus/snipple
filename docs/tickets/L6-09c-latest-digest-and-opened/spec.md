---
id: L6-09c
title: "Latest digest and opened"
lane: lane-6-find-resurface
size_h: 0.5
waits_for: [L6-08a]
blocks: [L6-11]
features: [F13]
split_from: L6-09
---

# L6-09c: Latest digest and opened

## Why

Tapping the digest notification opens a screen that lists that week's saves, and the server records that it was opened. Opens feed the digest weighting and the `digest_opened` product event. This ticket adds the two endpoints behind that screen.

## What it must do

- `GetLatestDigest`: the user's newest `digest_events` row. Cards come from Lane 1's `items.Cards(ctx, tx, item_ids)` (L1-01), which keeps `item_ids` order and drops items no longer active. No digest → 404.
- `MarkDigestOpened`: `update … set opened_at = coalesce(opened_at, now()) where id = $1`.
  - 0 rows (unknown or another user's digest) → 404; otherwise 204.
  - Marking twice keeps the first `opened_at`.
  - The update returns whether `opened_at` was null before (one statement, plan); track `digest_opened {}` with `an.Track` only then. Log `digest_opened` with `digest_id` and `hours_after_send`.
- Both run inside `WithUser`; RLS keeps other users' digests out.
- Tests insert `digest_events` rows directly as owner; they don't need the digest worker.
- Tests: `TestGetLatestDigestAndOpened` (includes the `TestDigestIsolation` case), `TestArchivedItemDroppedFromLatestDigest`.

## Gives

- The `GetLatestDigest` and `MarkDigestOpened` fields on the `contract.Handlers` that `resurface.NewHandlers` returns.

## Uses

- `resurface.NewHandlers` (with its `*analytics.Client`), `queries.sql` and `testapi_test.go` from L6-08a.
- `items.Cards` from L1-01 (already merged: L6-08a waits for it).
- `getLatestDigest` and `markDigestOpened` operations (A-03); `digest_events` (A-04); `analytics.Nop()` and `analytics.New` (A-02).

## Out of scope

- Creating and sending digests: L6-09b. Choosing items: L6-09a.
- The digest screen and the deep link `snipple://digest/<id>`: L4A-10, L4A-11.

## Done when

`cd server && go test ./internal/service/resurface/ -run 'GetLatestDigest|DigestIsolation|ArchivedItemDropped' -count=1` → `ok`.

## Read first

- Lane overview: [docs/plans/lane-6-find-resurface.md](../../plans/lane-6-find-resurface.md)
- Plan: [plan.md](plan.md)
- [docs/architecture.md](../../architecture.md): "Resurfacing", "Product analytics, errors and flags (PostHog)"; decisions 35, 37.
