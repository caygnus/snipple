# Deploy


The operator guide: how Snipple is deployed, and how to run, change and recover it. The decisions behind it are in [`docs/architecture.md`](../docs/architecture.md) ("Deployment", decisions 7, 15, 24, 39, 58 to 63); this file is the how.

**Status:** pieces marked _(C-04a)_ and the like are tickets, not built yet. Today the repo has one environment's Kamal config, the Dockerfiles, the Compose file and the parity check. Nothing is deployed.

## How it works

```text
 Cloudflare (static, deploys on its own)            Your VPS (Docker, Kamal 2)                 Supabase
 ┌───────────────────────────────────┐   ┌────────────────────────────────────────────┐   ┌──────────┐
 │ web host                          │   │ kamal-proxy: TLS, routes by hostname       │   │ staging  │
 │   /      marketing site           │   │   <api-host>           → production api    │──▶│ project  │
 │   /app   web app                  │──▶│   <staging-api-host>   → staging api       │   ├──────────┤
 │   /c/*   forwarded to the API     │   │ worker  (River jobs, Telegram poller)      │──▶│ prod     │
 └───────────────────────────────────┘   │ fetcher ──▶ egress proxy ──▶ the internet  │   │ project  │
   stays up when the VPS is down         │ media volume (a cache, not backed up)      │   └──────────┘
                                         └────────────────────────────────────────────┘
```

- **Cloudflare** serves the marketing site and the web app as static files behind one small Worker (decision 63). It has its own deploy and no secrets.
- **The VPS** runs the Go server as three roles from two images: `api` (behind kamal-proxy), `worker` and `fetcher`, plus the `egress-proxy` accessory (decision 39).
- **Supabase** holds Postgres and Auth, one project per environment, in the VPS's region.
- **AI** calls go to your Vercel AI Gateway key.

## Environments

Staging and production share the VPS as two Kamal destinations (decision 62). `config/deploy.yml` holds what is shared; `config/deploy.staging.yml` and `config/deploy.production.yml` set the host, service name and limits _(C-04a)_.

| | Staging | Production |
|---|---|---|
| Web | its own host | `<web-host>` |
| API | its own host | `<api-host>` |
| Kamal service | `snipple-staging` | `snipple` |
| Supabase project | `snipple-staging` | `snipple` |
| Infisical environment | `staging` | `prod` |
| Telegram bot, Dodo | test bot, `test_mode` | production bot, live later |
| Resource limits | low, so it can't starve production | full |
| Deploys | automatically on every green `main` | after the owner approves |

Each environment has its own containers, `media` volume, fetcher network and egress proxy. Real hostnames are not written in this repo: they are config values kept in Infisical and the owner's private notes. The API hosts are DNS-only records to the VPS, so kamal-proxy gets its own Let's Encrypt certificates.

## The pipeline

```text
green CI on main
  ▼
build ×3 in parallel: server, fetcher, egress-proxy          (C-04d)
  multi-arch, pushed by digest, cosign-signed, provenance attached
  ▼  the same digests go down; nothing is rebuilt
staging:     migrate ─▶ deploy ─▶ smoke                      (automatic)       (C-04a)
  ▼
production:  migrate ─▶ deploy ─▶ smoke                      (waits for you)   (C-04a)
```

- Images are built once, so production runs the exact bytes staging tested.
- Production waits for the owner's approval on the GitHub `production` environment. Without it nothing in production changes; the images are already built and signed.
- Each environment's jobs run one at a time (`concurrency` per environment).
- The web deploy (`web.yml`) is separate from this one. It starts production-only, with the owner's approval on the `production` environment; the repository variable `WEB_STAGING=on` adds staging first, as above (decision 64; `apps/edge/README.md`).

## First setup (C-01)

Once, from the owner's machine:

1. A VPS with enough RAM for both environments, in the Supabase projects' region. Allow inbound SSH, HTTP and HTTPS only. Keep the provider, region and address in private notes, not in this repo.
2. DNS: A/AAAA for each environment's API host, DNS-only. The web hosts are the Worker's.
3. Two Supabase projects, `snipple-staging` and `snipple`, and two Infisical environments, `staging` and `prod`, each holding every variable in `deploy/.env.example` for its own project.
4. Set `DEPLOY_HOST`, `DEPLOY_USER` and `INFISICAL_PROJECT_ID` in your shell, plus `SITE_DOMAIN`, which Kamal reads as the API host until C-04a moves it into the destination files. `KAMAL_REGISTRY_PASSWORD` is read from Infisical (`/deploy`), not your shell; `.kamal/secrets` exports each folder of `docs/secrets.md`.
5. Boot the accessories, then deploy: `kamal accessory boot egress-proxy`, `kamal accessory boot fetcher`, then `kamal setup`. The pre-deploy hook fails with that hint while the proxy is missing.
6. Images are published to `ghcr.io/omkar273/`. They are meant to be public: after the first push, set each of the three packages to public once (profile → Packages → package → Change visibility). The Dockerfiles carry the repo and licence labels GHCR uses to link a package.

## Deploying

