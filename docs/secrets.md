# Secrets map

Infisical is the single source of truth for every secret and every deploy config value (architecture decisions 65 and 66). Git holds names and placeholders only. This page says which key lives where, who reads it and how it gets there. It holds no values.

If a secret is not in the tables below it does not exist yet: add the row in the same PR that first uses it. `bun tooling/secrets/check.ts` (part of `bun run lint`) fails a workflow that reads `secrets.` for anything outside the exceptions listed at the end.

## Layout

One Infisical project (its id is the non-secret `INFISICAL_PROJECT_ID`), three environments:

| Environment | Holds | Used by |
|---|---|---|
| `dev` | Test and sandbox values, plus the local Supabase defaults | a developer's machine, through `infisical run --env=dev` |
| `staging` | The staging Supabase project, the test bot, test-mode Dodo | the staging deploy; empty until staging is switched on (decision 67) |
| `prod` | Live values | the production deploy, releases and store submissions |

Folders group keys by provider or consumer, as in kip: every environment has the same folders, and a key sits in exactly one. A consumer reads only the folders it needs (`infisical run --path=/supabase --path=/ai`, repeatable), or all of them with `--recursive` on a developer machine. Names are the existing `SNIPPLE_*` names, never renamed per environment.

| Folder | Holds | Read by |
|---|---|---|
| `/supabase` | Database URLs, `app_rw` password, Supabase URL and keys | server, migrate step |
| `/ai` | AI Gateway key and the model names | server |
| `/billing` | Dodo keys, product id, environment | server |
| `/telegram` | Bot token, bot username, operator chat id | server |
| `/mail` | Resend key, waitlist segment id | server |
| `/push` | Firebase project id and service account | server |
| `/analytics` | PostHog keys and host | server |
| `/youtube` | YouTube Data API key | server |
| `/app` | Public URLs, admin password, Android certificate fingerprints, limits and other server settings | server |
| `/deploy` | Kamal registry password, SSH deploy key, host, user, site domain | Kamal, deploy jobs |
| `/web` | Cloudflare token and account id, hosts and URLs, public build-time values (the names in `apps/edge/README.md`) | web deploy job |
| `/android` | Release signing and `google-services.json` | Android release job |
| `/stores` | Chrome Web Store, Firefox Add-ons and Play Console credentials | store submissions |
| `/ops` | The benchmark account and operator-only values | the owner |
| `/prototype` | `TELEGRAM_BOT_TOKEN`, `TELEGRAM_ALLOWED_USER_ID`, `ANTHROPIC_API_KEY` for the Python prototype | `dev` only |

What reaches a container is decided by `env.secret` in `config/deploy.yml`, not by the folder: Kamal exports the server folders and passes only the listed names.

## Server (`dev`, `staging`, `prod`)

Read by the `api` and `worker` containers. Delivered by Kamal: `.kamal/secrets` runs `infisical export --path=/<folder>` for each server folder and passes the names listed under `env.secret` in `config/deploy.yml`. Locally, `infisical run --env=dev --recursive --`.

| Key | Folder | Notes |
|---|---|---|
| `SNIPPLE_DATABASE_URL` | `/supabase` | `app_rw` connection string |
| `SNIPPLE_MIGRATE_DATABASE_URL` | `/supabase` | Owner connection string. Only the migrate step reads it: the `pre-deploy` hook and the CI migrate job, never a container |
| `SNIPPLE_APP_RW_PASSWORD` | `/supabase` | Same: migrate step only |
| `SNIPPLE_SUPABASE_ANON_KEY` | `/supabase` | |
| `SNIPPLE_SUPABASE_SECRET_KEY` | `/supabase` | |
| `SNIPPLE_AI_GATEWAY_API_KEY` | `/ai` | Vercel AI Gateway |
| `SNIPPLE_DODO_PAYMENTS_API_KEY` | `/billing` | `test_mode` key until C-08d |
| `SNIPPLE_DODO_PAYMENTS_WEBHOOK_KEY` | `/billing` | |
| `SNIPPLE_TELEGRAM_BOT_TOKEN` | `/telegram` | The test bot in `dev` and `staging`; the production bot only in `prod` |
| `SNIPPLE_YOUTUBE_API_KEY` | `/youtube` | |
| `SNIPPLE_FIREBASE_SERVICE_ACCOUNT_JSON` | `/push` | FCM sender |
| `SNIPPLE_ADMIN_PASSWORD` | `/app` | River dashboard |
| `SNIPPLE_POSTHOG_KEY` | `/analytics` | |
| `SNIPPLE_POSTHOG_PERSONAL_API_KEY` | `/analytics` | |
| `SNIPPLE_RESEND_API_KEY` | `/mail` | |

