# Deploy


The operator guide: how Snipple is deployed, and how to run, change and recover it. The decisions behind it are in [`docs/architecture.md`](../docs/architecture.md) ("Deployment", decisions 7, 15, 24, 39, 58 to 67); this file is the how.

**Status:** pieces marked _(C-04a)_ and the like are tickets, not built yet. Today the repo has one environment's Kamal config, the Dockerfiles, the Compose file and the parity check. Nothing is deployed.

**Lean start (decision 67):** the first deploy is one production environment on one dedicated VPS. One Kamal destination, one Supabase project, Infisical `prod` as the only hosted environment, no staging. Until the pipeline exists you deploy by hand with `kamal deploy`. Staging is added later behind a switch (see "Environments"). Things the owner has not decided are marked **OPEN OWNER CHOICE** and collected in "Open owner choices" below.

## How it works

```mermaid
flowchart LR
    subgraph CF["Cloudflare: static, deploys on its own, stays up when the VPS is down"]
        web["web host<br/>/ marketing site<br/>/app web app<br/>/c/* forwarded to the API"]
    end
    subgraph VPS["Your VPS: Docker, Kamal 2"]
        proxy["kamal-proxy<br/>TLS, routes by hostname"]
        api["api"]
        worker["worker<br/>River jobs, Telegram poller"]
        fetcher["fetcher"]
        egress["egress proxy"]
        media[("media volume<br/>a cache, not backed up")]
    end
    sb[("Supabase prod project<br/>Postgres and Auth")]
    ai["Vercel AI Gateway"]
    net(("the internet"))

    web --> proxy
    proxy -->|"api host"| api
    api --> sb
    worker --> sb
    worker --> ai
    fetcher --> egress --> net
```

- **Cloudflare** serves the marketing site and the web app as static files behind one small Worker (decision 63). It has its own deploy and no secrets.
- **The VPS** runs the Go server as three roles from two images: `api` (behind kamal-proxy), `worker` and `fetcher`, plus the `egress-proxy` accessory (decision 39). **OPEN OWNER CHOICE:** whether the `fetcher` role runs at launch (see "VPS size").
- **Supabase** holds Postgres and Auth, in the VPS's region.
- **AI** calls go to your Vercel AI Gateway key.

## Environments

One at first: production (decision 67). Staging is the second Kamal destination of decision 62 and comes back behind a switch, as decision 64 did for the web: the repository variable `API_STAGING=on` turns on the staging destination and its deploy jobs _(C-04a writes both; it stays off until set)_. With it on, decision 62 applies unchanged: staging deploys automatically and production waits for the owner's approval on its smoke checks. Turn it on before real users depend on the service; it needs a second Supabase project, an Infisical `staging` environment, a GitHub `staging` environment and a second API host.

| | Production (now) | Staging (later, behind `API_STAGING`) |
|---|---|---|
| API | `<api-host>` | its own host |
| Kamal service | `snipple` | `snipple-staging` |
| Supabase project | `snipple` | `snipple-staging` |
| Infisical environment | `prod` | `staging` |
| Telegram bot | test bot until go-live (C-07) | test bot |
| Resource limits | full | low, so it can't starve production |
| Deploys | by hand, then after the owner approves | automatically on every green `main` |

Until go-live nobody but the owner uses the production instance, so the lane checks that name "staging" in their tickets (L4A-16, L4B-13, L5-10) run against it. Real hostnames are not written in this repo: they are config values kept in Infisical and the owner's private notes. The API host is a DNS-only record to the VPS, so kamal-proxy gets its own Let's Encrypt certificate.

## The pipeline

```text
green CI on main
  ▼
build ×3 in parallel: server, fetcher, egress-proxy          (C-04d)
  multi-arch, pushed by digest, cosign-signed, provenance attached
  ▼  the same digests go down; nothing is rebuilt
[staging:  migrate ─▶ deploy ─▶ smoke]   only with API_STAGING=on         (C-04a)
  ▼
production:  migrate ─▶ deploy ─▶ smoke                      (waits for you)   (C-04a)
```

