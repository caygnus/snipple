# Deploy

The same two images (`snipple-server`, `snipple-fetcher`) run two ways. Secrets
never sit in git: hosted reads them from Infisical, self-host from `deploy/.env`.

## Self-host (default): Docker Compose

```sh
cp deploy/.env.example deploy/.env   # fill in the values; lines marked #secret are secrets
bun run up                           # migrate, then build and start everything
```

Caddy gets the HTTPS certificate for `SITE_DOMAIN` and forwards to the API. Compose
restarts a container on update, so there is a few seconds of downtime.

## Hosted: Kamal

`config/deploy.yml` deploys the `api` and `worker` roles plus the `fetcher` and
`egress-proxy` accessories with Kamal 2.12.0. kamal-proxy takes Caddy's place.

- Set `DEPLOY_HOST`, `DEPLOY_USER`, `SITE_DOMAIN`, `INFISICAL_PROJECT_ID` and
  `KAMAL_REGISTRY_PASSWORD` in the shell or CI.
- First deploy on a new host: `kamal accessory boot egress-proxy` and
  `kamal accessory boot fetcher` before `kamal deploy`. The pre-deploy hook fails
  with that hint while the proxy is missing.
- `.kamal/hooks/pre-deploy` runs `migrate` before anything is replaced. A failed
  migration aborts the deploy and the old version keeps running; fix it and
  deploy again.

## Self-host with Kamal (optional)

For zero-downtime updates a self-hoster can reuse the hosted setup instead of
Compose. It needs a second machine (or CI) with Kamal and SSH access to the server,
and a registry the server can pull from.

1. Copy `config/deploy.yml` and replace `registry`, `image` and the accessory
   images with your own registry and tags.
2. Replace `.kamal/secrets` with your own source (a `.env` file works:
   `SNIPPLE_X=$SNIPPLE_X`), and drop the Infisical call from the pre-deploy hook.
3. Run `kamal setup`.

Do not run Kamal and Compose against the same host. Caddy and kamal-proxy both
want ports 80 and 443.

## Checks

`bun deploy/check-parity.ts` fails when image names, env names or the secret list
differ between `config/deploy.yml`, `deploy/compose.yaml` and `deploy/.env.example`.
