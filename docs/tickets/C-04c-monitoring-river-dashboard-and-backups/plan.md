# C-04c: Monitoring, River dashboard and backups Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Monitoring, River dashboard and backups (split from C-04: Production deploy and operations)

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/phase-c-integrate-ship.md](../../plans/phase-c-integrate-ship.md) ("Global Constraints" apply to this ticket).

---

### C-04c: Monitoring, River dashboard and backups

**Lean start (decision 67):** monitoring, the River dashboard and backups are set up for the one production environment; staging gets none of it unless `API_STAGING=on` is turned on later.

Split from C-04 · Depends on: C-04a · Blocks: C-05, C-09 · Size: 1.25 h · Owner: integration owner

**Files:**
- Create: `server/internal/app/services.go`, `server/internal/service/admin/auth.go`, `server/internal/service/admin/auth_test.go`, `deploy/backup.sh`.
- Modify: `server/cmd/snipple/modes.go` (`admin.Module` in the api mode list), `server/go.mod`/`server/go.sum` (`riverqueue.com/riverui v0.23.0`), `deploy/README.md` (sections "Monitoring", "River dashboard", "Backups", "Restore").
- Code goes to `main` by PR; the deploy job ships it.

**Interfaces:**
- `auth.go`: `func basicAuth(next http.Handler, password string) http.Handler`.
  - Empty password → every request gets 404.
  - Otherwise it reads `r.BasicAuth()` and checks the user against `admin` and the password against `password`, each with `subtle.ConstantTimeCompare`. Both comparisons always run.
  - A mismatch gets 401 with `WWW-Authenticate: Basic realm="snipple-admin"`.
- `internal/app/services.go`: `provideRoutes` returns the admin route, built by `func newRoute(cfg *config.Config, client *river.Client[pgx.Tx], logger *zap.Logger) (app.Route, error) }`.
  - It builds riverui's handler with prefix `/admin/river` from the api's River client, per riverui v0.23.0's `riverui.NewHandler` options, and starts it.
  - It returns `app.Route{Pattern: "/admin/river/", Handler: basicAuth(h, cfg.Admin.Password)}`.
  - When `cfg.Admin.Password` is empty it skips riverui and returns `basicAuth(http.NotFoundHandler(), "")`.
  - The constructor calls no `Track` and no flag, so it takes no analytics client.

- [ ] **Step 1: proposed tests** (written only when asked, each justified in the PR) in `auth_test.go` (`httptest`, with a stub `next` that writes 200 `ok`):
  - `TestBasicAuthNoHeader` → 401 with the `WWW-Authenticate` header.
  - `TestBasicAuthWrongPassword` (`admin`/`nope`) → 401.
  - `TestBasicAuthWrongUser` (`root`/right password) → 401.
  - `TestBasicAuthOK` (`admin`/right password) → 200 `ok`.
  - `TestBasicAuthDisabled`: password `""`, any credentials → 404, and `next` is never called.
  Then `cd server && go test ./internal/service/admin/ -count=1` → FAIL, implement → PASS. Add `admin.Module` to the api mode list. `cd server && go test ./cmd/... -run 'TestModesResolve|TestWorkerPeriodicKinds' -count=1` → PASS.
- [ ] **Step 2: River dashboard live.** Set `ADMIN_PASSWORD` in Infisical `prod` (`openssl rand -base64 24`), then merge the PR; the deploy job ships it. Check:
  - the admin route answers 401 without credentials and 200 with `admin` and `ADMIN_PASSWORD`;
  - the page lists the job kinds.
- [ ] **Step 3: PostHog project settings** (EU project, architecture decision 35):
  - Session replay is off in the project settings.
  - Sign in as the load-check test user from C-04b. Turn "Share usage data" off in web Settings, then save one item. PostHog's Activity view shows no event for that user's id afterwards.
  The `item_saved` check and the first server error in Error tracking are C-03 Step 8.
