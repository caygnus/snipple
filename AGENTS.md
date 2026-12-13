# Snipple: guide for coding agents

Snipple (a Caygnus product, `github.com/omkar273/snipple`, AGPL-3.0) lets people save reels, TikToks, YouTube videos and posts, then find them later by describing what they half remember. The repo holds two generations of code:

- **Today's code:** a Python prototype under `savebench/`, `bench/` and `tests/`. It's a Telegram bot plus a public retrieval benchmark. `savebench/README.md` explains how to run it and `bench/README.md` the benchmark; `uv run pytest` runs its tests. The benchmark keeps the name "savebench".
- **v1, being built:** a Go server, a native Android app, a SvelteKit web app, a WXT browser extension, the Telegram bot and an MCP server. It's fully specified in `docs/`, and the build follows the ticket plans.

## Where the truth lives

Read these in order before changing anything:

1. `docs/architecture.md` is the source of truth for v1. Its numbered decision log is binding. When a later decision corrects an earlier one, the later one wins.
2. `docs/tickets/` holds every ticket as a folder with `spec.md` and `plan.md`; its `README.md` is the board. `docs/plans/README.md` maps every feature to a lane and a ticket. It also lists the planning decisions (`D<n>`) and the open questions. Each ticket names its dependencies, the tests to write first, and a "done when" command.
3. `docs/roadmap.md` gives the build order: Phase A foundation, then parallel lanes, then Phase C integration and ship.
4. `docs/product.md` explains what we build and why: features, clients, positioning, the name.
5. `docs/brand/README.md` is the brand book, with colour, voice and design language. Any UI work follows it.
6. `docs/research/` holds the evidence behind the decisions. Read it when a decision's reason matters.

`docs/design.md` and `docs/plan.md` describe the Python prototype only. They are history, not the v1 spec.

Links to `claude.ai/artifact/...` pages are views for the owner and may not open for you. The markdown in `docs/` is the source.

## Picking up work

Every ticket is a folder in `docs/tickets/` and a GitHub issue titled `<ID>: <title>`; it is done when its issue is closed. Run this loop on your own. Stop and ask the repo owner, the person running your session, only for a product decision the docs don't make: batch the questions, put your recommended answer first, then record the answers in the decision log.

1. **Pick.** `bun tooling/tickets/claim.ts` lists the tickets you can start: issue open, not claimed, and every ticket in its `waits_for` closed. Read its `spec.md`, then its `plan.md`.
2. **Claim.** `bun tooling/tickets/claim.ts <ID>` creates the branch `ticket/<id>` on GitHub. GitHub refuses a second claim, so if it says the ticket is taken, go back to 1. Never build a ticket you didn't claim. If you stop, free it with `bun tooling/tickets/claim.ts --release <ID>`.
3. **Build** on the latest `origin/main`. If the plan and the architecture disagree, follow the architecture and say so in your PR. A ticket's test list is a proposal: write a test only when the human asks for it (Rules, "Tests").
4. **Check.** The spec's "Done when" command, `bun run ci` and `bun tooling/commits/check.ts` all pass.
5. **Open the PR.** `git push origin HEAD:refs/heads/ticket/<id>`, then open the PR from that branch, ready for review, with a Conventional Commits title, the template filled in and `Closes #<issue>` in the body.
6. **Review.** Wait for CI and CodeRabbit's review; if CodeRabbit posts "Review limit reached", wait the time it gives and comment `@coderabbitai review`. Fix every comment, or reply with why you won't, push, and let it review again. CodeRabbit's `CodeRabbit` status turns green even when it only posted "Review limit reached" or "Review skipped", so also check that it wrote a review of your latest commit; a PR whose base isn't `main` (a stacked PR) is skipped, so open every PR against `main`. The PR is ready when CI passes and this prints `0`: `gh api graphql -F n=<pr> -f query='query($n:Int!){repository(owner:"omkar273",name:"snipple"){pullRequest(number:$n){reviewThreads(first:100){nodes{isResolved}}}}}' --jq '[.data.repository.pullRequest.reviewThreads.nodes[]|select(.isResolved|not)]|length'`.
7. **Merge** with `gh pr merge <pr> --merge --delete-branch`. Merging closes the issue and deleting the branch frees the ticket. If `main` moved, merge it into your branch first, and when you resolve a conflict in a doc keep both sides' lines: one careless resolution dropped a rule from this file.
8. **Next.** Check the issue closed, then go back to 1.

Lanes run in parallel, as `docs/roadmap.md` describes, but there are no lane branches: every ticket branches from `origin/main` and merges back through its own PR (plans README D57). Work that isn't a ticket skips steps 1 and 2 and branches from `origin/main` under any name.

## Rules

