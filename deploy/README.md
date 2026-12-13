# Deploy

The same two images (`snipple-server`, `snipple-fetcher`) run two ways. Secrets
never sit in git: hosted reads them from Infisical, self-host from `deploy/.env`.

## Self-host: Docker Compose

Self-hosting is best-effort until after launch: the hosted setup comes first, and
this path is kept working because local runs and CI use it too.

```sh
cp deploy/.env.example deploy/.env   # fill in the values; lines marked #secret are secrets
bun run up                           # migrate, then build and start everything
```

Caddy gets the HTTPS certificate for `SITE_DOMAIN` and forwards to the API. Compose
restarts a container on update, so there is a few seconds of downtime.

## Hosted: Kamal

`config/deploy.yml` deploys the `api` and `worker` roles plus the `fetcher` and
`egress-proxy` accessories with Kamal 2.12.0. kamal-proxy takes Caddy's place.

- Images are published to `ghcr.io/omkar273/`. They are meant to be public: after the first push,
  set each of the three packages to public once (your profile → Packages → package settings → Change
  visibility). The Dockerfiles carry the repo and licence labels GHCR uses to link a package.
- Set `DEPLOY_HOST`, `DEPLOY_USER`, `SITE_DOMAIN`, `INFISICAL_PROJECT_ID` and
  `KAMAL_REGISTRY_PASSWORD` in the shell or CI.
- First deploy on a new host: `kamal accessory boot egress-proxy` and
  `kamal accessory boot fetcher` before `kamal deploy`. The pre-deploy hook fails
  with that hint while the proxy is missing.
- `.kamal/hooks/pre-deploy` runs `migrate` before anything is replaced. A failed
  migration aborts the deploy and the old version keeps running; fix it and
  deploy again.

## Checks

`bun deploy/check-parity.ts` fails when image names, env names or the secret list
differ between `config/deploy.yml`, `deploy/compose.yaml` and `deploy/.env.example`.