Config values that are not secret sit in the same folder as the key they belong with: `SNIPPLE_SUPABASE_URL` in `/supabase`, `SNIPPLE_DODO_PRODUCT_ID` and `SNIPPLE_DODO_PAYMENTS_ENVIRONMENT` in `/billing`, `SNIPPLE_TELEGRAM_BOT_USERNAME` and `SNIPPLE_OPERATOR_TELEGRAM_CHAT_ID` in `/telegram`, `SNIPPLE_FIREBASE_PROJECT_ID` in `/push`, `SNIPPLE_WAITLIST_IOS_SEGMENT_ID` in `/mail`, `SNIPPLE_PUBLIC_URL`, `SNIPPLE_WEB_APP_URL` and `SNIPPLE_ANDROID_CERT_SHA256` (prod: the upload and Play signing fingerprints) in `/app`, and the rest of `deploy/.env.example` by the same rule. Real hostnames live here, not in git.

## Deploy and CI (`staging` and `prod`)

| Key | Folder | Read by | Delivered by |
|---|---|---|---|
| `KAMAL_REGISTRY_PASSWORD` | `/deploy` | Kamal (`.kamal/secrets`) | GHCR token for pulling images on the VPS; never passed to a container. In CI the job's `GITHUB_TOKEN` replaces it once C-04d pushes images |
| `DEPLOY_SSH_PRIVATE_KEY` | `/deploy` | The deploy and rollback jobs (C-04a) | OIDC login, then `infisical secrets get --path=/deploy` into an ssh-agent; one key per environment. A developer deploying by hand uses their own key in their ssh-agent |
| `DEPLOY_HOST`, `DEPLOY_USER`, `SITE_DOMAIN` | `/deploy` | Kamal, the deploy jobs | Config, not secret |
| `CLOUDFLARE_API_TOKEN` | `/web` | The web deploy job (`web.yml`) | `Infisical/secrets-action` over OIDC |
| `CLOUDFLARE_ACCOUNT_ID` | `/web` | The web deploy job | Same |

A CI job logs in with GitHub OIDC (`Infisical/secrets-action` with `method: oidc`, or `infisical login --method=oidc-auth` where a CLI is needed) as a machine identity, one per environment, each allowed only its environment and, for release work, only the folders it needs. No Infisical client id, client secret or token is stored anywhere.

## Android release (`prod` `/android`; L4A-15, C-08b)

Read by `.github/workflows/android-release.yml` on a published `android-v*` release. Delivered by OIDC and `infisical run --path=/android`.

| Key | What |
|---|---|
| `ANDROID_KEYSTORE_BASE64` | The upload keystore |
| `ANDROID_KEYSTORE_PASSWORD`, `ANDROID_KEY_ALIAS`, `ANDROID_KEY_PASSWORD` | Its credentials |
| `ANDROID_GOOGLE_SERVICES_JSON` | Firebase client config |
| `ANDROID_GOOGLE_WEB_CLIENT_ID` | Google OAuth web client id (not secret; kept here so the build reads one place) |
| `ANDROID_DEFAULT_SERVER_URL` | The API origin baked in as `DEFAULT_SERVER_URL`: `https://<api-host>`, the value of `SNIPPLE_PUBLIC_URL` (decision 63; not secret) |
| `ANDROID_APP_LINK_HOST` | The bare web host, no scheme or path, baked in as the App Links host: `<web-host>` (decision 63; not secret) |

The last two are config values, not secrets. They live here because the hosts are never written in git (decision 66), so a release build has nowhere else to read them. The release job fails when either is missing, empty or still a placeholder (`localhost`, `example`, `<api-host>`, `<web-host>`), so a build with the committed defaults can never ship. Debug builds keep the defaults, or `snipple.defaultServerUrl` and `snipple.appLinkHost` in `local.properties`.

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

`PUBLIC_POSTHOG_KEY`, `PUBLIC_POSTHOG_HOST`, `PUBLIC_API_URL`, `PUBLIC_BASE_PATH`, `WXT_DEFAULT_SERVER_URL` and the Supabase URL and anon key baked into clients end up in public bundles, so they are not secret. They still come from Infisical so there is one place to change them: the web build reads `WEB_HOST`, `API_ORIGIN`, `SUPABASE_URL`, `POSTHOG_HOST`, `SITE_POSTHOG_KEY` and `ANDROID_CERT_SHA256` from `/web` in the same OIDC step as the Cloudflare token (decision 65); a developer build takes them from `dev`.

## Exceptions: not in Infisical

