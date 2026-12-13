---
id: L6-09a
title: "Digest item picking"
lane: lane-6-find-resurface
size_h: 1.0
waits_for: [L6-08a]
blocks: [L6-09b]
features: [F13]
split_from: L6-09
---

# L6-09a: Digest item picking

## Why

The weekly digest brings back up to 5 saves the user forgot. Older, never-opened saves and ones related to recent saves should come up more often, and the same items shouldn't repeat week after week. This ticket is the choosing part only: the candidate query and the weighted random pick.

## What it must do

- `DigestCandidates` (sqlc, inside `WithUser`) returns active, processed items saved at least 7 days ago and not shown in a digest in the last 56 days, sorted by id.
  - Each row has `saved_at`, `opened` and `related`: the best cosine similarity to the 20 newest items saved in the last 14 days, 0 when the item has no embedding.
- Weight per item: `w = 1 + Ka·a + Ko·o + Ks·s`, where `a = min(age_days, 365) / 365`, `o = 1` if never opened else 0, `s = clamp((related − 0.3) / 0.5, 0, 1)`.
- Coefficients: `parseWeights(s)` reads three comma-separated non-negative floats, each ≤ 10; anything else gives the default `2,1,2`. L6-09b feeds it the flag `digest_weights` (`an.FlagString(ctx, "digest_weights", userID, "2,1,2")`); tests call `parseWeights` directly, so no flag fake is needed.
- `pick` is weighted sampling without replacement (Efraimidis–Spirakis): `key = (1 − r.Float64())^(1/w)`, the `n` largest keys win. No duplicates; fewer candidates than `n` returns them all.
- A fixed seed gives a fixed pick. Production seed: `seedFor(now, userID)` = `rand.New(rand.NewPCG(uint64(now.UnixNano()), <last 8 bytes of userID, big-endian>))`.
- Tests: `TestPickDeterministic`, `TestPickWeights`, `TestDigestCandidates`, `TestDigestWeightsFlag`, `TestArchivedItemNotInDigest`.

## Gives

- `pick(cands []candidate, now time.Time, w weights, r *rand.Rand, n int) []string`
- `type weights struct{ Ka, Ko, Ks float64 }`, `var defaultWeights = weights{2, 1, 2}`, `parseWeights(s string) weights`, `weight(c candidate, now time.Time, w weights) float64`, `seedFor(now time.Time, userID uuid.UUID) *rand.Rand`
- `candidate{ID string; SavedAt time.Time; Opened bool; Related float64}`
- sqlc query `DigestCandidates` in `server/internal/repository/postgres/resurface/queries.sql`

## Uses

- `resurface/queries.sql` and the package layout from L6-08a.
- `items`, `item_embeddings`, `digest_events` (A-04); `db.WithUser`, `testdb` (A-05).

## Out of scope

- The hourly tick, the digest worker and sending: L6-09b.
- `getLatestDigest` and `markDigestOpened`: L6-09c.
- Who is due this hour: `app.users_due_for_digest` in L6-01.

## Done when

`cd server && go test ./internal/service/resurface/ -run 'Pick|DigestCandidates|DigestWeightsFlag|ArchivedItemNotInDigest' -count=1` → `ok`.

## Read first

- Lane overview: [docs/plans/lane-6-find-resurface.md](../../plans/lane-6-find-resurface.md)
- Plan: [plan.md](plan.md)
- [docs/architecture.md](../../architecture.md): "Resurfacing", "Search" (embedding distance), "Product analytics, errors and flags (PostHog)" (flags); decisions 35, 37.
