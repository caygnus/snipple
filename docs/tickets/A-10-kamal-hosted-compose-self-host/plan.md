# A-10: Kamal (hosted), Compose (self-host), Dockerfiles, Infisical Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Kamal (hosted), Compose (self-host), Dockerfiles, Infisical

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/phase-a-foundation.md](../../plans/phase-a-foundation.md) ("Global Constraints" apply to this ticket).

---

### A-10: Kamal (hosted), Compose (self-host), Dockerfiles, Infisical

Depends on: A-02, A-04 (`migrate` mode), A-07 (`api`, `worker`, `fetcher` modes and the `internal/webui` embed), all needed by the Done-when check · Blocks: A-11, A-14 · Parallel with: A-09 · Size: 45 min

**Files:**
- Create (hosted, architecture decision 39, Kamal 2.12.0): `config/deploy.yml` (service `snipple`, image `ghcr.io/caygnus/snipple-server`; roles `api` (`cmd: api`, behind kamal-proxy: `proxy: {host: <domain>, ssl: true, app_port: 8080, healthcheck: {path: /healthz}}`, request draining), `worker` (`cmd: worker`, `proxy: false`, `stop_wait_time: 120`), `fetcher` (image `ghcr.io/caygnus/snipple-fetcher`, `cmd: fetcher`, `proxy: false`, `options: {network: fetchnet}`, no secrets); accessory `egress-proxy` (smokescreen image, on `fetchnet` and the default network); volume `media` shared by api, worker and fetcher; env `clear` and `secret` names exactly as `deploy/.env.example`), `.kamal/secrets` (each secret read with `infisical export --env=prod --format=dotenv` through the CI machine identity), `.kamal/hooks/pre-deploy` (runs the new image's `migrate` mode as a one-off container with only `MIGRATE_DATABASE_URL` and `APP_RW_PASSWORD`; a non-zero exit aborts the deploy; exact `kamal app exec` / `docker run` invocation verified against Kamal 2.12.0 when writing it), `deploy/check-parity.ts` (bun script: the image names and env variable names in `config/deploy.yml`, `deploy/compose.yaml` and `deploy/.env.example` agree; CI runs it).
- Create (self-host): `deploy/compose.yaml`, `deploy/.env.example` (every variable from A-02 plus Caddy's `SITE_DOMAIN` (self-host), placeholder values, comments mark secrets), `deploy/server.Dockerfile` (build context: repo root; stage `web`: `oven/bun:<the bun version in mise.toml>`, copy the workspace manifests and `bun.lock`, `bun install --frozen-lockfile`, copy `apps/web` and `packages/`, `bun run --cwd apps/web build`; stage `build`: `golang:1.27`, copy `server/`, `COPY --from=web /src/apps/web/build/ server/internal/webui/dist/` (replacing the placeholder `index.html`, A-07), then `CGO_ENABLED=0 go build -trimpath -o /snipple ./cmd/snipple`; final stage `gcr.io/distroless/static-debian12:nonroot`), `deploy/fetcher.Dockerfile` (skeleton: `debian:bookworm-slim`, non-root uid 65532 (the same uid as the distroless api/worker image, so all three can write the shared `media` volume; the server image creates `/media` owned by 65532), the same binary, `CMD ["fetcher"]`; the integration owner adds yt-dlp, ffmpeg and deno in L2-05, D45), `deploy/egress-proxy/` (skeleton Dockerfile building smokescreen from a pinned commit of `github.com/stripe/smokescreen`, since there is no official image; the integration owner writes its ACL and tests in L2-05 and L2-06 (D45); the compose service uses `build: ./egress-proxy`), `deploy/caddy/Caddyfile` (self-host only). Root script `up`: `docker compose -f deploy/compose.yaml --profile tools run --rm migrate && docker compose -f deploy/compose.yaml up --build -d`.

**Secrets:** each service lists the variable *names* it needs under `environment:` (pass-through, no values). Hosted runs `infisical run --env=prod -- docker compose …` on the VPS (machine identity); self-hosters put the same names in `deploy/.env`. The `fetcher` and `egress-proxy` services get no secrets at all.

**Compose services** (each with CPU/memory limits, `restart: unless-stopped`, `logging: {driver: json-file, options: {max-size: 50m, max-file: "5"}}` (architecture Deployment), `read_only: true` where the image allows):

| Service | Image | Command | Networks | Volumes | Notes |
|---|---|---|---|---|---|
| `migrate` | server | `migrate` | `egress` | none | `profiles: [tools]` so `up` never starts it; `restart: "no"`; only service with `MIGRATE_DATABASE_URL`, `APP_RW_PASSWORD` |
| `api` | server | `api` | `internal`, `egress` | `media:/media` | `TMPDIR=/media/tmp` (multipart uploads spill to disk; the root filesystem is read-only); 1 CPU / 512 MB |
| `worker` | server | `worker` | `internal`, `egress` | `media:/media` | exactly one replica (Telegram long-poller); 1 CPU / 768 MB |
| `fetcher` | fetcher (`build.target: final`; the Dockerfile also has an `ssrf-gate` stage) | `fetcher` | `internal`, `fetchnet` | `media:/media` | `HTTP_PROXY`/`HTTPS_PROXY=http://egress-proxy:4750`; `tmpfs: /tmp:size=256m`; 2 CPU / 1 GB |
| `egress-proxy` | smokescreen | default | `fetchnet`, `egress` | none | 0.5 CPU / 128 MB |
| `caddy` | `caddy:2` pinned | default | `internal`, `egress` | `caddy_data`, `caddy_config` | ports 80, 443 |

Networks: `internal` and `fetchnet` are `internal: true`; `egress` is a normal bridge. The fetcher's only route out is the proxy.

**Caddyfile (self-host only; hosted uses kamal-proxy):** `{$SITE_DOMAIN}` → `reverse_proxy api:8080` for everything (the api serves the web bundle itself); `encode zstd gzip`; headers `Strict-Transport-Security`, `X-Content-Type-Options nosniff`, `Referrer-Policy strict-origin-when-cross-origin`. Local runs use `SITE_DOMAIN=localhost`. The River dashboard's basic auth lives in the app (Phase C), so it works the same behind kamal-proxy and Caddy.

- [ ] **Step 1:** Write the files. **Step 2:** `cp deploy/.env.example deploy/.env`, point it at the local Supabase (`host.docker.internal:54322`), `bun run up`.

**Done when:** `docker compose -f deploy/compose.yaml ps` shows `api`, `worker`, `fetcher`, `egress-proxy`, `caddy` running (and the migrate run exited 0); `curl -sk https://localhost/healthz` → `{"ok":true}`; `docker run --rm --network snipple_fetchnet busybox wget -qO- -T 5 http://example.com` fails (no direct route) while the same with `-e http_proxy=http://egress-proxy:4750` succeeds.
