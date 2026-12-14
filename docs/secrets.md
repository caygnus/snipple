# Secrets map

Infisical is the single source of truth for every secret and every deploy config value (architecture decision 65). Git holds names and placeholders only. This page says which key lives where, who reads it and how it gets there. It holds no values.

If a secret is not in the tables below it does not exist yet: add the row in the same PR that first uses it. `bun tooling/secrets/check.ts` (part of `bun run lint`) fails a workflow that reads `secrets.` for anything outside the exceptions listed at the end.

## Layout

One Infisical project (its id is the non-secret `INFISICAL_PROJECT_ID`), three environments:

| Environment | Holds | Used by |
|---|---|---|
| `dev` | Test and sandbox values, plus the local Supabase defaults | a developer's machine, through `infisical run --env=dev` |
| `staging` | The staging Supabase project, the test bot, test-mode Dodo | the staging deploy |
| `prod` | Live values | the production deploy, releases and store submissions |

Folders keep unrelated consumers apart. `infisical export` and `infisical run` read one folder and do not recurse, so a value in a sub-folder never reaches a container by accident.

| Path | Holds |
|---|---|
| `/` | Server variables (`SNIPPLE_*`) and the Kamal registry password |
| `/ci` | Deploy plumbing that no container needs: the SSH deploy key, host and user |
| `/web` | The Cloudflare deploy token and account id |
| `/android` | Release signing and `google-services.json` |
| `/stores` | Chrome Web Store, Firefox Add-ons and Play Console credentials |
| `/ops` | The benchmark account and operator-only values |
| `/prototype` | The Python prototype bot (`TELEGRAM_BOT_TOKEN`, `TELEGRAM_ALLOWED_USER_ID`, `ANTHROPIC_API_KEY`), `dev` only |

Every environment holds every `/` key in `deploy/.env.example`; names are the `SNIPPLE_*` names, never renamed per environment.

## Server (`/`, in `dev`, `staging` and `prod`)

Read by the `api` and `worker` containers. Delivered by Kamal: `.kamal/secrets` runs `infisical export` and passes the names listed under `env.secret` in `config/deploy.yml`. Locally, `infisical run --env=dev --`.

| Key | Notes |
|---|---|
| `SNIPPLE_DATABASE_URL` | `app_rw` connection string |
| `SNIPPLE_MIGRATE_DATABASE_URL` | Owner connection string. Only the migrate step reads it: the `pre-deploy` hook and the CI migrate job, never a container |
| `SNIPPLE_APP_RW_PASSWORD` | Same: migrate step only |
| `SNIPPLE_SUPABASE_ANON_KEY` | |
| `SNIPPLE_SUPABASE_SECRET_KEY` | |
| `SNIPPLE_AI_GATEWAY_API_KEY` | Vercel AI Gateway |
| `SNIPPLE_DODO_PAYMENTS_API_KEY` | `test_mode` key until C-08d |
| `SNIPPLE_DODO_PAYMENTS_WEBHOOK_KEY` | |
| `SNIPPLE_TELEGRAM_BOT_TOKEN` | The test bot in `dev` and `staging`; the production bot only in `prod` |
| `SNIPPLE_YOUTUBE_API_KEY` | |
| `SNIPPLE_FIREBASE_SERVICE_ACCOUNT_JSON` | FCM sender |
| `SNIPPLE_ADMIN_PASSWORD` | River dashboard |
| `SNIPPLE_POSTHOG_KEY` | |
| `SNIPPLE_POSTHOG_PERSONAL_API_KEY` | |
| `SNIPPLE_RESEND_API_KEY` | |
| `KAMAL_REGISTRY_PASSWORD` | GHCR token for pulling images on the VPS. Read by Kamal only, never passed to a container. In CI the job's `GITHUB_TOKEN` replaces it once C-04d pushes images |

Config values that are not secret sit in the same folder so one export carries them: `SNIPPLE_PUBLIC_URL`, `SNIPPLE_SUPABASE_URL`, `SNIPPLE_WEB_APP_URL`, `SNIPPLE_DODO_PRODUCT_ID`, `SNIPPLE_TELEGRAM_BOT_USERNAME`, `SNIPPLE_OPERATOR_TELEGRAM_CHAT_ID`, `SNIPPLE_FIREBASE_PROJECT_ID`, `SNIPPLE_WAITLIST_IOS_SEGMENT_ID`, `SNIPPLE_ANDROID_CERT_SHA256` (prod: the upload and Play signing fingerprints) and the rest listed in `deploy/.env.example`. Real hostnames live here, not in git.

## Deploy and CI (`staging` and `prod`)

| Key | Path | Read by | Delivered by |
|---|---|---|---|
| `DEPLOY_SSH_PRIVATE_KEY` | `/ci` | The deploy and rollback jobs (C-04a) | OIDC login, then `infisical secrets get` into an ssh-agent; one key per environment. A developer deploying by hand uses their own key in their ssh-agent |
| `DEPLOY_HOST`, `DEPLOY_USER`, `SITE_DOMAIN` | `/ci` | Kamal, the deploy jobs | Config, not secret |
| `CLOUDFLARE_API_TOKEN` | `/web` | The web deploy job | OIDC login, `infisical run`. Set by the web-deploy PR |
| `CLOUDFLARE_ACCOUNT_ID` | `/web` | The web deploy job | Same |

A CI job logs in with GitHub OIDC (`infisical login --method=oidc-auth`) as a machine identity, one per environment, each allowed only its environment and, for release work, only the folders it needs. No Infisical client id, client secret or token is stored anywhere.

## Android release (`prod` `/android`; L4A-15, C-08b)

Read by `.github/workflows/android-release.yml` on a published `android-v*` release. Delivered by OIDC and `infisical run --path=/android`.