- [ ] **Step 4: Uptime and operator alerts.**
  - UptimeRobot: an HTTP(s) monitor on `https://<api-host>/healthz`, interval 5 min, alert contact = the operator's email.
  - Set `SNIPPLE_TELEGRAM_OPERATOR_CHAT_ID` in Infisical `prod` (the operator's chat id with the bot) and redeploy ("Change an env value and redeploy", `deploy/README.md`).
  - Note the current `AI_DAILY_BUDGET_USD`, set it to `0.000001`, and redeploy. Lane 3's `ops_alerts` runs on start and every 5 min. Within 10 min the operator's chat gets the spend alert (today's `app.ai_spend` already exceeds that budget after any save; if it is 0, save one URL first).
  - Restore the noted value and redeploy.
- [ ] **Step 5: Backups, one-time setup.** Create a private bucket in off-site object storage and a token limited to that bucket. On the VPS, configure the copy tool's remote with that token, install the Infisical CLI, and give the host a machine identity with read access to `prod`, its credentials in a root-only file. Put `deploy/backup.sh` on the host, root-only. Names, paths and commands are in the owner's private notes (`.scratch/`, never committed); the repo does not hold them. Check the tool can list the bucket.
- [ ] **Step 6: `deploy/backup.sh`** (`set -euo pipefail`; reads `SNIPPLE_DATABASE_MIGRATE_URL` from env):
  - `PG=postgres:$(docker run --rm postgres:17 psql "$SNIPPLE_DATABASE_MIGRATE_URL" -tAc 'show server_version_num' | cut -c1-2)`. The client major matches the hosted server.
  - `D=$(date -u +%F)`.
  - `docker run --rm $PG pg_dump "$SNIPPLE_DATABASE_MIGRATE_URL" -Fc -n app -T app.goose_db_version | <copy tool> rcat <bucket>/app-$D.dump`
  - `docker run --rm $PG pg_dump "$SNIPPLE_DATABASE_MIGRATE_URL" -Fc --data-only -t auth.users | <copy tool> rcat <bucket>/auth-users-$D.dump`
    D33 asked for `auth.users` because without it a restore fails the `app.users` foreign key. It is a separate dump because `pg_dump` ignores `-n` whenever `-t` is given. `goose_db_version` is left out because restores run `migrate` first.
  - `<copy tool> delete --min-age 30d <bucket>`
  - A nightly scheduled job on the host (early morning UTC) that logs in to Infisical with the host's identity and runs the script; the exact line is in the owner's private notes (`.scratch/`, never committed).
  - Run the scheduled command once by hand; the bucket lists today's `app-<date>.dump` and `auth-users-<date>.dump`.
- [ ] **Step 7: Restore test** (operator's laptop, with the repo checked out at the SHA `kamal app version` prints).
  1. Copy both dumps down: the copy tool on the host (`cat <bucket>/app-<date>.dump > app.dump`), and the same for `auth-users-<date>.dump`.
  2. `supabase db reset && bun run --cwd server migrate:local`. This gives a fresh local Supabase with the same schema.
  3. `L=postgresql://supabase_admin:postgres@127.0.0.1:54322/postgres` (the local superuser; `--disable-triggers` needs it).
  4. `pg_restore --data-only --disable-triggers --no-owner -d $L auth-users.dump`, then `pg_restore --data-only --disable-triggers --no-owner -d $L app.dump`. `auth.users` goes first; disabling triggers stops `auth.users` triggers from creating `app.users` rows twice.
  5. Run `select (select count(*) from auth.users), (select count(*) from app.users), (select count(*) from app.items), (select count(*) from app.collections)` locally and on hosted with `psql "$SNIPPLE_DATABASE_MIGRATE_URL"`. The numbers are equal (pre-launch, nothing changes in between).
  River jobs are not restored; `migrate` recreates the `river` schema empty.
  Write steps 1–5 into `deploy/README.md` "Restore".

**Done when:**
- `cd server && go test ./internal/service/admin/ ./cmd/... -count=1` passes.
- The Step 2 curls give 401 and 200.
- UptimeRobot shows the monitor up.
- The `ops_alerts` message arrived and `AI_DAILY_BUDGET_USD` is back at its noted value.
- The host's scheduled job list shows the nightly backup.
- Today's two dumps are in `<bucket>`.
- The Step 7 row counts match.