- **Normally you do nothing.** Merge to `main`; once CI is green the pipeline deploys staging. When staging's smoke checks pass, approve production (next section).
- **By hand** (first setup, or when the pipeline is down): `kamal deploy -d staging` or `kamal deploy -d production`. The pre-deploy hook runs the migration first, as in the pipeline.
- **Change an env value:** edit it in the right Infisical environment, then redeploy that destination.
- **Zero downtime:** kamal-proxy starts the new `api`, waits for `/healthz`, drains the old one, then switches. The `worker` gets a grace period (`stop-timeout`) to finish running jobs on SIGTERM; River's stuck-job rescue picks up anything cut off. C-04b proves a deploy under load drops nothing.

## Approving production

GitHub → Actions → the run → "Review deployments" → select `production` → Approve. Only the owner is a required reviewer, and only `main` can deploy there. Check that staging's smoke job is green first.

## Rollback

Run the `rollback.yml` workflow (Actions → Run workflow) with an `environment` and a `version` (a full commit SHA whose images exist) _(C-04a)_. It redeploys that version without building or migrating, and a production rollback needs the same approval. By hand: `kamal rollback -d <environment> <sha>`.

Migrations are additive, so an older version runs on the newer schema (C-02). Roll back code, not the database.

## Migrations

Each environment's pipeline runs `snipple migrate` as its own job, from the new server image, in a one-off container. That container is the only one holding the environment's owner database credentials. A failed migration stops that environment's deploy and the old version keeps running: fix it and deploy again. Kamal's `pre-deploy` hook (`.kamal/hooks/pre-deploy`) runs the same command for manual deploys; goose makes the second run a no-op. The server never migrates itself on start (decision 24).

## Logs

`kamal app logs -d <environment> --roles=api` (or `worker`); `kamal accessory logs fetcher -d <environment>`; `kamal app details -d <environment>` shows what is running. Monitoring and uptime checks arrive with C-04c; their details stay in private notes.

## Secrets

The map of every secret, its Infisical environment and folder, who reads it and the exceptions is [docs/secrets.md](../docs/secrets.md).

Secrets live in Infisical, one environment per destination, and never in git. **The repository is public**: a secret committed once is public even after it is deleted. `bun tooling/secrets/check.ts` (part of `bun run lint`) catches the common formats, and GitHub secret scanning with push protection is on. If one leaks, rotate it first, then clean up.

- **Kamal** reads them through `.kamal/secrets`, which holds only `infisical export` references, never values.
- **CI** logs in to Infisical with GitHub OIDC, a separate machine identity per environment, each allowed only its own environment. A staging job cannot read production secrets, and no Infisical client secret is stored _(C-04a)_.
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

The first run creates the three packages as private: set each to public once (see First setup). The `:buildcache` tag in each package is the layer cache, not an image to deploy.

## The fetcher is isolated

The fetcher downloads from arbitrary URLs, so it runs on its own Docker network (`fetchnet`, internal) whose only exit is the smokescreen egress proxy. The proxy refuses private addresses, so a hostile link cannot reach the database, the other containers or cloud metadata (decision 7). The pre-deploy hook creates the network and connects the proxy to it.

## Backups

- **Postgres** is the only thing backed up: a nightly dump to off-site storage with a retention window _(C-04c, decision 61)_; where it goes stays in private notes. Supabase's free tier has no backups of its own.
- **The `media` volume is a cache.** It is not backed up; files are deleted within 24 hours of processing, and everything useful is in Postgres. Losing the volume loses no user data.

## Self-host: Docker Compose

The same images run with Compose and Caddy for TLS. Self-hosting is best-effort until after launch; the path stays working because local runs and CI use it.

```sh
cp deploy/.env.example deploy/.env   # fill in the values; lines marked #secret are secrets
bun run up                           # migrate, then build and start everything
```

Caddy gets the HTTPS certificate for `SITE_DOMAIN` and forwards to the API. Compose restarts a container on update, so there are a few seconds of downtime. The `api` serves no web UI (decision 60): self-hosters use the Android app or extension, or build `apps/web` themselves with `PUBLIC_API_URL`. The full guide is [`docs/self-host.md`](../docs/self-host.md) _(C-05 tests it on a fresh machine)_.

## Checks

`bun deploy/check-parity.ts` fails when image names, env names or the secret list differ between `config/deploy.yml`, `deploy/compose.yaml` and `deploy/.env.example`. CI runs it.

## What exists, and what is a ticket

| | State |
|---|---|
| `config/deploy.yml`, `.kamal/`, Dockerfiles, egress proxy, `deploy/compose.yaml`, parity check, CI image build | Built, one environment |
| First VPS, DNS, two Supabase projects, two Infisical environments, first staging deploy | C-01 |
| Parallel build, signing, provenance | C-04d |
| Staging and production pipeline, OIDC, `rollback.yml`, destination files, production settings | C-04a |
| Deploy under load, then a rollback, drop nothing | C-04b |
| Uptime monitor, River dashboard, nightly backups, restore test | C-04c |
| Edge Worker, one Cloudflare deploy for the site and web app | Built |
| Self-host guide, tested by someone who did not build the server | C-05 |