- Images are built once, so production runs the exact bytes that were built and signed (and, with staging on, the bytes staging tested).
- Production waits for the owner's approval on the GitHub `production` environment. Without it nothing in production changes; the images are already built and signed.
- Each environment's jobs run one at a time (`concurrency` per environment).
- Until this pipeline is built, you deploy by hand (next sections).
- The web deploy (`web.yml`) is separate from this one. It starts production-only, with the owner's approval on the `production` environment; the repository variable `WEB_STAGING=on` adds staging first (decision 64; `apps/edge/README.md`).

## First deploy checklist (C-01)

The owner does these once, in this order, from their own machine. The secret names and folders are in [docs/secrets.md](../docs/secrets.md); the web side is in [apps/edge/README.md](../apps/edge/README.md). Keep the provider, region and address in private notes, not in this repo.

1. **VPS and a `deploy` user.** One dedicated VPS, month to month, sized as in "VPS size", in the Supabase project's region. Ubuntu 24.04. Create a `deploy` user, SSH key access only, no password login. Allow inbound SSH, HTTP and HTTPS only. Add 2 GB of swap as a cushion.
2. **Docker.** Install Docker Engine on the VPS and add `deploy` to the `docker` group. (`kamal setup` can install it itself only when the user may `sudo`; installing it first is the sure path.)
3. **DNS.** An A record (and AAAA if the VPS has IPv6) for `<api-host>` to the VPS, DNS-only, not proxied. The web host is the Worker's, not the VPS's.
4. **Supabase project.** One project, `snipple`, in the VPS's region. Note the session pooler connection (port 5432, never the transaction pooler), the owner database login, the URL and the keys.
5. **Infisical folders.** In Infisical `prod`, every folder and key `docs/secrets.md` lists for the server and for `/deploy`, with the hosted values from `deploy/.env.example`. Until go-live: the test Telegram bot's token and username. Set `pool_max_conns` on `DATABASE_URL` (see "Database pool").
6. **Your machine.** Docker running, and Kamal: `gem install kamal -v 2.12.0` on Ruby 3.2 or newer (macOS ships 2.6, which is too old). Run `infisical login` and set `INFISICAL_PROJECT_ID` in your shell. Run Kamal only as `bun run kamal <command>`: it reads everything else from Infisical `prod`, including `DEPLOY_HOST`, `DEPLOY_USER`, `API_HOST` and `KAMAL_REGISTRY_PASSWORD` in `/deploy`. `bun run secrets:check --env=prod` lists what is still missing.
7. **Images.** Every green push to `main` publishes all three, tagged with the commit SHA. Check out a clean `main` commit whose `deploy` workflow run is green; Kamal uses the images of the commit you are on. `VERSION=<sha>` in front of a command picks another one.
8. **`kamal setup`.** `bun run kamal accessory boot egress-proxy`, then `bun run kamal setup --skip-push`. The pre-deploy hook creates the fetcher's network, runs the migration, and fails with a hint while the proxy is missing. `setup` starts the fetcher too; to keep it off at launch, run `bun run kamal accessory stop fetcher` afterwards.
9. **Health check.** `curl -s https://<api-host>/healthz` prints `{"ok":true}`, and `curl -s https://<api-host>/v1/config` names the hosted Supabase URL. Then sign in once from a client and save one link.

## Deploying

- **Normally you do nothing, once the pipeline is built _(C-04a)_.** Merge to `main`; when CI is green the pipeline builds and, after your approval (next section), deploys production.
- **By hand** (the first deploys, or when the pipeline is down): `bun run kamal deploy --skip-push` on the commit to deploy, as in step 7 above (once C-04a splits the destination files, add `-d production`). The pre-deploy hook runs the migration first, as in the pipeline.
- **Change an env value:** edit it in Infisical `prod`, then redeploy; every `bun run kamal` reads Infisical again. Only the names in `config/deploy.yml` reach the server.
- **The fetcher and the egress proxy** are accessories, so a deploy leaves them as they are. To update one: `bun run kamal accessory reboot <name>`. After the proxy, deploy again: the pre-deploy hook is what connects it to the fetcher's network.
- **Zero downtime:** kamal-proxy starts the new `api`, waits for `/healthz`, drains the old one, then switches. The `worker` gets a grace period (`stop-timeout`) to finish running jobs on SIGTERM; River's stuck-job rescue picks up anything cut off. C-04b proves a deploy under load drops nothing.

## VPS size

