# Commits

Holds the AGENTS.md "Commits and PRs" rule in code. `check.ts` fails when:

- a commit since the base branch (merge commits skipped) is not
  `type(scope): summary` with a type and scope from AGENTS.md, has a capital or
  a trailing period in the summary, or has `!` without a `BREAKING CHANGE:`
  footer;
- a commit message or the PR body carries a `Co-Authored-By:` trailer, a
  "Generated with" line, an assistant's noreply address or a model name;
- the PR is a draft.

## Use it

```sh
bun tooling/commits/check.ts             # commits in origin/main..HEAD
bun tooling/commits/check.ts origin/foo  # another base
```

- `.github/workflows/pr-rules.yml` runs it on every pull request event,
  including body edits, with `PR_BODY` and `PR_DRAFT` set (read in
  `config.ts`). It skips bot PRs (Dependabot's messages aren't
  conventional), as `pr-title.yml` does.
- Run it yourself before pushing; `bun run ci` does not, so Dependabot's
  PRs still pass `ci`.
- `tooling/agents/claude-pretool.ts`, a Claude Code `PreToolUse` hook in
  `.claude/settings.json`, uses the same patterns to stop a bad `git commit`
  or `gh pr create` before it runs.

## Decisions

- One Bun script for commits and the PR body, beside `tooling/secrets`; the
  PR title check is a separate action (PR #204). (agent, 2026-12-14)
