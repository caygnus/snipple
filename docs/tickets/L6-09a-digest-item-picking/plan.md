# L6-09a: Digest item picking Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Digest item picking (candidates query and weighted pick)

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-6-find-resurface.md](../../plans/lane-6-find-resurface.md) ("Global Constraints" apply to this ticket).

---

### L6-09a: Digest item picking
Split from L6-09 (sending is L6-09b, the read and opened endpoints L6-09c). Depends on: L6-08a · Blocks: L6-09b · Parallel with: L6-02a … L6-06, L6-09c · Size: 1 h · Features: F13

**Files:** create `server/internal/service/resurface/{pick.go,pick_test.go,digest_test.go}`; modify `server/internal/repository/postgres/resurface/queries.sql`.

**Interfaces:**
- `pick(cands []candidate, now time.Time, w weights, r *rand.Rand, n int) []string`, where `candidate{ID string; SavedAt time.Time; Opened bool; Related float64}` (`math/rand/v2`).
- `type weights struct{ Ka, Ko, Ks float64 }`; `var defaultWeights = weights{2, 1, 2}`; `parseWeights(s string) weights` (`strings.Split(s, ",")`, exactly 3 parts, each `strconv.ParseFloat` with `0 ≤ v ≤ 10`, else `defaultWeights`); `weight(c candidate, now time.Time, w weights) float64`; `seedFor(now time.Time, userID uuid.UUID) *rand.Rand` returns `rand.New(rand.NewPCG(uint64(now.UnixNano()), binary.BigEndian.Uint64(userID[8:])))`.
- `DigestCandidates` (sqlc, runs inside `WithUser`):
```sql
with recent as (
  select i.id, e.embedding from app.items i join app.item_embeddings e on e.item_id = i.id
  where i.record_status = 'active' and i.saved_at > @now::timestamptz - interval '14 days' order by i.saved_at desc limit 20),
shown as (select unnest(item_ids) as id from app.digest_events where sent_at > @now::timestamptz - interval '56 days')
select i.id, i.saved_at, i.opened_at is not null as opened,
  coalesce((select max(1 - (e.embedding <=> r.embedding)) from recent r where r.id <> i.id), 0)::float8 as related
from app.items i left join app.item_embeddings e on e.item_id = i.id
where i.record_status = 'active' and i.processed_at is not null and i.saved_at <= @now::timestamptz - interval '7 days'
  and i.id not in (select id from shown)
order by i.id;
-- known limit (PR, not a SQL comment): scans every candidate against 20 recent vectors; revisit with search's ~50k-items note.
```
- Weighting (architecture leaves the formula to the builder). Each item gets weight `w = 1 + Ka·a + Ko·o + Ks·s`. The coefficients are `w weights`, which L6-09b gets as `parseWeights(an.FlagString(ctx, "digest_weights", userID, "2,1,2"))`; a bad flag value falls back to `defaultWeights`. So with the default, `w = 1 + 2a + o + 2s`, where:
  - `a = min(age_days, 365) / 365`
  - `o = 1` if never opened, else 0
  - `s = clamp((related − 0.3) / 0.5, 0, 1)`

  With the default, `w` runs from 1 to 6. Selection is weighted without replacement (Efraimidis–Spirakis): `key = (1 − r.Float64())^(1/w)`, and the `n` largest keys win. Candidates arrive sorted by id, so a fixed seed gives a fixed pick. Production seeds with `seedFor(now, userID)` (the user id is a UUIDv7 and starts with its timestamp, so the random tail is the useful seed).
  - Items saved in the last 7 days and items shown in the last 8 weeks are excluded. Such items aren't "resurfacing", and repeats week after week feel broken.

- [ ] **Step 1: proposed tests (written only when asked, each justified in the PR):**
  - `TestPickDeterministic`: the same seed `rand.New(rand.NewPCG(1, 2))` twice with `defaultWeights` → equal slices. 3 candidates with `n = 5` → all 3. The result never has duplicates.
  - `TestPickWeights`: candidate X (age 365 d, unopened, related 0.8, so w = 6) and Y (age 7 d, opened, related 0, so w ≈ 1.04), over 2,000 seeds with `defaultWeights` and `n = 1` → X is picked at least 4× as often as Y (expected about 5.8×).
  - `TestDigestCandidates`: excludes an item saved 2 days ago, an unprocessed item and an item in a 3-week-old digest. Includes an item from a 9-week-old digest. An item with no embedding has `related = 0`.
  - `TestDigestWeightsFlag`: `parseWeights("0,0,0")` → `weights{0,0,0}` and `weight(c, now, …)` = 1 for X and Y above; `parseWeights("1.5,0,3")` → `weights{1.5,0,3}`; `"x"`, `"1,2"`, `"-1,1,1"`, `"11,1,1"` and `""` → `defaultWeights`.
  - `TestArchivedItemNotInDigest`: an archived item that would otherwise qualify never appears in `DigestCandidates`.
- [ ] **Step 2:** `cd server && go tool sqlc generate && go test ./internal/service/resurface/ -run 'Pick|DigestCandidates|DigestWeightsFlag|ArchivedItemNotInDigest' -count=1` → FAIL. **Step 3:** Implement. **Step 4:** Run again → PASS.

**Done when:** `cd server && go test ./internal/service/resurface/ -run 'Pick|DigestCandidates|DigestWeightsFlag|ArchivedItemNotInDigest' -count=1` → `ok`.