From a load test on 2026-12-14: a laptop, the repo's own images, a stubbed AI Gateway and a stubbed fetcher, 50 to 200 users. The full report is in the owner's notes, not in the repo. It is not a VPS measurement: a VPS core is slower (about a third of that laptop, an estimate), and a real Gateway, a real Supabase round trip and real platform blocking were not tested.

- **CPU is not the limit.** At the realistic peak for 200 users the api used about 1% of a core and under 30 MB; at 30 times that peak (about 265 requests a second) 13% of a core. More cores gave the same results.
- **RAM and the fetcher decide.** The fetcher runs yt-dlp and ffmpeg, up to 4 at once (60 to 75 MB per yt-dlp, 40 to 60 MB per ffmpeg; a worst case of 0.6 to 1 GB), and a deploy briefly doubles the api and worker.

| Plan | Fetcher off | Fetcher on |
|---|---|---|
| 2 vCPU / 2 GB | fits (about 0.7 GB with the OS) | not recommended: 1.5 to 1.8 GB worst case, no room for page cache, the OOM killer becomes a risk |
| 4 vCPU / 4 GB | fits | fits with headroom |
| 2 vCPU / 8 GB | fits | fits easily; matches this RAM-heavy, CPU-light workload best |

**OPEN OWNER CHOICE:** whether the fetcher is on at launch, and so which plan. Fetcher off means saves that arrive as a bare link (no page text) stay `queued` until it is on; uploads with page text still process. If unsure, 2 vCPU / 2 GB with the fetcher off is the cheapest start and can be resized when the fetcher is turned on. Hosting is month to month so the plan can change.

Signs to upgrade: memory used above about 75% for more than a few minutes or any `OOMKilled` container; the api above 60% of a core; API read p95 above 500 ms; River `process_item` waits above a minute outside imports; database connections above about 70% of the Supabase plan's limit.

### Follow-ups before go-live (not built)

- **Database pool.** pgx sizes the pool as `max(4, CPUs)` per process unless the URL says otherwise. Set it explicitly with `pool_max_conns` on `DATABASE_URL` (the load test suggests about 10 for the api and 6 for the worker). Plan for about 14 connections during a deploy overlap (two api and two worker containers), and check that against the Supabase plan's limit (not yet verified).
- **Per-container limits.** `config/deploy.yml` has none yet (`deploy/compose.yaml` does). Add them to the destination files _(C-04a)_: api 256 to 512 MB, worker 512 MB, fetcher 1 GB with its CPU cap, egress proxy 64 to 128 MB.

### Instagram pacing and imports

The fetcher fetches one Instagram link at a time, 20 to 45 seconds apart: about 2 a minute, or 2,000 to 2,700 a day, by design. Faster means more risk of the platform blocking the VPS, not more hardware. What it means:

- A live save of an Instagram link waits (status `queued`) behind that pace; a burst of saves queues for minutes.
- A 300-link import of bare Instagram links takes about 2.7 hours to fetch in full. The import itself, and searching the saves from the metadata the export carries, do not wait for that.
- Datacenter addresses are often blocked by Instagram, YouTube and TikTok. Not tested yet; the first live fetches from the VPS (C-03) show what is blocked.

## Approving production

GitHub → Actions → the run → "Review deployments" → select `production` → Approve. Only the owner is a required reviewer, and only `main` can deploy there. With `API_STAGING=on`, check that staging's smoke job is green first; without it, check the build and the dry run output.

## Rollback

Run the `rollback.yml` workflow (Actions → Run workflow) with an `environment` and a `version` (a full commit SHA whose images exist) _(C-04a)_. It redeploys that version without building or migrating, and a production rollback needs the same approval. By hand: `bun run kamal rollback <sha>` (add `-d production` once C-04a has split the destination files).

Migrations are additive, so an older version runs on the newer schema (C-02). Roll back code, not the database.

## Migrations

Each environment's pipeline runs `/migrate` from the new server image as its own job, in a one-off container. That container is the only one holding the environment's owner database credentials. A failed migration stops that environment's deploy and the old version keeps running: fix it and deploy again. Kamal's `pre-deploy` hook (`.kamal/hooks/pre-deploy`) runs the same command for manual deploys; goose makes the second run a no-op. The server never migrates itself on start (decision 24).

## Logs