| Item | Where | Why |
|---|---|---|
| `GITHUB_TOKEN` | Minted per job by GitHub | It expires with the job, holds only the permissions the workflow block grants, and no human holds it. Used for the GitHub API, GHCR pushes and PR checks |
| `INFISICAL_PROJECT_ID`, `INFISICAL_IDENTITY_ID` (one per GitHub environment), and the switches `WEB_DEPLOY` and `WEB_STAGING` | GitHub variables | Identifiers and on/off flags, not credentials: OIDC needs the ids before it can reach Infisical. A leaked id alone grants nothing |
| The OIDC trust itself | Infisical's identity settings | Configuration of who may log in, not a value |
| A developer's Infisical login | `infisical login`, in the OS keychain | It is the key to everything else; protect it with SSO and 2FA |
| A developer's SSH key and ssh-agent | The developer's machine | A personal credential; the CI key is separate |
| Local Compose defaults (`changeme` passwords, `localhost` URLs in `deploy/.env.example`) | git | Placeholders and local-only values, not secrets |
| Self-host `deploy/.env` | The self-hoster's machine | They do not run our Infisical |

Anything else a workflow reads from `secrets.` is a bug: move the value into Infisical and read it through OIDC.

## CI audit (2026-12-14)

- `ci.yml`, `security.yml`, `api-breaking.yml`, `pr-rules.yml` read no secret at all. `pr-title.yml` reads `github.token`, which is `GITHUB_TOKEN`.
- `web.yml` reads its Cloudflare values and hosts from `/web` over OIDC (decision 65), so the lint guardrail is on: only `GITHUB_TOKEN` may appear as `secrets.<name>`.
- No script under `tooling/`, `deploy/` or `.github/actions` reads a token or key from the environment; `tooling/tickets/claim.ts` uses the developer's `gh` login.
- The ticket specs still described GitHub-held credentials in two places, now corrected: L4A-15 (stored `INFISICAL_CLIENT_ID` and `INFISICAL_CLIENT_SECRET`, six `ANDROID_*` GitHub secrets; Infisical now holds eight keys) and C-04a (SSH deploy key as an environment secret). The deploy workflow (C-04a, C-04d) and the rollback workflow do not exist yet.

## What the unbuilt tickets must follow

The same pattern as the web deploy, so none of them adds a GitHub secret:

- **Every job that needs a secret** sets `permissions: id-token: write` (and `contents: read`), runs in a GitHub environment, logs in to Infisical over OIDC, and reads only its own folder with a read-only identity. One identity per environment; production's login stays behind its approval.
- **L4A-15, Android release:** `android-release.yml` reads `prod` `/android` (eight `ANDROID_*` keys: the signing key, `google-services.json`, the web client id, the API origin and the web host). `release-secrets.sh` writes the keystore and `google-services.json` to `$RUNNER_TEMP`; an `if: always()` step deletes them. It writes `SNIPPLE_ANDROID_CERT_SHA256` (`prod` `/app`) by hand, once.
- **C-04a, deploy and rollback:** the migrate job reads `/supabase`; the deploy job reads `/deploy` (SSH key, host, user) and Kamal exports the server folders. `rollback.yml` uses the same identities.
- **C-04d, images:** pushes to GHCR with `GITHUB_TOKEN` (`packages: write`), signs and attests with the job's OIDC token; no Infisical needed.
- **C-08b, Play:** uploading the first AAB is a manual step in the Play Console; if a later workflow uploads it, it reads `PLAY_SERVICE_ACCOUNT_JSON` from `prod` `/stores`. Play App Signing fingerprints go to `SNIPPLE_ANDROID_CERT_SHA256`.
- **C-08c, Chrome and Firefox:** submissions are manual; if automated, the job reads `/stores` (`CHROME_WEBSTORE_*`, `AMO_*`) in a `production`-gated environment. The reviewer test account never enters git.
- **C-06b, C-03:** the benchmark and end-to-end accounts are read from `prod` `/ops` or `dev` by the person or job running them.

## Local development

No plaintext file of live values on a laptop. Commands that need secrets run under `infisical run`:

```sh
infisical login
bun run up                                    # Compose stack, runs under infisical --recursive
bun run --cwd server dev                      # API, same
infisical run --env=dev --path=/prototype -- uv run python -m savebench.bot
```

Set `INFISICAL_PROJECT_ID` in your shell, or run `infisical init` once (it writes a git-ignored `.infisical.json`). `.env.example` files stay as placeholder documentation. `deploy/.env` stays for people who self-host without Infisical.

## Required and optional

Every key in the tables above is either required or optional, per environment, in one manifest (`tooling/secrets/manifest.ts`).