| Key | What |
|---|---|
| `ANDROID_KEYSTORE_BASE64` | The upload keystore |
| `ANDROID_KEYSTORE_PASSWORD`, `ANDROID_KEY_ALIAS`, `ANDROID_KEY_PASSWORD` | Its credentials |
| `ANDROID_GOOGLE_SERVICES_JSON` | Firebase client config |
| `ANDROID_GOOGLE_WEB_CLIENT_ID` | Google OAuth web client id (not secret; kept here so the build reads one place) |

A debug build for a developer takes `ANDROID_GOOGLE_SERVICES_JSON` from `dev` `/android`. The Play App Signing key is held by Google; only its fingerprint is stored (`SNIPPLE_ANDROID_CERT_SHA256`).

## Store submissions (`prod` `/stores`; C-08b, C-08c)

Not built yet. Keys are named here so the tickets follow the same pattern. Submissions are a one-off by hand until the owner decides otherwise; if a workflow ever uploads to a store it reads these through OIDC like the Android release.

| Key | What |
|---|---|
| `PLAY_SERVICE_ACCOUNT_JSON` | Play Console API service account, if the release uploads to Play |
| `CHROME_WEBSTORE_CLIENT_ID`, `CHROME_WEBSTORE_CLIENT_SECRET`, `CHROME_WEBSTORE_REFRESH_TOKEN` | Chrome Web Store API |
| `AMO_JWT_ISSUER`, `AMO_JWT_SECRET` | addons.mozilla.org API |

The reviewer test account in the Chrome and AMO forms is entered by the owner and stored as `STORE_REVIEWER_EMAIL` and `STORE_REVIEWER_PASSWORD` in `/stores`; it is never committed. The benchmark account (C-04a, C-06b) is `BENCH_ACCOUNT_EMAIL` and `BENCH_ACCOUNT_PASSWORD` in `prod` `/ops`.

## Public build-time values

`PUBLIC_POSTHOG_KEY`, `PUBLIC_POSTHOG_HOST`, `PUBLIC_API_URL`, `PUBLIC_BASE_PATH`, `WXT_DEFAULT_SERVER_URL` and the Supabase URL and anon key baked into clients end up in public bundles, so they are not secret. They still come from Infisical (`/web`, or `dev` locally) so there is one place to change them; the CI jobs read them in the same OIDC step as the Cloudflare token.

## Exceptions: not in Infisical

| Item | Where | Why |
|---|---|---|
| `GITHUB_TOKEN` | Minted per job by GitHub | It expires with the job, holds only the permissions the workflow block grants, and no human holds it. Used for the GitHub API, GHCR pushes and PR checks |
| `INFISICAL_PROJECT_ID`, the identity id per environment | GitHub variables | Identifiers, not credentials: OIDC needs them before it can reach Infisical. A leaked id alone grants nothing |
| The OIDC trust itself | Infisical's identity settings | Configuration of who may log in, not a value |
| A developer's Infisical login | `infisical login`, in the OS keychain | It is the key to everything else; protect it with SSO and 2FA |
| A developer's SSH key and ssh-agent | The developer's machine | A personal credential; the CI key is separate |
| Local Compose defaults (`changeme` passwords, `localhost` URLs in `deploy/.env.example`) | git | Placeholders and local-only values, not secrets |
| Self-host `deploy/.env` | The self-hoster's machine | They do not run our Infisical |

Anything else a workflow reads from `secrets.` is a bug: move the value into Infisical and read it through OIDC.

## Local development

No plaintext file of live values on a laptop. Commands that need secrets run under `infisical run`:

```sh
infisical login
infisical run --env=dev -- bun run up        # Compose stack
infisical run --env=dev -- bun run --cwd server dev
infisical run --env=dev --path=/prototype -- uv run python -m savebench.bot
```

Set `INFISICAL_PROJECT_ID` in your shell, or run `infisical init` once (it writes a git-ignored `.infisical.json`). `.env.example` files stay as placeholder documentation. `deploy/.env` stays for people who self-host without Infisical.

## Owner: one-time move of the local `.env`

1. `mise install`, then `infisical login`.
2. In the Infisical project create the `dev` environment if it is missing, and the folders `/prototype`, `/android`, `/web`, `/ci`, `/stores` and `/ops` as they are needed.
3. Import the current file without printing it. For the prototype keys in the repo root `.env`:
   `infisical secrets set --env=dev --path=/prototype --file .env`
   (or Secrets → Add → Import `.env` in the dashboard). If the file also holds `SNIPPLE_*` keys, import them with `--path=/`. Move any other service's keys the same way.
4. Check the names arrived: `infisical secrets --env=dev --path=/prototype` (values are masked).
5. Check it works: `infisical run --env=dev --path=/prototype -- uv run python -m savebench.bot` starts the bot with no `.env` present.
6. Delete the plaintext: `rm .env deploy/.env`, and empty your shell history of any `export KEY=...` lines. Check `git status` shows no env file.
7. Rotate every credential that was ever pasted into a chat, an issue, a commit or a shared doc, or shown on a screen share, starting with the Telegram bot token (BotFather `/revokesecret`) and `ANTHROPIC_API_KEY`. Put the new values straight into Infisical. Treat anything that sat in a plaintext file on a synced or backed-up disk as shared.
8. Move `KAMAL_REGISTRY_PASSWORD` from your shell profile into `prod` `/` (and `staging`), then remove it from the profile.

## Adding a secret

Add the key to the right table here, to `.env.example` (placeholder) and, if a container reads it, to `config/deploy.yml`, `.kamal/secrets` and `deploy/compose.yaml`. Create it in each environment that needs it before merging the code that reads it.