`bun run kamal app logs --roles=api` (or `worker`); `bun run kamal accessory logs fetcher`; `bun run kamal app details` shows what is running (add `-d production` once C-04a has split the destination files). Monitoring is below.

## Secrets

The map of every secret, its Infisical environment and folder, who reads it and the exceptions is [docs/secrets.md](../docs/secrets.md).

Secrets live in Infisical, one environment per destination (`prod` only at first), and never in git. **The repository is public**: a secret committed once is public even after it is deleted. `bun tooling/secrets/check.ts` (part of `bun run lint`) catches the common formats, and GitHub secret scanning with push protection is on. If one leaks, rotate it first, then clean up.

- **Kamal** gets them from `bun run kamal`, which runs it under `infisical run`; `.kamal/secrets` holds only names, never values.
- **CI** logs in to Infisical with GitHub OIDC, a separate machine identity per environment, each allowed only its own environment. With staging on, a staging job cannot read production secrets. No Infisical client secret is stored _(C-04a)_.
- **The web deploy** (`web.yml`, `apps/edge/README.md`) keeps nothing secret in GitHub: its Cloudflare credentials, hosts and URLs live in Infisical under the `/web` folder of each environment, and the job reads them through the same OIDC login. GitHub holds the switches `WEB_DEPLOY` and `WEB_STAGING` and, on each GitHub environment, two non-secret pointers, `INFISICAL_PROJECT_ID` and `INFISICAL_IDENTITY_ID` (decision 65).
- **Actions secrets:** none. The SSH deploy key is `DEPLOY_SSH_PRIVATE_KEY` in Infisical `/deploy`, read through the same OIDC login (decision 66, _C-04a_).
- **Self-host** uses `deploy/.env` (git-ignored). Lines marked `#secret` in `deploy/.env.example` are secrets; the example holds placeholders only.
- New setting? Add it to `.env.example` with a placeholder, to `config/deploy.yml`, and to `deploy/compose.yaml`; the parity check below keeps them in step.

## Images

`snipple-server`, `snipple-fetcher` and `snipple-egress-proxy` are built for `linux/amd64` and `linux/arm64` under one tag (plans D58), so the VPS and ARM self-hosters pull the right one. They are tagged with the commit SHA, pushed by digest, signed with keyless cosign and carry build provenance _(C-04d)_. Verify one with `cosign verify` against the repo's workflow identity (the exact command is in C-04d). Until C-04a, `config/deploy.yml` builds `amd64` only.

Every green push to `main` runs the `build` job of `.github/workflows/deploy.yml`: three legs in parallel, one per image, each pushing only `ghcr.io/omkar273/snipple-<name>:<commit sha>`, then signing the digest and attaching build provenance. The `digests` job collects the three `image@sha256:…` references as its outputs (`server`, `fetcher`, `egress_proxy`) for the deploy jobs. Verify an image by its digest:

```bash
cosign verify ghcr.io/omkar273/snipple-server@<digest> --certificate-identity-regexp 'https://github.com/omkar273/snipple/.*' --certificate-oidc-issuer https://token.actions.githubusercontent.com
```

```bash
gh attestation verify oci://ghcr.io/omkar273/snipple-server@<digest> -R omkar273/snipple
```

```bash
docker buildx imagetools inspect ghcr.io/omkar273/snipple-server:<sha>
```

The three packages are public. The `:buildcache` tag in each package is the layer cache, not an image to deploy.

## The fetcher is isolated

The fetcher downloads from arbitrary URLs, so it runs on its own Docker network (`fetchnet`, internal) whose only exit is the smokescreen egress proxy. The proxy refuses private addresses, so a hostile link cannot reach the database, the other containers or cloud metadata (decision 7). The pre-deploy hook creates the network and connects the proxy to it. The `worker`, which calls the fetcher, joins it as a second network; that needs Docker 25 or newer on the VPS.

## Monitoring

Hosts, monitor names and the operator's contacts stay in private notes. What to set up, once, per live environment _(C-04c, owner steps)_:

- **Uptime:** an HTTP(s) monitor in UptimeRobot on `https://<api-host>/healthz`, every 5 minutes, alerting the operator's email.
- **Operator alerts:** set `SNIPPLE_TELEGRAM_OPERATOR_CHAT_ID` in Infisical and redeploy. To prove the `ops_alerts` job fires: note `SNIPPLE_AI_DAILY_BUDGET_USD`, set it to `0.000001`, redeploy, wait up to 10 minutes for the spend alert in the operator's chat (save one URL first if today's spend is 0), then put the noted value back and redeploy.
- **PostHog:** session replay off in the project settings. Turning "Share usage data" off in the web Settings stops that user's events.

## River dashboard

The api serves River's own UI at `https://<api-host>/admin/river/`, behind HTTP basic auth: user `admin`, password `SNIPPLE_ADMIN_PASSWORD` (`openssl rand -base64 24`, kept in Infisical `/app`). With the password empty, which is the self-host default, the route answers 404. Check after a deploy:

```sh
curl -s -o /dev/null -w '%{http_code}\n' https://<api-host>/admin/river/                          # 401
curl -s -o /dev/null -w '%{http_code}\n' -u "admin:$ADMIN_PASSWORD" https://<api-host>/admin/river/  # 200
```

The page lists queues and job kinds, and lets you retry or cancel a stuck job.

## Backups

- **Postgres** is the only thing backed up: a nightly dump to off-site object storage with a retention window (decision 61). Supabase's free tier has no backups of its own.
- **The `media` volume is a cache.** It is not backed up; files are deleted within 24 hours of processing, and everything useful is in Postgres. Losing the volume loses no user data.

`deploy/backup.sh <rclone-remote:bucket>` writes two dumps, `app-<date>.dump` (schema `app`, without `goose_db_version`, since a restore runs `migrate` first) and `auth-users-<date>.dump` (the `auth.users` data, which `app.users` references). They are two dumps because `pg_dump` ignores `-n` when `-t` is given. It needs Docker, `rclone` and `SNIPPLE_DATABASE_MIGRATE_URL`; the `pg_dump` client major version follows the hosted server. It then deletes dumps older than `BACKUP_RETENTION` (default `30d`).

One-time setup on the VPS _(owner step)_: a private bucket and a token limited to it, an `rclone` remote that uses the token, the Infisical CLI, and a machine identity with read access to `prod`, its credentials in a root-only file, plus `backup.sh` kept root-only. Names and credentials stay in private notes. The nightly job (early morning UTC) logs in to Infisical with that identity and runs the script, in this shape:

```sh
infisical run --env=prod --path=/supabase -- /path/to/backup.sh <remote:bucket>
```

Run it once by hand, then list the bucket: today's two dumps are there.

## Restore

From a laptop with this repo at the SHA `kamal app version` prints, and `supabase`, `psql` and `pg_restore` installed _(owner step: the first run is the restore test)_:

1. Copy both dumps down: `rclone cat <remote:bucket>/app-<date>.dump > app.dump`, and the same for `auth-users-<date>.dump` into `auth-users.dump`.
2. `supabase db reset && bun run --cwd server migrate:local` gives a fresh local Supabase with the same schema.
3. `L=postgresql://supabase_admin:postgres@127.0.0.1:54322/postgres`, the local superuser that `--disable-triggers` needs.
4. `pg_restore --data-only --disable-triggers --no-owner -d $L auth-users.dump`, then the same with `app.dump`. `auth.users` goes first, and disabling triggers stops the `auth.users` triggers from creating `app.users` rows a second time.
5. Compare counts locally and on hosted (`psql "$SNIPPLE_DATABASE_MIGRATE_URL"`); they match when nothing changed in between:

   ```sql
   select (select count(*) from auth.users), (select count(*) from app.users),
          (select count(*) from app.items), (select count(*) from app.collections);
   ```

River jobs are not restored; `migrate` recreates the `river` schema empty.

## Self-host: Docker Compose

The same images run with Compose and Caddy for TLS. Self-hosting is best-effort until after launch; the path stays working because local runs and CI use it.

```sh
cp deploy/.env.example deploy/.env   # fill in the values; lines marked #secret are secrets
bun run up                           # migrate, then build and start everything
```

Caddy gets the HTTPS certificate for `API_HOST` and forwards to the API. Compose restarts a container on update, so there are a few seconds of downtime. The `api` serves no web UI (decision 60): self-hosters use the Android app or extension, or build `apps/web` themselves with `PUBLIC_API_URL`. The full guide is [`docs/self-host.md`](../docs/self-host.md) _(C-05 tests it on a fresh machine)_.

