# Secrets

Fails when a secret could land in git: a private key, a known token format
(GitHub, Anthropic, OpenAI, AWS, Slack, Google, Supabase, JWT), a password in a
URL, a `*_KEY`, `*_TOKEN`, `*_SECRET`, `*_PASSWORD` or `*_JSON` assignment with a
real value, or a tracked `.env` file that is not `.example`.

`check.ts` reads every file git tracks or would add (`git ls-files -co
--exclude-standard`), so a new untracked file is checked before it is committed.

## Use it

```sh
bun tooling/secrets/check.ts
```

- `bun run lint` runs it, so `bun run ci` and CI fail on a hit.
- Placeholders pass: empty, `changeme`, `<...>`, `${VAR}`, `$(...)`.
- A reviewed false positive takes `lint:secret-ok <reason>` on the same line.

## Decisions

- A Bun script like `tooling/go-comments`, not gitleaks: no new binary in mise
  or CI. It is a tripwire for the formats we use, not a full history scan; run
  gitleaks over history before making a private repo public. (agent, 2026-12-13)