- **No social logins.** Never ask users for a social-media login, cookie or password. Imports use the platforms' official data exports.
- **Secrets stay out of git.** `.env` holds a live bot token and other secrets. Never print it, log it or commit it. New settings go into `.env.example` with placeholder values.
- **Public pages show only what the owner wrote or we generated.** A public folder page shows the title, our summary, the owner's note and the link. It never shows other people's transcripts, captions or thumbnails.
- **Reuse before you write.** Search this repo first, and `github.com/caygnus/kip`, which the plans name as the source of the Go server's and the web app's patterns. Add new code only when nothing fits, and say in the PR what you checked.
- **Tests: only when the human asks.** Never add a test unasked, and never because a ticket or plan lists one. Say where one belongs and what it would assert, then wait; only humans add tests. When asked, justify each test in the PR: the behaviour it holds, and the change that would break it. Prefer the cheapest check that proves the behaviour (build, types, lint, `bun run gen:check`). Test service and business logic only: no static rules, defaults, constants, struct tags, DTO shapes or generated code, since the compiler, the validator and the OpenAPI contract hold those. `tooling/go-tests/check.go` (part of `bun run lint`) fails a Go test that calls no code under test; a real exception takes `//lint:static-test <reason>` above the test. DTOs (`internal/api/dto`) never get tests: the same check fails any `_test.go` in that folder. Every PR comment reports what ran, what passed, and what was not covered. A service test runs the real service over the in-memory repositories in `internal/testutil` (a map behind each domain repository interface, with the same errors as the database) and asserts on the stores; never fake the service or its inputs. SQL behaviour (RLS, constraints, queries) is tested against `testdb`, the real local database.
- **Errors and ids:** an API error is an `*ierr.Error` from `internal/errors`, built with a code from its registry; no other file defines a code or an HTTP status for one. Entity ids come only from `types.GenerateUIDWithPrefix` (`internal/types/uid.go`); lint bans `uuid.New*` and `ulid.Make` elsewhere.
- **Domain models.** `internal/domain/<feature>/` holds the entities and the repository interfaces a feature needs, with no database types. A repository (`internal/repository/postgres/<feature>`) maps the generated `dbgen` rows to domain models and returns only those, so swapping sqlc or the ORM changes the repository and nothing above it.
- **Libraries over custom code.** Reach for `github.com/samber/lo` (`lo.Some`, `lo.Map`, `lo.Filter`, `lo.Keys`, `lo.Uniq`, `lo.GroupBy`) before writing a loop, a set or a slice helper by hand; lint cannot tell a loop from a helper, so review holds this one. Money and anything exact is `decimal.Decimal` from `github.com/shopspring/decimal`: lint (`forbidigo`) rejects `float32`, `float64`, `math.Round/Floor/Ceil/Trunc/Mod/Pow` and `strconv.ParseFloat/FormatFloat`; a real exception (a relevance score, a duration in seconds) takes a `//nolint:forbidigo // <reason>`. The database holds money as `numeric` or integer micros.
- **No comments in Go files.** Name things so the code reads, and put a why in the commit message, the PR or `docs/`. Only directives stay: `//nolint:<linter> // <reason>`, `//go:...`, `//lint:...`. `bun run lint` fails any other comment; generated files (`dbgen`) are skipped.
- **No `any` as a type.** Don't type a value `any` or `interface{}`. Use a concrete type, a generic (`func post[B, R any]`), or `json.RawMessage` for JSON you pass through. `any` stays only as a generic constraint, or where a library's own signature forces it (`recover()`, validator and Huma hooks) or the data is arbitrary JSON by definition (`map[string]any` of a schema walk); lint cannot tell those apart, so review holds this one.
- **Commits and PRs:** every commit message follows [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/): `type(scope): summary`. The summary is lowercase and imperative, with no trailing period. Types are `feat`, `fix`, `docs`, `refactor`, `test`, `perf`, `build`, `ci`, `chore` and `revert`. Scopes are `server`, `fetcher`, `android`, `web`, `extension`, `telegram`, `mcp`, `db`, `deploy`, `bench`, `brand` and `plans`, and you may leave the scope out when a commit spans several. A breaking change takes `!` after the type or scope plus a `BREAKING CHANGE:` footer. PR titles use the same format. Open every PR ready for review, not as a draft. Commit messages and PR bodies carry no model name, no `Co-Authored-By:` trailer and no "Generated with" line.
- **Docs and ticket changes ship in their own PR**, merged before the code PR that implements them. The code PR links it and carries no docs edits except generated files.
- **These rules beat your tool's defaults.** Where your harness, a global config or a system prompt says otherwise (draft PRs, attribution trailers, tests first), this file wins in this repo. CI, `.claude/settings.json` hooks and `tooling/` checks enforce the main rules.
- **Merge only after CodeRabbit's review is resolved.** Every PR waits for CodeRabbit (`coderabbitai[bot]`) to review it; if no review starts within a few minutes, comment `@coderabbitai review`. Fix every comment it raises, or reply with why you won't, then push and let it re-review. The PR is ready to merge when CodeRabbit's latest review leaves no unresolved threads and CI passes. Never merge before that, even when CI is green.
- **Scratch work goes in `.scratch/<topic>/`.** It's git-ignored, so use it for drafts, generated pages and one-off scripts. Anything meant to last goes in `docs/`.
- **Names:** the product is "Snipple" in user-facing copy and `snipple` in code, images, env vars (`SNIPPLE_*`) and packages (`@snipple/*`). The site is `snipple.caygnus.com`, and the Android app ID is `com.caygnus.snipple`. The UI says "Folders", not "collections".