## Load check

`server/cmd/loadcheck` proves a deploy and a rollback drop no request (decision 39). It runs `-c` clients for `-d` against `/healthz`, `GET /v1/config` and an authenticated `GET /v1/items?limit=1`, prints one `ERR <path> <status or error>` line per failure and ends with `requests=<n> errors=<n>`. Exit 0: no errors. Exit 1: any error. Exit 2: a missing `-url` or `SNIPPLE_TOKEN`.

The token belongs to a dedicated test user (credentials only in Infisical; C-09 deletes the user). Mint a fresh token before each run; the default lifetime covers 180 s.

```bash
export SNIPPLE_TOKEN=<token of the load-check test user>
PREV=$(kamal app version -d production)        # the version running now
# save 3 public YouTube links as the test user (POST /v1/items); note the 3 item ids
cd server && go run ./cmd/loadcheck -url https://<api-host> -c 20 -d 180s &
# within 10 s, deploy a new build; if none is waiting, redeploy the same one:
kamal deploy -d production --skip-push --version=$PREV
```

Pass when all of these hold:

- loadcheck exits 0;
- the 3 items reach a final status (`ready`, `failed`, `needs_retry` or `blocked`) via `GET /v1/items/<id>`;
- 10 min after the deploy both print 0:
  - `psql "$SNIPPLE_DATABASE_MIGRATE_URL" -tAc "select count(*) from app.items where status in ('fetching','processing')"`
  - `psql "$SNIPPLE_DATABASE_MIGRATE_URL" -tAc "select count(*) from river.river_job where state = 'running' and attempted_at < now() - interval '10 minutes'"`
- exactly one Telegram poller: `kamal app details --roles=worker -d production` lists one container, and `/start` to the bot from an unlinked chat gets exactly one reply within 30 s.

Then repeat with a fresh token and `kamal rollback -d production <the SHA before the deploy>` in place of the deploy (`kamal app containers -d production` lists it).

Recorded output _(to fill in after the first deploy; not yet run)_:

| Run | Date | loadcheck summary | Items final | Stuck rows after 10 min | Pollers |
|---|---|---|---|---|---|
| Deploy | _TODO(owner)_ | _TODO(owner)_ | _TODO(owner)_ | _TODO(owner)_ | _TODO(owner)_ |
| Rollback | _TODO(owner)_ | _TODO(owner)_ | _TODO(owner)_ | _TODO(owner)_ | _TODO(owner)_ |

## Checks

`bun deploy/check-parity.ts` fails when image names, env names or the secret list differ between `config/deploy.yml`, `deploy/compose.yaml` and `deploy/.env.example`. CI runs it.

## What exists, and what is a ticket

| | State |
|---|---|
| `config/deploy.yml`, `.kamal/`, Dockerfiles, egress proxy, `deploy/compose.yaml`, parity check, CI image build | Built, one environment |
| First VPS, DNS, one Supabase project, Infisical `prod`, first deploy by hand | C-01 |
| Parallel build, signing, provenance | C-04d |
| Production pipeline (and the staging one, off until `API_STAGING=on`), OIDC, `rollback.yml`, destination files, production settings | C-04a |
| Deploy under load, then a rollback, drop nothing | C-04b |
| River dashboard route and `backup.sh` | Built |
| Uptime monitor, `ops_alerts` check, bucket, nightly job on the host, restore test | C-04c, owner steps |
| Edge Worker, one Cloudflare deploy for the site and web app | Built |
| Self-host guide, tested by someone who did not build the server | C-05 |

## Open owner choices

Not decided; nothing in the repo assumes an answer.

- **OPEN OWNER CHOICE: the fetcher at launch.** On or off, and with it the VPS plan (2 vCPU / 2 GB off; 4 vCPU / 4 GB or 2 vCPU / 8 GB on). See "VPS size".
- **OPEN OWNER CHOICE: when staging comes back.** The switch is `API_STAGING=on`; the cost is a second Supabase project, a second API host and a second Infisical environment.
- **OPEN OWNER CHOICE: the hosting provider and region.** Month to month, one dedicated VPS; kept in private notes, never in the repo.