- **Required:** the server, a deploy or a release cannot work without a real value. `SNIPPLE_ADMIN_PASSWORD` is required even though the server boots without it: a placeholder there would be a password everyone can guess.
- **Optional:** a feature that is off until you switch it on. A placeholder is acceptable and never fails a check. These are billing (`SNIPPLE_DODO_*`), push (`SNIPPLE_FIREBASE_*`), analytics (`SNIPPLE_POSTHOG_*`), mail (`SNIPPLE_RESEND_API_KEY`, `SNIPPLE_WAITLIST_IOS_SEGMENT_ID`), `SNIPPLE_YOUTUBE_API_KEY`, the Telegram bot token and username, `DEPLOY_SSH_PRIVATE_KEY` (a developer deploying by hand uses their own agent key), the store keys, the benchmark account and the prototype keys.
- **Set by hand:** a value with a default, or one the code parses (a URL, a number, a fingerprint). `secrets:init` does not create these, because a placeholder would fail the server's validation or switch a feature on with a bogus value: `SNIPPLE_WEB_APP_URL`, `SNIPPLE_ANDROID_CERT_SHA256`, `SNIPPLE_DODO_PAYMENTS_ENVIRONMENT`, `SNIPPLE_OPERATOR_TELEGRAM_CHAT_ID`, and in `/web` `POSTHOG_HOST`, `SITE_POSTHOG_KEY` and `ANDROID_CERT_SHA256`. `secrets:check` lists the ones not set, as optional. `secrets:import` still files them by name.
- **Per environment:** live values exist only in `prod`; `dev` and `staging` hold test-mode and sandbox values. `/deploy` and the Cloudflare keys in `/web` exist in `staging` and `prod`; `/android` signing, `/stores` and `/ops` exist in `prod` only (plus the two `/android` values a debug build reads in `dev`); `/prototype` exists in `dev` only.

The placeholder is `__FILL_ME__`. It is not a real value of any kind, passes the secret scanner, and `secrets:check` treats it as unset. A key that `config/deploy.yml` lists reaches the container with whatever value it holds, so an optional key left at the placeholder arrives as that literal text. Today the server reads a non-empty `SNIPPLE_POSTHOG_KEY` as configured (it returns it to clients and sends events with it) and starts the Telegram poller on a non-empty `SNIPPLE_TELEGRAM_BOT_TOKEN`; the Resend and YouTube keys fail their calls. Kamal's `secrets extract` needs the names to exist, so fill these before a production deploy, or have the server treat the placeholder as unset (a follow-up).

## Owner: one-time setup

Run these once, in order. Nothing prints a value.

1. `mise install`, then `infisical login`, and set `INFISICAL_PROJECT_ID` in your shell (or run `infisical init`).
2. In the Infisical dashboard make sure the three environments `dev`, `staging` and `prod` exist. The commands create folders and keys, not environments.
3. See what would be created, for one environment or all:
   `bun run secrets:init --env=prod --dry-run`
4. Create it: `bun run secrets:init --env=prod` (then `--env=dev` and `--env=staging`, or `--env=all`). Every folder from the Layout table and every key listed for it is created as `__FILL_ME__`. It never overwrites a value, so running it again is safe.
5. Move values you already have out of a local file without printing them:
   `bun run secrets:import --env=dev --from .env --default-folder=/prototype`
   (the prototype keys in the repo root `.env` go to `/prototype`; a `SNIPPLE_*` key goes to its own folder; any name the manifest does not know is only reported unless `--default-folder` is given). Fill the rest in the Infisical dashboard, or one at a time: `infisical secrets set --env=prod --path=/billing SNIPPLE_DODO_PRODUCT_ID=...`.
6. Check what is still empty: `bun run secrets:check --env=prod`. It lists, per folder, the required keys that are missing or still `__FILL_ME__`, and exits non-zero while any remain; optional keys are listed separately and never fail it. Repeat 5 and 6 until it passes.
7. Check the prototype works: `infisical run --env=dev --path=/prototype -- uv run python -m savebench.bot` starts the bot with no `.env` present.
8. Delete the plaintext: `rm .env deploy/.env`, and empty your shell history of any `export KEY=...` lines. Check `git status` shows no env file.
9. Rotate every credential that was ever pasted into a chat, an issue, a commit or a shared doc, or shown on a screen share, starting with the Telegram bot token (BotFather `/revokesecret`) and `ANTHROPIC_API_KEY`. Put the new values straight into Infisical. Treat anything that sat in a plaintext file on a synced or backed-up disk as shared.
10. Move `KAMAL_REGISTRY_PASSWORD` from your shell profile into `prod` `/deploy` (and `staging`), then remove it from the profile.

The `pre-deploy` hook runs `secrets:check` for the deploy folders and stops a deploy while a required key there is missing or still the placeholder.

## Adding a secret

Add the key to the right table here, to `tooling/secrets/manifest.ts` (folder, environments, required or optional), to `.env.example` (placeholder) and, if a container reads it, to `config/deploy.yml`, `.kamal/secrets` and `deploy/compose.yaml`. `bun tooling/secrets/check.ts` fails when the manifest and these files disagree. Run `bun run secrets:init` for each environment that needs it before merging the code that reads it, then fill the value.
