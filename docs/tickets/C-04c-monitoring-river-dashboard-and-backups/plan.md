# C-04c: Monitoring, River dashboard and backups Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Monitoring, River dashboard and backups (split from C-04: Production deploy and operations)

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/phase-c-integrate-ship.md](../../plans/phase-c-integrate-ship.md) ("Global Constraints" apply to this ticket).

---

### C-04c: Monitoring, River dashboard and backups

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
  - `curl -s -o /dev/null -w '%{http_code}' https://snipple.caygnus.com/admin/river/` → 401;
  - `curl -s -u admin:$ADMIN_PASSWORD -o /dev/null -w '%{http_code}' https://snipple.caygnus.com/admin/river/` → 200;
  - the page lists the job kinds.
- [ ] **Step 3: PostHog project settings** (EU project, architecture decision 35):
  - Session replay is off in the project settings.
  - Sign in as the loadcheck user from C-04b. Turn "Share usage data" off in web Settings, then save one item. PostHog's Activity view shows no event for that user's id afterwards.
  The `item_saved` check and the first server error in Error tracking are C-03 Step 8.
- [ ] **Step 4: Uptime and operator alerts.**
  - UptimeRobot: an HTTP(s) monitor on `https://snipple.caygnus.com/healthz`, interval 5 min, alert contact = the operator's email.
  - Set `OPERATOR_TELEGRAM_CHAT_ID` in Infisical `prod` (the operator's chat id with the bot) and redeploy ("Change an env value and redeploy", `deploy/README.md`).
  - Note the current `AI_DAILY_BUDGET_USD`, set it to `0.000001`, and redeploy. Lane 3's `ops_alerts` runs on start and every 5 min. Within 10 min the operator's chat gets the spend alert (today's `app.ai_spend` already exceeds that budget after any save; if it is 0, save one URL first).
  - Restore the noted value and redeploy.
- [ ] **Step 5: Backups, one-time setup.**
  1. Cloudflare dashboard → R2: create bucket `snipple-backups` (private). Create an R2 API token with "Object Read & Write" on that bucket only.
  2. On the VPS, run `docker run --rm -it -v rclone-config:/config/rclone rclone/rclone config` and answer:
     - new remote `r2`;
     - storage `s3`, provider `Cloudflare`;
     - `env_auth` false; access key id and secret from the token;
     - endpoint `https://<account-id>.r2.cloudflarestorage.com`; `acl` private.
     Check: `docker run --rm -v rclone-config:/config/rclone rclone/rclone lsd r2:` lists `snipple-backups`.
  3. Install the Infisical CLI on the VPS. Create a machine identity `snipple-vps-backup` with read access to `prod`. Write its `INFISICAL_CLIENT_ID`, `INFISICAL_CLIENT_SECRET` and `INFISICAL_PROJECT_ID` to `/root/.infisical-backup.env` (mode 600).
  4. `scp deploy/backup.sh root@<VPS>:/opt/snipple/backup.sh && ssh root@<VPS> chmod 700 /opt/snipple/backup.sh`.
- [ ] **Step 6: `deploy/backup.sh`** (`set -euo pipefail`; reads `MIGRATE_DATABASE_URL` from env):
  - `PG=postgres:$(docker run --rm postgres:17 psql "$MIGRATE_DATABASE_URL" -tAc 'show server_version_num' | cut -c1-2)`. The client major matches the hosted server.
  - `D=$(date -u +%F)`.
  - `docker run --rm $PG pg_dump "$MIGRATE_DATABASE_URL" -Fc -n app -T app.goose_db_version | docker run --rm -i -v rclone-config:/config/rclone rclone/rclone rcat r2:snipple-backups/app-$D.dump`
  - `docker run --rm $PG pg_dump "$MIGRATE_DATABASE_URL" -Fc --data-only -t auth.users | docker run --rm -i -v rclone-config:/config/rclone rclone/rclone rcat r2:snipple-backups/auth-users-$D.dump`
    D33 asked for `auth.users` because without it a restore fails the `app.users` foreign key. It is a separate dump because `pg_dump` ignores `-n` whenever `-t` is given. `goose_db_version` is left out because restores run `migrate` first.
  - `docker run --rm -v rclone-config:/config/rclone rclone/rclone delete --min-age 30d r2:snipple-backups`
  - Root crontab:
    `15 3 * * * . /root/.infisical-backup.env && INFISICAL_TOKEN=$(infisical login --method=universal-auth --client-id="$INFISICAL_CLIENT_ID" --client-secret="$INFISICAL_CLIENT_SECRET" --silent --plain) infisical run --env=prod --projectId="$INFISICAL_PROJECT_ID" -- /opt/snipple/backup.sh >> /var/log/snipple-backup.log 2>&1`
  - Run that line once by hand. `docker run --rm -v rclone-config:/config/rclone rclone/rclone ls r2:snipple-backups` lists today's `app-<date>.dump` and `auth-users-<date>.dump`.
- [ ] **Step 7: Restore test** (operator's laptop, with the repo checked out at the SHA `kamal app version` prints).
  1. Copy both dumps down: `ssh root@<VPS> 'docker run --rm -v rclone-config:/config/rclone rclone/rclone cat r2:snipple-backups/app-<date>.dump' > app.dump`, and the same for `auth-users-<date>.dump`.
  2. `supabase db reset && bun run --cwd server migrate:local`. This gives a fresh local Supabase with the same schema.
  3. `L=postgresql://supabase_admin:postgres@127.0.0.1:54322/postgres` (the local superuser; `--disable-triggers` needs it).
  4. `pg_restore --data-only --disable-triggers --no-owner -d $L auth-users.dump`, then `pg_restore --data-only --disable-triggers --no-owner -d $L app.dump`. `auth.users` goes first; disabling triggers stops `auth.users` triggers from creating `app.users` rows twice.
  5. Run `select (select count(*) from auth.users), (select count(*) from app.users), (select count(*) from app.items), (select count(*) from app.collections)` locally and on hosted with `psql "$MIGRATE_DATABASE_URL"`. The numbers are equal (pre-launch, nothing changes in between).
  River jobs are not restored; `migrate` recreates the `river` schema empty.
  Write steps 1–5 into `deploy/README.md` "Restore".

**Done when:**
- `cd server && go test ./internal/service/admin/ ./cmd/... -count=1` passes.
- The Step 2 curls give 401 and 200.
- UptimeRobot shows the monitor up.
- The `ops_alerts` message arrived and `AI_DAILY_BUDGET_USD` is back at its noted value.
- `crontab -l` on the VPS shows the `15 3 * * *` line.
- Today's two dumps are in `r2:snipple-backups`.
- The Step 7 row counts match.
