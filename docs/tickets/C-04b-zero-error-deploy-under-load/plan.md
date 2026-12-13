# C-04b: Zero-error deploy under load Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Zero-error deploy under load (split from C-04: Production deploy and operations)

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/phase-c-integrate-ship.md](../../plans/phase-c-integrate-ship.md) ("Global Constraints" apply to this ticket).

---

### C-04b: Zero-error deploy under load

Split from C-04 · Depends on: C-04a · Blocks: C-09 · Size: 0.75 h · Owner: integration owner

**Files:** Create: `server/cmd/loadcheck/main.go`, `server/cmd/loadcheck/main_test.go`. Modify: `deploy/README.md` (section "Load check"). It lives in the one Go module, `server/`; v1 has no `go.work`. Stdlib only.

**Interface:**
- Flags: `-url` (required, no default), `-c` (int, default 20), `-d` (`time.Duration`, default 180s).
- Env: `SNIPPLE_TOKEN` (required).
- `func run(ctx context.Context, base string, token string, c int, d time.Duration, client *http.Client, out io.Writer) (requests, errors int)`. Each of the `c` workers loops over `GET /healthz`, `GET /v1/config`, and `GET /v1/items?limit=1` with `Authorization: Bearer <token>` until `d` passes. Every non-2xx status or transport error prints one line: `ERR <path> <status or error>`. At the end it prints `requests=<n> errors=<n>`.
- `main`: missing `-url` or `SNIPPLE_TOKEN` → message on stderr, exit 2. Otherwise exit 1 if `errors > 0`, else 0.

- [ ] **Step 1: proposed tests** (written only when asked, each justified in the PR) in `main_test.go`, using `httptest.Server`:
  - `TestRunAllOK`: a server that answers 200 everywhere; `run(…, c=2, d=200ms)` → `errors == 0`, `requests > 0`, and the output ends with `requests=` and `errors=0`.
  - `TestRunCountsNon2xx`: `/v1/items` → 503 → `errors > 0`, and the output has `ERR /v1/items?limit=1 503`.
  - `TestRunSendsToken`: the server records `Authorization` on `/v1/items` → `Bearer tok`, and on `/healthz` → empty.
  - `TestRunConnectionError`: a closed server URL → `errors > 0`.
- [ ] **Step 2:** `cd server && go test ./cmd/loadcheck/ -count=1` → FAIL, then implement → PASS.
- [ ] **Step 3: Test user.** Supabase dashboard → Authentication → Users → Add user: the email `<integration owner's address with +loadcheck>` and a password from `openssl rand -base64 24`, with "Auto Confirm User" on. Store both in Infisical `prod` folder `/loadcheck` as `SNIPPLE_EMAIL` and `SNIPPLE_PASSWORD`. Mint a token before each run (Supabase's default token lifetime of 1 h covers a 180 s run):
  `export SNIPPLE_TOKEN=$(curl -s "https://<ref>.supabase.co/auth/v1/token?grant_type=password" -H "apikey: $SUPABASE_ANON_KEY" -H 'content-type: application/json' -d "{\"email\":\"$SNIPPLE_EMAIL\",\"password\":\"$SNIPPLE_PASSWORD\"}" | jq -r .access_token)`
- [ ] **Step 4: Deploy under load** (architecture decision 39).
  1. Note the running version: `PREV=$(kamal app version)` (C-04a's merge SHA).
  2. Give the worker jobs to be busy with: save 3 public YouTube links as the loadcheck user with `curl -s -X POST https://snipple.caygnus.com/v1/items -H "Authorization: Bearer $SNIPPLE_TOKEN" -H 'content-type: application/json' -d '{"url":"<link>"}'`, and note the 3 item ids.
  3. Start `cd server && go run ./cmd/loadcheck -url https://snipple.caygnus.com -c 20 -d 180s`.
  4. Within 10 s, deploy a new build. That is the next merge to `main` through `deploy.yml`. If none is waiting, use "Change an env value and redeploy" from `deploy/README.md` with no value changed (`kamal deploy --skip-push --version=$PREV`), which swaps every container the same way.
  5. Pass when all of these hold:
     - loadcheck exits 0 (no non-2xx, no connection errors);
     - the 3 items reach a final status (`ready`, `failed`, `needs_retry` or `blocked`) via `GET /v1/items/<id>`. A job cut at SIGTERM finished within `stop_wait_time: 120` or was rescued by River.
     - 10 min after the deploy, both of these print 0:
       - `psql "$MIGRATE_DATABASE_URL" -tAc "select count(*) from app.items where status in ('fetching','processing')"`;
       - `psql "$MIGRATE_DATABASE_URL" -tAc "select count(*) from river.river_job where state = 'running' and attempted_at < now() - interval '10 minutes'"`.
     - exactly one Telegram poller: `kamal app details --roles=worker` lists one container, and `/start` to the bot (C-01's test bot until C-07) from an unlinked chat gets exactly one reply within 30 s.
- [ ] **Step 5: Rollback under load.** Mint a fresh token, start loadcheck again, and within 10 s run `kamal rollback <the SHA before the Step 4 deploy>`. The same pass conditions apply: exit 0, and one poller. If Step 4 redeployed `$PREV`, roll back to the SHA before `$PREV` (`kamal app containers` lists it).
- [ ] **Step 6:** Paste both loadcheck summaries (`requests=… errors=0`) into `deploy/README.md` "Load check", with the commands above.

**Done when:** `cd server && go test ./cmd/loadcheck/ -count=1` passes, and Steps 4 and 5 both meet every pass condition, with the output in `deploy/README.md`.
