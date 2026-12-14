# Secrets

Fails when a secret could land in git: a private key, a known token format
(GitHub, Anthropic, OpenAI, AWS, Slack, Google, Supabase, JWT), a password in a
URL, a `*_KEY`, `*_TOKEN`, `*_SECRET`, `*_PASSWORD` or `*_JSON` assignment with a
real value, or a tracked `.env` file that is not `.example`. A GitHub workflow or action that reads `secrets.<name>`, `secrets[...]`,
`secrets: inherit` or the whole `secrets` object also fails, and so does a `#secret` key in
`deploy/.env.example` that `docs/secrets.md` does not name.

`check.ts` reads every file git tracks or would add (`git ls-files -co
--exclude-standard`), so a new untracked file is checked before it is committed.

## Use it

```sh
bun tooling/secrets/check.ts
```

- `bun run lint` runs it, so `bun run ci` and CI fail on a hit.
- Placeholders pass: empty, `changeme`, `__FILL_ME__`, `<...>`, `${VAR}`, `$(...)`.
- Workflow allowlist: `GITHUB_TOKEN` only (`WORKFLOW_SECRET_ALLOWED` in `check.ts`). Everything else is read from
  Infisical through GitHub OIDC; the exceptions are listed in `docs/secrets.md`. Adding a name to the allowlist
  takes a decision-log entry.
- A reviewed false positive takes `lint:secret-ok <reason>` on the same line.

## Create, import and check the Infisical keys

`manifest.ts` is the one list of keys: folder, environments, required or optional, and which keys are set by hand. `cli.ts` reads it, needs the `infisical` CLI after `infisical login`, and reads the project from `INFISICAL_PROJECT_ID`. No command prints a value.

```sh
bun run secrets:init --env=prod --dry-run     # names it would create
bun run secrets:init --env=prod               # folders and keys, each `__FILL_ME__`; never overwrites
bun run secrets:import --env=dev --from .env [--default-folder=/prototype] [--dry-run]
bun run secrets:check --env=prod              # required keys missing or still `__FILL_ME__`; exit 1 if any
```

- `--env` is `dev`, `staging`, `prod` or `all` (default `prod`; `import` needs one).
- `secrets:check --scope=deploy` reads only the folders Kamal exports; `.kamal/hooks/pre-deploy` runs it for `prod`.
- Optional keys are listed but never fail the check. Keys set by hand are not created, because a placeholder would fail the server's parsing or switch a feature on.
- `check.ts` fails when the manifest, `docs/secrets.md`, `deploy/.env.example`, `config/deploy.yml` or the folder loop in `.kamal/secrets` disagree.

## Decisions

- A Bun script like `tooling/go-comments`, not gitleaks: no new binary in mise
  or CI. It is a tripwire for the formats we use, not a full history scan; run
  gitleaks over history before making a private repo public. (agent, 2026-12-13)
