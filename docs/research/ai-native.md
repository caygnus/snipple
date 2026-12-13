# AI-native repo: what agents rely on, what strong repos do, and what Snipple should change (2026-12-14)

The goal: any coding agent, in any harness (Claude Code, Codex, Cursor, Copilot, Gemini CLI, Windsurf, Amp, Zed and others), picks up a ticket and takes it to a merged PR with nothing but this repo, `gh` and the toolchain. Today it can't, because some rules live only in the owner's `~/.claude/`, some are prose that nothing checks, and nothing stops two agents from building the same ticket.

Sources are primary: the tools' own docs, GitHub's docs, and the files in the repos named. Every claim links to its source in [Sources](#sources). "Unverified" means no primary source confirmed it. This doc complements [oss-conventions.md](oss-conventions.md), which covers CI security, dependencies, licensing and releases. It doesn't repeat that ground.

## TL;DR

- **Instruction files are already fine.** `AGENTS.md` plus a `CLAUDE.md` that is just `@AGENTS.md` reaches Codex, Copilot (cloud agent, CLI, code review, VS Code), Cursor, Windsurf/Devin, Amp, Zed, Jules and Claude Code [agents-md] [codex-agents] [gh-instr] [claude-memory]. Gemini CLI is the exception: it needs `.gemini/settings.json` with `context.fileName` [gemini-md]. Sentry, ruff and workers-sdk use the same pointer layout [sentry-agents] [ruff-agents] [wsdk-agents].
- **The gaps are process and enforcement.**
  - Nothing claims a ticket, so parallel sessions collide.
  - Nothing blocks a draft PR or an attribution trailer, and the Claude Code harness adds both by default.
  - Until the owner added ruleset 29425664 on 2026-12-14, `main` had no protection, so the CodeRabbit-then-merge rule (PR #207) was prose only.
  - A merge already lost a rule: commit `a41b3e3` ("Merge main into claude/agents-ready-prs", part of PR #202) resolved a conflict by dropping PR #200's "docs ship in their own PR" line from `AGENTS.md`. Nobody noticed.
- **The claim lock:** `POST /repos/{owner}/{repo}/git/refs` creates `refs/heads/ticket/<id>`. GitHub answers **422 "Reference already exists"** to a second create (tested against this repo on 2026-12-14), so two racing agents can't both win. Labels and assignees aren't locks: every agent here uses the owner's account [gh-assign], and prow's `/assign` and rustbot's `claim` don't guard against races either [prow-assign] [rustbot].
- **The owner has made most of the loop binding.** Ruleset 29425664 on `main` has an **empty bypass list**, which matters because classic branch protection exempts admins and every agent runs as the admin [gh-rulesets]. It requires a PR, resolved conversations and the `ci`, `images`, `ssrf` and `CodeRabbit` checks, and it blocks force pushes and deletion. Delete-branch-on-merge and auto-merge are on.
- **The owner still has to act** (see [Owner actions](#owner-actions)):
  - Add `pr-rules` and `conventional-commits` to the required checks.

## 1. Inventory: what an agent relies on today

### In the repo

| What | Where | Enforced by |
|---|---|---|
| Rules, reading order, how to pick up work | `AGENTS.md` (`CLAUDE.md` = `@AGENTS.md`) | Partly, see below |
| Tickets: spec, plan, `waits_for`, "done when" | `docs/tickets/<ID>-*/spec.md`, `plan.md`; board `docs/tickets/README.md` | Nothing; the board is hand-edited now |
| Tickets as GitHub issues | 161 issues titled `<ID>: <title>`, labelled `lane:*` | Nothing links them to PRs |
| Decisions | `docs/architecture.md` decision log, `docs/plans/README.md` (`D<n>`) | Review |
| No comments in Go | `tooling/go-comments` | `bun run lint` |
| Tests call code under test; no DTO tests | `tooling/go-tests` | `bun run lint` |
| No floats or `uuid.New*` | `server/.golangci.yaml` (`forbidigo`) | `bun run lint` |
| Secrets stay out of git | `tooling/secrets` | `bun run lint` |
| PR title is Conventional Commits | `.github/workflows/pr-title.yml` (PR #204) | CI, not required |
| CI, images, SSRF gate, govulncheck, zizmor, oasdiff | `.github/workflows/*` | CI, none required |
| PR template (reuse, checks run, not covered) | `.github/pull_request_template.md` | Nothing |
| CodeRabbit config and the review-then-merge rule | `.coderabbit.yaml`, `AGENTS.md` (PR #207, open) | Nothing until required |
| Brand skill | `.claude/skills/snipple-brand/SKILL.md` | Claude Code only |

### Only outside the repo

From the owner's `~/.claude/CLAUDE.md` and memory (`~/.claude/projects/-Users-omkar-src-code/memory/`):

| Rule | Where | Status in the repo |
|---|---|---|
| No model name, `Co-Authored-By` or "Generated with" in commits and PRs | global `CLAUDE.md` | In `AGENTS.md`, unenforced. The Claude Code harness adds both lines by default |
| Open PRs as drafts | global `CLAUDE.md` | Overridden for Snipple by `AGENTS.md` and by memory `snipple-prs-ready-not-draft`. An agent that reads the global file but not the memory gets it wrong |
| Reuse before you write; say what you checked | global `CLAUDE.md` | In `AGENTS.md` and the PR template |
| Start sub-sessions on the highest model | global `CLAUDE.md` | Personal; stays outside (see item 14) |
| Compact instructions (keep goal, decisions, files, commands, failure, next step) | global `CLAUDE.md` | Personal; stays outside |
| Ask before deciding; batch the questions, recommendation first; record the answers | memory `ask-before-deciding` | `AGENTS.md` said "ask the owner" without the batching or recording. Fixed in this PR |
| Brand work goes layer by layer with the owner | memory `brand-design-workflow` | `docs/brand/` and the brand skill cover the output, not the process; owner's call |
| Product decided in order: features, clients, stack, data/AI, deploy, launch | memory `savebench-product-direction` | Done; `docs/product.md` records the result |
| The board generator, `build_board.py` | the owner's git-ignored `.scratch/tickets/` | Not in the repo, and already out of date: its intro text still says "write the tests first" |
| How the 161 issues were created | not found | Every issue body says "Open the PR as a draft", which is stale |

### Prose that nothing enforces, and drift

- `CONTRIBUTING.md` contradicted `AGENTS.md`: "Write its tests first" and "open your pull request as a draft". Fixed in this PR.
- The "docs and ticket changes ship in their own PR" rule (PR #200) was lost in a merge, as described in the TL;DR. Restored in this PR.
- "Merge only after CodeRabbit" (PR #207), "ready for review, not draft", and "no attribution" have no check, and at the start of this audit `main` had no protection (`GET /branches/main/protection` returned 404, and there were no rulesets). The owner added ruleset 29425664 the same day.
- The issues for A-12 and A-13 stayed open after their PRs (#117, #132) merged, because the PRs didn't carry `Closes #n`. Closed on 2026-12-14 at the owner's request; A-14 (A-GATE) was already closed, so 29 lane tickets are ready.
- Every agent uses the owner's GitHub account, so assignees, review approvals and "who claimed it" can't tell sessions apart.
- The repo allows merge commits and squash; history uses merge commits, so every commit on a branch lands in `main` and needs a conventional message, not just the PR title.

## 2. How each harness reads instructions

| Tool | Reads | AGENTS.md? | Notes |
|---|---|---|---|
| Codex CLI | `AGENTS.override.md` or `AGENTS.md` per directory, root to cwd | Yes | 32 KiB combined cap (`project_doc_max_bytes`) [codex-agents] |
| Copilot cloud agent, CLI, code review | `.github/copilot-instructions.md`, `.github/instructions/*.instructions.md` (`applyTo`), nearest `AGENTS.md`, or a root `CLAUDE.md`/`GEMINI.md` | Yes | VS Code Chat reads `AGENTS.md` only; JetBrains, Visual Studio and Xcode Chat read none of them [gh-instr] [gh-instr-support] |
| Cursor | `.cursor/rules/*.mdc` (`alwaysApply`, `globs`), nested `AGENTS.md` | Yes | Cursor's docs domain now redirects to "Grok Build" docs [cursor-rules] |
| Gemini CLI | `GEMINI.md` hierarchy | **Only with `context.fileName`** in `.gemini/settings.json` | [gemini-md] [gemini-config] |
| Claude Code | `CLAUDE.md` chain; `AGENTS.md` natively since v2.1.277, but only when no `CLAUDE.md` exists | Via `@AGENTS.md` | Keep the import: a personal `CLAUDE.local.md` switches native reading off [claude-memory] |
| Windsurf / Devin Desktop | `AGENTS.md` root and per folder, `.windsurf/rules/` | Yes | [devin-agents] |
| Devin cloud | root and nested `AGENTS.md` | Yes | First 16 KiB of each file only [devin-cloud] |
| Amp | `AGENTS.md` up the tree; falls back to `AGENT.md`, `CLAUDE.md` | Yes | [amp] |
| Zed | **first match only** of `.rules`, `.cursorrules`, `.windsurfrules`, `.clinerules`, `.github/copilot-instructions.md`, `AGENT.md`, `AGENTS.md`, `CLAUDE.md`, `GEMINI.md` | Yes, unless an earlier file exists | Adding `copilot-instructions.md` would hide `AGENTS.md` from Zed [zed] |
| Aider | only what `.aider.conf.yml` `read:` lists | No | [aider] |

What this means here:

- **Keep `AGENTS.md` as the only rule file.** Add `.gemini/settings.json`.
- **Add no `copilot-instructions.md`, `.cursor/rules` or `.cursorrules`.** They would duplicate rules and, for Zed, shadow `AGENTS.md`.
- **Watch the size.** `AGENTS.md` is about 10 KB, well under Codex's 32 KiB and Devin's 16 KiB caps. Keep the rules near the top.
- **Real repos agree.** Sentry's `AGENTS.md` opens "AGENTS.md files are the source of truth… Do not add to CLAUDE.md" [sentry-agents]. workers-sdk warns that "copied versions, rule lists, and counts become stale" [wsdk-agents]. VS Code and Temporal put the source of truth in `copilot-instructions.md` [vscode-copilot] [temporal-agents], a vendor-specific file that other agents may miss.

## 3. Claude Code project settings

Claude Code reads a committed `.claude/settings.json`. It ranks below `settings.local.json` and above the user's `~/.claude/settings.json`, and lists merge across files [claude-settings].

- **`deny` rules** apply even before the folder is trusted. A Bash deny "isn't a security boundary", but `Read(./.env)` reliably stops the Read tool [claude-perms].
- **Hooks:**
  - A `PreToolUse` hook gets the tool input as JSON on stdin.
  - Exit code `2` blocks the call and shows stderr to the model; any other non-zero code does **not** block.
  - `$CLAUDE_PROJECT_DIR` points at the project [claude-hooks].
- **`attribution`** (it replaces the deprecated `includeCoAuthoredBy`) controls the commit trailer and PR line. It can be set in the project file [claude-settings]. Sentry commits `includeCoAuthoredBy: false` [sentry-claude].
- **Project skills, subagents and MCP:** skills go in `.claude/skills/<name>/SKILL.md`, subagents in `.claude/agents/*.md`, and project MCP servers in `.mcp.json`, which each user must approve [claude-dir].
- **Procedures move into skills:** Sentry, Next.js, Airflow and pydantic-ai keep policy in `AGENTS.md` and procedures in skills, often in a tool-neutral `.agents/skills/` symlinked from `.claude/skills` [sentry-agents] [nextjs-agents] [airflow-agents].

## 4. GitHub-hosted agents and issue-to-PR flows

- **claude-code-action:**
  - Responds to `@claude` mentions and can trigger on issue assignment or a label.
  - Needs the Claude GitHub App and an `ANTHROPIC_API_KEY` or `CLAUDE_CODE_OAUTH_TOKEN` secret.
  - Creates branches with the `claude/` prefix and reads `CLAUDE.md` [cca-docs] [cca-usage].
  - Only users with write access can trigger it, and bots only if allow-listed.
  - Pass the app token, not `GITHUB_TOKEN`: commits made with `GITHUB_TOKEN` don't trigger CI [cca-docs].
  - pydantic-ai limits it to owners, members and collaborators, with an `--allowedTools` list [pyd-atclaude]. Temporal gates it by team or label using a least-privilege app token [temporal-review].
- **Copilot cloud agent:**
  - Assign an issue to `@copilot`. It opens a **draft** PR on a `copilot/` branch.
  - It "cannot mark its pull requests as 'Ready for review' and cannot approve or merge", and its workflows wait for a human to approve the run [gh-copilot-use] [gh-copilot-risks]. So it can't run this repo's loop alone.
  - Its environment comes from `.github/workflows/copilot-setup-steps.yml`, which needs one job named `copilot-setup-steps` [gh-copilot-env].
- **Codex:** `@codex review` posts a GitHub review limited to P0 and P1 issues. It reads a `## Code Review Rules` section of `AGENTS.md` [codex-github].

## 5. CodeRabbit

PR #207 adds `.coderabbit.yaml`. Points that matter for an autonomous loop:

- **It reads `AGENTS.md` by default.** The default `knowledge_base.code_guidelines.filePatterns` already include `**/AGENTS.md`, `**/CLAUDE.md` and `.claude/rules/**` [cr-guidelines].
- **Drafts:** `reviews.auto_review.drafts` defaults to false, so a draft PR is never reviewed [cr-config]. Another reason for ready-for-review PRs.
- **Unit tests:** `reviews.finishing_touches.unit_tests.enabled` defaults to **true** [cr-config]. That conflicts with "tests only when the human asks". Set it to false in #207 or a follow-up.
- **Auto-approval:** `auto_approvals` approves only when the latest commit has a finished review, every required thread is resolved and no `error` check fails [cr-autoapprove]. With `fail_commit_status: true` it posts a `CodeRabbit` commit status (the context name on PR #207) [cr-config].
  - CodeRabbit says its approval counts toward required approvals. GitHub's docs only say approvals must come from users with write access. Unverified on GitHub's side.
- **Learnings:**
  - Reply to a comment and mention `@coderabbitai` to teach it.
  - Learnings are repo-local on public repos.
  - The owner curates them at app.coderabbit.ai [cr-learnings].
- **Rate limit.** The free open-source plan caps reviews per hour. On 2026-12-14, PR #215 got "Review limit reached… Next included review available in 55 minutes" instead of a review. Parallel agents will queue behind each other. An agent that sees this note waits until the time it gives, then comments `@coderabbitai review`; it doesn't merge without the review [cr-ratelimits].
- **A green status is not a review.** On 2026-12-14 the `CodeRabbit` status was SUCCESS on PRs #215 and #216 while CodeRabbit had only posted "Review limit reached" (#215) or "Review skipped: auto reviews are disabled on base branches other than the default branch" (#216). The ruleset's required `CodeRabbit` check therefore doesn't prove a review happened, and the thread count is vacuously zero. Open every PR against `main`: stacked PRs are skipped, and merging the stack's base retargets the next PR only after the first merges. #215 and #216 were merged without a CodeRabbit review at the owner's instruction.
- **Commands:** `@coderabbitai review`, `full review`, `pause`, `resume` and `resolve` [cr-commands]. An agent must never use `resolve` to skip fixes.
- **How an agent knows the review is done:**
  1. The `CodeRabbit` status on the head commit is no longer pending.
  2. GraphQL `pullRequest.reviewThreads { isResolved }` has no `false`. (`isResolved`, `isOutdated` and `resolveReviewThread` exist in the live schema, checked by introspection.)

## 6. Claiming work without duplicates

What fails:

- **Assignees.** An issue takes up to 10, `--add-assignee @me` never fails, and every agent here is the same login [gh-assign].
- **Labels.** Anyone can re-add one.
- **A plain `git push` of a claim branch.** It succeeds when the ref already points at the same commit or fast-forwards, so two agents starting from the same `main` both "win". A local test with `git push --force-with-lease=<ref>:` (empty expected value) failed correctly, but that wasn't tested on github.com.
- **Detection alone.** `Issue.closedByPullRequestsReferences` shows linked PRs, but two agents can both see none.
- **Existing bots.** Prow `/assign` and rustbot `claim` don't handle races [prow-assign] [rustbot].

What other repos do:

- ruff and Airflow tell agents to check for existing PRs before starting and again before opening one [ruff-contrib] [airflow-agents].
- pydantic-ai keeps a claims ledger skill: claim before validating, treat a live worktree as ownership, release stale claims [pyd-claims].

What works here: **create the ref through the API.** `POST /repos/{owner}/{repo}/git/refs` with `ref=refs/heads/ticket/<id>`:

- It returned 201 the first time and **422 "Reference already exists"** the second, against this repo on 2026-12-14.
- The ref is the claim. The PR's head branch is the same ref.
- `Closes #n` closes the issue on merge into the default branch [gh-closing].
- Delete-branch-on-merge removes the ref [gh-autodelete].
- `--release` deletes it by hand.
- A stale claim (a `ticket/*` branch with no PR for a day) can be released by the owner, or by any agent after commenting on the issue.

## 7. Patterns from agent-friendly OSS repos

Checked at `HEAD` on 2026-12-14: getsentry/sentry, pydantic/pydantic-ai, cloudflare/workers-sdk, astral-sh/ruff, microsoft/vscode, vercel/next.js, apache/airflow, temporalio/temporal. openai/codex removed its root `AGENTS.md` and skills on 2026-09-30 [codex-pr].

1. **One canonical file; the rest are pointers.** Seen in Sentry, ruff, workers-sdk and pydantic-ai, which uses a symlink.
2. **Nested `AGENTS.md` per package**, routed from the root and updated in the same change (Sentry, workers-sdk, pydantic-ai). Snipple can add `server/AGENTS.md` and `apps/*/AGENTS.md` once lanes start.
3. **One named "done" command, narrow local runs, CI for the rest:** `prek run` in Sentry [sentry-agents], `pnpm check` in workers-sdk [wsdk-agents], "do not run broad type checks… solely as a completion ritual" in VS Code [vscode-copilot]. Here the command is `bun run ci`.
4. **PR bodies checked by machines.** workers-sdk validates the PR description [wsdk-prdesc]. Next.js requires a `### Verification` section [nextjs-agents]. Temporal's template asks "How did you test it?" [temporal-template].
5. **No agent attribution:** Next.js [nextjs-agents], pydantic-ai [pyd-agents] and Airflow [airflow-agents] say so in prose, and Sentry sets it in `.claude/settings.json` [sentry-claude].
6. **Locked-down CI agents:** trusted-association triggers, tool allow-lists, capped outputs, and action limited to the invoking issue or PR (pydantic-ai, Temporal, workers-sdk) [pyd-atclaude] [temporal-review] [wsdk-bonk].
7. **Check for duplicates before starting**; pydantic-ai keeps a full claims ledger [pyd-claims].

Anti-patterns:

- **A hook or config that quietly contradicts the rule file.** ruff's web SessionStart hook works around its own `CLAUDE.md` [ruff-hook].
- **The source of truth in a vendor file** (VS Code, Temporal).
- **30 KB root files that mix policy and procedure** (Next.js, Airflow).

## 8. Ranked proposal

Ranked by how much each item cuts wasted or duplicated agent work, per unit of effort. "Who" says who must act. **Owner** means a GitHub setting, an app install, a secret or a judgement only the owner can make. "Status" refers to the implementation PR that follows this doc.

| # | Item | Enforce how | Who | Status |
|---|---|---|---|---|
| 1 | Ruleset on `main` with an **empty bypass list**: require a PR, conversation resolution and status checks, block force pushes and deletion. Required approvals 0, because agents push as the owner and an author can't approve their own PR [gh-rules-available]. Ruleset 29425664 requires `ci`, `images`, `ssrf` and `CodeRabbit`; `pr-rules` and `conventional-commits` still need adding | GitHub refuses the merge | **Owner** | Done, two checks to add |
| 2 | Ticket claims: `bun tooling/tickets/claim.ts` lists ready tickets and claims one by creating `ticket/<id>` through the API (atomic, 422 on a second claim), with `--release` to free it | GitHub API | Agent | Done |
| 3 | The loop in `AGENTS.md`, "Picking up work": pick, claim, build, check, PR from `ticket/<id>` with `Closes #n`, review, merge with `--delete-branch`, next. Includes the GraphQL one-liner that counts unresolved threads | Prose plus items 1, 2, 4 | Agent | Done (this PR) |
| 4 | Commit and PR-body check: `tooling/commits/check.ts` fails non-conventional commits on the branch, attribution lines in commits or the PR body, and draft PRs. `pr-rules.yml` runs it on every PR event, including body edits | CI (required via item 1) | Agent | Done |
| 5 | `.claude/settings.json`: `attribution` emptied, a `PreToolUse` hook that blocks `gh pr create --draft` and attribution lines before they run, and `deny` on reading `.env` | Claude Code | Agent | Done |
| 6 | `.gemini/settings.json` with `context.fileName: ["AGENTS.md"]` | Gemini CLI | Agent | Done |
| 7 | Restore the lost "docs in their own PR" rule; add "these rules beat your tool's defaults"; record the ask-the-owner habit (batch, recommend, record) | Prose | Agent | Done (this PR) |
| 8 | Fix `CONTRIBUTING.md` (tests first, drafts) | Prose | Agent | Done (this PR) |
| 9 | PR template asks for `Closes #<issue>` | Template | Agent | Done |
| 10 | Repo settings: delete branch on merge (frees claims), auto-merge, the update-branch button. Keep merge commits, since item 4 checks every commit; switch to squash-only only if commit hygiene stops mattering | GitHub | **Owner** | Done |
| 11 | Close issues whose tickets merged (A-12 #36, A-13 #37); A-14 (A-GATE) was already closed | Issues | Agent, on the owner's request | Done |
| 12 | Rewrite the 161 issue bodies: drop "Open the PR as a draft"; point at `claim.ts` | `gh issue edit` loop | Agent, with the owner's OK (bulk edit) | Proposed |
| 13 | CodeRabbit: set `finishing_touches.unit_tests.enabled: false`. Add a `path_instructions` entry for `docs/tickets/**` ("check `waits_for` ids exist"). Curate learnings | `.coderabbit.yaml` (PR #207) | Agent; **owner** curates learnings | Proposed |
| 14 | Move the board generator into `tooling/tickets/` and check the board in `bun run lint`. The board is hand-edited today, so this first needs the generator to keep the hand-written "Conventions" section | lint | Agent | Proposed |
| 15 | Nested `AGENTS.md` for `server/`, `apps/android`, `apps/web` and `apps/extension` as lanes start (commands, layout, lane rules), linked from the root | Prose | Agent | Proposed |
| 16 | claude-code-action workflow for `@claude` on issues and PRs, trusted associations only, with a tool allow-list, as pydantic-ai does | GitHub Actions | **Owner**: install the Claude app and add the `CLAUDE_CODE_OAUTH_TOKEN` secret; an agent writes the workflow | Proposed |
| 17 | `copilot-setup-steps.yml` (mise, bun install, Supabase), if the owner wants Copilot's cloud agent. It can't mark PRs ready or merge, so a human or another agent finishes its loop | GitHub Actions | **Owner** decides; an agent writes it | Proposed |
| 18 | Procedures as tool-neutral skills in `.agents/skills/`, symlinked from `.claude/skills` (for example "run the loop", "answer CodeRabbit"), once the loop proves itself | Skills | Agent | Proposed |
| 19 | Personal preferences stay outside the repo: sub-session model choice and compact instructions in `~/.claude/CLAUDE.md`. They are the owner's tooling, not project rules | — | **Owner** | Keep |

### Owner actions

1. Once the code PR has merged and `pr-rules` has run on `main`'s PRs, add `pr-rules` and `conventional-commits` to ruleset 29425664's required checks: in the repo, Settings → Rules → Rulesets → `main` → Require status checks. Or use `gh api -X PUT repos/omkar273/snipple/rulesets/29425664` with the full ruleset body; the PUT replaces the rule list.
   - Both jobs skip bot PRs. A skipped required check counts as passing.
   - CODEOWNERS (PR #204) has no effect unless "require review from code owners" is on, and it should stay off with one maintainer.
2. Done by the owner on 2026-12-14: the ruleset, delete-branch-on-merge, auto-merge, update-branch, secret scanning push protection, Dependabot security updates and CodeQL.
3. Done on 2026-12-14: A-12 (#36) and A-13 (#37) closed; A-14 was already closed.
4. Approve the bulk rewrite of the issue bodies (item 12).
5. Decide whether CodeRabbit's free review limit is enough for parallel lanes, or whether to pay for a plan; with the ruleset's required `CodeRabbit` status, the limit sets merge throughput.
6. Optional: install the Claude GitHub App and add `CLAUDE_CODE_OAUTH_TOKEN` (item 16); decide on Copilot's cloud agent (item 17).

## 9. The loop, end to end

| Step | Command or event | What holds it |
|---|---|---|
| Pick | `bun tooling/tickets/claim.ts` | Issue states plus spec `waits_for` |
| Claim | `bun tooling/tickets/claim.ts <ID>` | GitHub ref create (422 on a second claim) |
| Branch | build on `origin/main`; push `HEAD:refs/heads/ticket/<id>` | The claim ref is the PR branch |
| Build | spec, plan, architecture | `AGENTS.md`, lint |
| Checks | the spec's "Done when", `bun run ci`, `bun tooling/commits/check.ts` | CI, ruleset 29425664 |
| PR | ready for review, conventional title, template, `Closes #n` | `pr-rules`, `conventional-commits`, Claude hook |
| CodeRabbit | wait for the `CodeRabbit` status; fix or answer every thread | `required_review_thread_resolution` (ruleset 29425664) |
| Merge | `gh pr merge <n> --merge --delete-branch` | Ruleset 29425664 |
| Close | `Closes #n` closes the issue on merge | GitHub |
| Next | back to Pick | — |

## Sources

- [agents-md] AGENTS.md: https://agents.md/
- [codex-agents] Codex, AGENTS.md: https://learn.chatgpt.com/docs/agent-configuration/agents-md
- [codex-github] Codex GitHub review: https://learn.chatgpt.com/docs/third-party/github
- [codex-pr] openai/codex PR #49713: https://github.com/openai/codex/pull/49713
- [gh-instr] Copilot repository instructions: https://docs.github.com/en/copilot/how-tos/configure-custom-instructions/add-repository-instructions
- [gh-instr-support] Copilot instruction support matrix: https://docs.github.com/en/copilot/reference/custom-instructions-support
- [gh-copilot-use] Copilot cloud agent on GitHub: https://docs.github.com/en/copilot/how-tos/use-copilot-agents/cloud-agent/use-cloud-agent-on-github
- [gh-copilot-risks] Copilot cloud agent risks: https://docs.github.com/en/copilot/concepts/agents/cloud-agent/risks-and-mitigations
- [gh-copilot-env] Copilot agent environment: https://docs.github.com/en/copilot/how-tos/use-copilot-agents/cloud-agent/customize-the-agent-environment
- [cursor-rules] Cursor rules (now served as Grok Build docs): https://docs.grok.com/build/agents-window/rules
- [gemini-md] Gemini CLI GEMINI.md: https://geminicli.com/docs/cli/gemini-md/
- [gemini-config] Gemini CLI configuration: https://geminicli.com/docs/reference/configuration/
- [claude-memory] Claude Code memory and AGENTS.md: https://code.claude.com/docs/en/memory
- [claude-settings] Claude Code settings: https://code.claude.com/docs/en/settings
- [claude-perms] Claude Code permissions: https://code.claude.com/docs/en/permissions
- [claude-hooks] Claude Code hooks: https://code.claude.com/docs/en/hooks
- [claude-dir] Claude Code `.claude` directory: https://code.claude.com/docs/en/claude-directory
- [devin-agents] Devin Desktop (Windsurf) AGENTS.md: https://docs.devin.ai/desktop/cascade/agents-md
- [devin-cloud] Devin AGENTS.md: https://docs.devin.ai/onboard-devin/agents-md
- [amp] Amp AGENTS.md: https://ampcode.com/docs/customize/agents-md
- [zed] Zed instructions: https://zed.dev/docs/ai/instructions
- [aider] Aider conventions: https://aider.chat/docs/usage/conventions.html
- [cca-docs] Claude Code GitHub Actions: https://code.claude.com/docs/en/github-actions
- [cca-usage] claude-code-action usage: https://github.com/anthropics/claude-code-action/blob/main/docs/usage.md
- [cr-config] CodeRabbit configuration reference: https://docs.coderabbit.ai/reference/configuration
- [cr-guidelines] CodeRabbit code guidelines: https://docs.coderabbit.ai/knowledge-base/code-guidelines
- [cr-autoapprove] CodeRabbit automatic approvals: https://docs.coderabbit.ai/pr-reviews/automatic-approvals
- [cr-learnings] CodeRabbit learnings: https://docs.coderabbit.ai/knowledge-base/learnings
- [cr-commands] CodeRabbit commands: https://docs.coderabbit.ai/guides/commands
- [cr-ratelimits] CodeRabbit rate limits: https://docs.coderabbit.ai/management/rate-limits
- [gh-rulesets] About rulesets: https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets/about-rulesets
- [gh-rules-available] Available rules: https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets/available-rules-for-rulesets
- [gh-closing] Linking a PR to an issue: https://docs.github.com/en/issues/tracking-your-work-with-issues/using-issues/linking-a-pull-request-to-an-issue
- [gh-autodelete] Automatic branch deletion: https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/configuring-pull-request-merges/managing-the-automatic-deletion-of-branches
- [gh-assign] Assigning issues: https://docs.github.com/en/issues/tracking-your-work-with-issues/using-issues/assigning-issues-and-pull-requests-to-other-github-users
- [gh-refs] Git refs REST API: https://docs.github.com/en/rest/git/refs
- [prow-assign] Prow assign plugin: https://github.com/kubernetes-sigs/prow/blob/main/pkg/plugins/assign/assign.go
- [rustbot] rustbot issue assignment: https://forge.rust-lang.org/triagebot/issue-assignment.html
- [sentry-agents] https://github.com/getsentry/sentry/blob/HEAD/AGENTS.md
- [sentry-claude] https://github.com/getsentry/sentry/blob/HEAD/.claude/settings.json
- [pyd-agents] https://github.com/pydantic/pydantic-ai/blob/HEAD/AGENTS.md
- [pyd-atclaude] https://github.com/pydantic/pydantic-ai/blob/HEAD/.github/workflows/at-claude.yml
- [pyd-claims] https://github.com/pydantic/pydantic-ai/blob/HEAD/.agents/skills/driving-several-prs/claims.md
- [wsdk-agents] https://github.com/cloudflare/workers-sdk/blob/HEAD/AGENTS.md
- [wsdk-prdesc] https://github.com/cloudflare/workers-sdk/blob/HEAD/.github/workflows/validate-pr-description.yml
- [wsdk-bonk] https://github.com/cloudflare/workers-sdk/blob/HEAD/.github/workflows/bonk.yml
- [ruff-agents] https://github.com/astral-sh/ruff/blob/HEAD/AGENTS.md
- [ruff-contrib] https://github.com/astral-sh/ruff/blob/HEAD/CONTRIBUTING.md
- [ruff-hook] https://github.com/astral-sh/ruff/blob/HEAD/.claude/hooks/session-start-web.sh
- [vscode-copilot] https://github.com/microsoft/vscode/blob/HEAD/.github/copilot-instructions.md
- [nextjs-agents] https://github.com/vercel/next.js/blob/HEAD/AGENTS.md
- [airflow-agents] https://github.com/apache/airflow/blob/HEAD/AGENTS.md
- [temporal-agents] https://github.com/temporalio/temporal/blob/HEAD/AGENTS.md
- [temporal-review] https://github.com/temporalio/temporal/blob/HEAD/.github/workflows/claude-review-teams.yml
- [temporal-template] https://github.com/temporalio/temporal/blob/HEAD/.github/PULL_REQUEST_TEMPLATE.md
