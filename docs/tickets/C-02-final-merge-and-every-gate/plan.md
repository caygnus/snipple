# C-02: Final merge and every gate test Implementation Plan

**After D57:** there are no lane branches. Every lane ticket is already on `main` through its own PR, so read "merge the lane branches" below as "check the lane tickets are merged to `main`"; the rest of this ticket runs on `main`.

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Final merge and every gate test

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/phase-c-integrate-ship.md](../../plans/phase-c-integrate-ship.md) ("Global Constraints" apply to this ticket).

---

### C-02: Final merge and every gate test

Depends on: C-01, L1-14, L2-06, L2-15, L3-10, L4A-17, L4B-13, L5-10, L6-11, L7-09 · Blocks: C-04a, L1-10 · Size: 2 h (day 2, from midday)

**Files:** Delete: `spikes/` (A-12 and A-13). Create: none. Modify: merge conflicts only.

- [ ] **Step 1: Merge.** `git checkout main && git pull && git checkout -b phase-c-merge`. Merge the remaining lane branches in the C-01 order (1, 2, 7, 6, 3, then 4b, 5, 4a, 4c; branch names and the green check as in C-01's plan) with `git merge --no-ff <branch>`. Then run `bun run gen:check` and `cd server && go test ./cmd/... -run 'TestModesResolve|TestWorkerPeriodicKinds' -count=1`. Both pass; `TestWorkerPeriodicKinds` is green from here on.
- [ ] **Step 2: Migrations, locally.** Run `supabase db reset` once, then `bun run --cwd server migrate:local` twice. Both runs exit 0 and the second applies nothing, so every block (Phase A, lanes 1, 2, 3, 6, 7) applies cleanly. Then run the additive check, which must print nothing:
  `for f in $(git diff --name-only --diff-filter=A origin/main...HEAD -- server/internal/db/migrations/); do awk '/^-- \+goose Down/{exit} {print FILENAME": "$0}' "$f"; done | grep -iE 'drop (table|column|type|view|function|schema)|alter column .* type|rename (to|column)'`
  `git diff --name-only --diff-filter=MDR origin/main...HEAD -- server/internal/db/migrations/` must print nothing too. A hit is refused: the lane fixes it on its branch and Step 1 re-merges.
- [ ] **Step 3: Gates.** `git push -u origin phase-c-merge && gh pr create --draft --base main --title "chore: phase c final merge" --body "Gate output: see below."`. Run every gate and paste each command's output into the PR description:

| Gate | Command | Owner of the tests |
|---|---|---|
| Isolation: RLS catalog, cross-user, anon key, SECURITY DEFINER locked, public view columns | `cd server && go test ./internal/db/ -run 'RLS|CrossUser|Anon|SecurityDefiner|PublicView|BypassRLS' -count=1` | Phase A (A-09) |
| Per-package isolation (each lane's "other user's id → not found" tests) | `cd server && go test ./internal/... -run Isolation -count=1` | Lanes 1, 2, 3, 6, 7 |
| Token separation (REST vs MCP) | `cd server && go test ./pkg/authjwt/ ./internal/auth/ ./pkg/mcpgw/ -count=1` | Phase A (A-06), Lane 6 |
| Metadata column (decision 44): every `app` table has `metadata jsonb`, no query filters, joins or sorts on a key | `cd server && go test ./internal/db/ -run 'Metadata' -count=1` | Phase A (A-09), every server lane |
| Soft delete: every read query filters archived rows | `cd server && go test ./internal/db/ -run 'SoftDelete|QueriesFilterArchived' -count=1 && go test ./internal/... -run Archived -count=1` | Phase A (A-09), every server lane |
| Block boundaries (no `pkg` → `internal`, no block → block) | `cd server && golangci-lint run ./...` (depguard) | Phase A (A-01) |
| SSRF suite (proxy, redirects, rebinding, schemes, yt-dlp generic, ffmpeg playlists) | `docker compose --env-file deploy/.env.example -f deploy/compose.yaml -f deploy/egress-proxy/compose.ssrf.yaml --profile ssrf run --rm --build ssrf-gate` | Lane 2 |
| Quota concurrency, spend cap, kill switch, circuit breaker | `cd server && go test -race ./internal/service/quota/ -run 'Concurrent' -count=1 && go test -race ./pkg/ai/ -count=1` | Lane 1 |
| Payment webhook (Dodo): signature, stale timestamp, replay, reordering | `cd server && go test ./pkg/payments/... -count=1 && go test ./internal/service/billing/ -run 'TestWebhook|TestIsolation' -race -count=1` | Lane 7 |
| Public page shows only title, summary, note, link | `cd server && go test ./internal/service/public/ -run 'PublicPage' -count=1` | Lane 6 |

- [ ] **Step 4: Full suites.** Run `bun run ci` without `--affected` (`turbo run check-types test --filter='!android'`) and the Android unit tests locally (`turbo run test --filter=android`; push CI has no Android build, decision 31). Then run `cd server && go test -race ./... -count=1`. Both Docker images build: the `images` job is green on the PR. Paste the results into the PR description.
- [ ] **Step 5: Clean-up.** `git rm -r spikes/` (the S1 and S3 throwaway code from A-12 and A-13; results stay in `docs/research/`), committed on `phase-c-merge`.
- [ ] **Step 6: Merge and protect.** Mark the PR ready, wait for `ci`, `images` and `ssrf` to go green, and merge it with a merge commit. Then turn on branch protection for `main`: required checks `ci`, `images` and `ssrf` (A-11), and no direct pushes (`gh api -X PUT repos/omkar273/snipple/branches/main/protection` with `required_status_checks.contexts = ["ci","images","ssrf"]`, `enforce_admins = true`, `required_pull_request_reviews = {"required_approving_review_count": 0}` (a PR is required, so no direct pushes), `restrictions = null`).

**Done when:** CI on `main` is green, `TestWorkerPeriodicKinds` passes, every row of the gate table has passing output in the `phase-c-merge` PR description, and `gh api repos/omkar273/snipple/branches/main/protection --jq '.required_status_checks.contexts'` prints `ci`, `images`, `ssrf`.
