---
id: A-10
title: "Kamal (hosted), Compose (self-host), Dockerfiles, Infisical"
lane: phase-a-foundation
size_h: 0.75
waits_for: [A-02, A-04, A-07b]
blocks: [A-11, A-14]
features: []
---

# A-10: Kamal (hosted), Compose (self-host), Dockerfiles, Infisical

## Why

The same two images run hosted (Kamal) and self-hosted (Docker Compose), with secrets kept out of git. The fetcher can reach the internet only through the egress proxy, from the first deploy.

## What it must do

- `config/deploy.yml` (Kamal 2.12.0): service `snipple`, image `ghcr.io/caygnus/snipple-server`.
  - `api` runs behind kamal-proxy with a `/healthz` check and draining.
  - `worker` has `stop_wait_time: 120`.
  - `fetcher` uses image `ghcr.io/caygnus/snipple-fetcher` on `fetchnet`, with no secrets.
  - `egress-proxy` is an accessory; one shared `media` volume, a cache that is not backed up and has no backup job (decision 61).
- `.kamal/secrets` reads from Infisical (`--env=prod`). `.kamal/hooks/pre-deploy` runs `migrate` with only `MIGRATE_DATABASE_URL` and `APP_RW_PASSWORD`. A non-zero exit aborts the deploy.
- `deploy/check-parity.ts`: image names and env names in `config/deploy.yml`, `deploy/compose.yaml` and `deploy/.env.example` agree.
- `deploy/compose.yaml` services `migrate` (profile `tools`), `api`, `worker` (exactly one), `fetcher`, `egress-proxy`, `caddy`, each with the networks, volumes and limits in the plan's table.
- Every service gets `restart: unless-stopped`, json-file logs at 50m × 5, and a read-only root where possible.
- Networks `internal` and `fetchnet` are `internal: true`; `egress` is a normal bridge. The fetcher's only way out is `http://egress-proxy:4750`.
- Services list secret names only; `fetcher` and `egress-proxy` get no secrets.
- `deploy/.env.example` has every A-02 variable plus `SITE_DOMAIN`, with placeholders and secrets marked.
- `deploy/server.Dockerfile` (build context: repo root), three stages: `web` on `oven/bun` (the bun version pinned in `mise.toml`) runs `bun install --frozen-lockfile` and builds `apps/web`; `build` on `golang:1.27` copies `apps/web/build/` from `web` into `server/internal/webui/dist/` (A-07's embed), then `CGO_ENABLED=0 go build`; final distroless `static-debian12:nonroot`.
- `deploy/fetcher.Dockerfile` skeleton on `debian:bookworm-slim`, uid 65532, with `final` and `ssrf-gate` stages.
- `deploy/egress-proxy/` builds smokescreen from a pinned commit.
- `deploy/caddy/Caddyfile` (self-host only): reverse proxy to `api:8080`, compression, HSTS, `nosniff`, `strict-origin-when-cross-origin`.
- Root script `up`: run `migrate`, then `docker compose … up --build -d`.

## Gives

- `config/deploy.yml`, `.kamal/secrets`, `.kamal/hooks/pre-deploy`, `deploy/check-parity.ts`.
- `deploy/compose.yaml`, `deploy/.env.example`, `deploy/server.Dockerfile`, `deploy/fetcher.Dockerfile`, `deploy/egress-proxy/`, `deploy/caddy/Caddyfile`.
- The root `up` script.

## Uses

- Env names and `/healthz` from A-02; the `up` script slot from A-01.
- The `migrate` mode from A-04 and the `api`, `worker`, `fetcher` modes from A-07 (needed for the Done-when check).

## Out of scope

- yt-dlp, ffmpeg and deno in the fetcher image, and the egress ACL: the integration owner in L2-05 (D45). The SSRF gate: the integration owner in L2-06 (D45).
- The CI workflow: A-11. The production deploy: C-04. riverui basic auth: Phase C.

## Done when

`docker compose -f deploy/compose.yaml ps` shows `api`, `worker`, `fetcher`, `egress-proxy`, `caddy` running (and the migrate run exited 0); `curl -sk https://localhost/healthz` → `{"ok":true}`; `docker run --rm --network snipple_fetchnet busybox wget -qO- -T 5 http://example.com` fails (no direct route) while the same with `-e http_proxy=http://egress-proxy:4750` succeeds.

## Read first

- Lane overview: [docs/plans/phase-a-foundation.md](../../plans/phase-a-foundation.md)
- Plan: [plan.md](plan.md)
- Architecture: [docs/architecture.md](../../architecture.md) sections "Deployment", "Fetcher (mode `fetcher`, own image)", "Fetcher image", "Infrastructure and operations"; decisions 7, 15, 24, 26, 39, 43.
