# OSS conventions: what well-run projects do, and what Snipple should adopt (2026-12-13)

Read-only research for the owner. Every claim cites a primary source: a project's own file, a tool's docs, or GitHub's docs. Most were fetched today as raw files from the project's repo. "Unverified" means no primary source was found. Nothing here is applied. Where a recommendation contradicts `docs/architecture.md` (the decision log or the "Tools and packages" table that decision 16 fixes), it is marked **Proposal for the owner**.

What the repo has today (checked in this worktree): `server/.golangci.yaml` (v2, `default: standard` plus about 70 linters, `gofumpt` and `goimports` formatters), `.oxlintrc.json`, `.oxfmtrc.json`, `bunfig.toml` (`exact = true`, `minimumReleaseAge = 259200`, 3 days), `mise.toml` (no `mise.lock`), `CONTRIBUTING.md`, `LICENSE` (AGPL-3.0). It has no `.github/` directory, no CI workflows, no `SECURITY.md`, no `.editorconfig` and no `.gitattributes`. The GitHub repo `omkar273/snipple` (which `omkar273/snipple` resolves to) is **public**, is **owned by a user account**, and allows both merge commits and squash merges. Recent history on `main` is merge commits (`Merge pull request #32 ...`). CI is ticket A-11 (`docs/tickets/A-11-ci/spec.md`), not yet built.

## TL;DR

- A-11 hasn't written CI yet, so the cheapest wins come free if A-11 starts secure: `permissions: {}` at the top of each workflow, write access granted per job, `persist-credentials: false`, actions locked with GitHub's new **workflow lockfile** (GA 2026-10-28) or pinned to full SHAs, and **zizmor + actionlint** as a required check. In March 2026, 76 of 77 `aquasecurity/trivy-action` tags were force-pushed to credential-stealing code. That incident is the reason.
- Use **Renovate, not Dependabot**. Dependabot has no `mise` support and no security updates for `bun`. Renovate covers mise, bun, gomod, gradle, Dockerfiles, Compose and `actions.lock`, and its `config:best-practices` preset already pins digests and adds a release-age wait.
- GitHub's dependency graph does not read `bun.lock`, so Dependabot alerts and `dependency-review-action` miss the JS tree. Cover it with **OSV-Scanner**, which reads `bun.lock`, `go.mod` and `uv.lock` and checks licences, plus **govulncheck** for Go.
- Add an **oasdiff** breaking-change check on `api/openapi.yaml` (OpenAPI 3.1, which oasdiff supports in GA). Immich's workflow is the model. Use oasdiff-action 0.0.51 or later (CVE-2026-53507), or the CLI.
- **AGPL section 13:** do as Mastodon does. A configurable source URL goes in the public config API and in a "Source code" link in the web footer. This is a contract change, so it's a proposal for the owner.
- **Licence headers:** the AGENTS.md "no comments in Go files" rule rules out per-file SPDX headers. Use REUSE's `REUSE.toml` (bulk annotation) and run `reuse lint`.
- **CLA or DCO:** `CONTRIBUTING.md` offers a commercial licence. Outside contributions under AGPL alone can't be relicensed, so that offer needs a CLA (Grafana, Ghost and Caddy require one). A DCO is not enough. This is the owner's call.
- **Switch tools?** Stay on all twelve. The only follow-ups: run `mise lock`, enable oxfmt's `svelte` option, and know that bun is invisible to GitHub's dependency graph.

## Ranked recommended adoptions

Ranked by value per unit of effort. "Enforce" says whether lint or CI can hold the rule once it's in.

| # | What | Why (evidence) | Cost | Risk | Enforce |
|---|---|---|---|---|---|
| 1 | Least-privilege workflows: top-level `permissions: {}`, per-job grants, `actions/checkout` with `persist-credentials: false` | GitHub: "set the default permission for the `GITHUB_TOKEN` to read access only" [gh-secure-use]. Immich does exactly this in `.github/workflows/check-openapi.yml` [immich-openapi] | ~0: A-11 writes it once | None | zizmor `excessive-permissions`, `artipacked` [zizmor-audits] |
| 2 | Lock actions: `gh actions-lock`, which writes `.github/workflows/actions.lock`, plus the repo policy "Require lockfile". Fallback is full-SHA pins with a `# vX.Y.Z` comment, as Immich does | Lockfile pins transitive actions too, and makes in-file SHA pins "no longer necessary" [gh-lockfile]. GA on Free plans 2026-10-28 [gh-lock-ga]. The trivy-action tag hijack (GHSA-69fq-xp46-6x23) [trivy-ghsa]. Caveat: Dependabot raises no alerts for SHA-pinned actions [gh-secure-use] | 15 min | Lockfiles don't cover reusable workflows (`jobs.<id>.uses`); pin those by SHA [gh-lockfile]. zizmor's lockfile support is experimental [zizmor-usage] | Policy blocks unlocked runs [gh-policy]. zizmor `unpinned-uses` |
| 3 | zizmor + actionlint as a required check | zizmor finds template injection, dangerous triggers, unpinned uses, cache poisoning and more [zizmor-audits]. actionlint type-checks `${{ }}` and runs shellcheck on `run:` [actionlint]. Immich runs zizmor org-wide (`org-zizmor.yml`) [immich-zizmor] | 15 min | Low noise; zizmor is offline by default [zizmor-usage] | Is itself the check |
| 4 | Renovate with `config:best-practices`, majors off during the build, weekly lockfile maintenance, groups per area | See the topic 3 table. `best-practices` adds `docker:pinDigests`, `helpers:pinGitHubActionDigests`, `:maintainLockFilesWeekly` and `security:minimumReleaseAgeNpm` [renovate-presets]. Renovate regenerates `actions.lock` [renovate-gha]. Immich: `minimumReleaseAge: "5 days"`, Tuesday schedule, groups per app [immich-renovate] | 30 min, plus installing the Renovate GitHub App | Review load. Keep `bunfig.toml`'s 3-day age consistent with Renovate's (Renovate syncs to the package manager's age [renovate-mra]) | Renovate's `renovate/stability-days` status check [renovate-opts] |
| 5 | govulncheck (Go) + OSV-Scanner (bun.lock, go.mod, uv.lock) + `bun audit` | govulncheck reports only vulns your code reaches [go-vuln]. GitHub's dependency graph lists no bun ecosystem [gh-depgraph] and Dependabot has no bun security updates [dependabot-eco], so the JS tree needs OSV-Scanner (`bun.lock` supported) [osv-langs]. Google ships reusable PR workflows [osv-action] | 20 min | govulncheck-action calls itself "experimental" [govulncheck-action]; the plain CLI is fine | CI fails on findings |
| 6 | Licence allowlist in CI: `osv-scanner --licenses="<SPDX list>"` across Go, JS and Python in one tool | Uses deps.dev licence data; SPDX allowlist [osv-license]. `go-licenses` treats AGPL as "forbidden" from Google's point of view, so it needs `--allowed_licenses` [go-licenses] | 20 min, plus agreeing the list | deps.dev data gaps; Gradle without a lockfile isn't scanned (only `gradle.lockfile` or `verification-metadata.xml`) [osv-langs] | CI fails on a violation |
| 7 | oasdiff `breaking` on `api/openapi.yaml` for every PR | OpenAPI 3.1 support GA since v1.15.0 [oasdiff-31]. Immich runs `oasdiff-action/breaking` with `fail-on: ERR`, `review: false` and a SHA pin [immich-openapi]. Backstage, Infisical and Unleash run the CLI [backstage-oas] [infisical-oas] [unleash-oas]. CVE-2026-53507: action versions before 0.0.51 fetched external `$ref`s on fork PRs (SSRF) [cve-53507] | 20 min | The action's default `review: true` uploads an encrypted diff to oasdiff's server; set `review: false` so "no spec leaves CI" [oasdiff-action] | CI check; accepted breaks listed in an ignore file [oasdiff-readme] |
| 8 | Conventional Commits in CI: PR title check, plus commitlint over the PR's commit range, because `main` keeps merge commits | `amannn/action-semantic-pull-request` supports `scopes`, `requireScope` and `subjectPattern`; works on `pull_request` (no `pull_request_target` needed) [semantic-pr]. It validates only titles, which is enough only with squash merges. commitlint's CI guide uses `--from base.sha --to head.sha` [commitlint-ci]. Immich checks PR titles (`org-pr-require-conventional-commit.yml`) [immich-cc] | 20 min | A PR can edit its own workflow to skip the check; the action says "treat it as a helper" [semantic-pr] | CI check |
| 9 | `SECURITY.md` plus GitHub private vulnerability reporting | GitHub community health files [gh-community]. Scorecard's `Security-Policy` check [scorecard-checks]. Self-hosters need a place to report | 15 min | None | Scorecard |
| 10 | `go mod tidy -diff` and `mise lock` checks | `-diff` "exits with a non-zero code if the diff is not empty" [go-mod-ref]. `mise.lock` records versions and checksums; CI runs `mise install --locked` [mise-lock]. Immich commits `mise.lock` [immich-tree] | 10 min | None | CI |
| 11 | `.gitattributes` with `linguist-generated=true` (and `-diff -merge`) for `dbgen`, `packages/api-client/src/schema.d.ts` and `api/openapi.yaml`; `.editorconfig` | Linguist: generated files are "excluded from stats, hidden in diffs" [linguist]. Immich does this for its generated SDK and mobile code [immich-gitattr]. oxfmt reads `.editorconfig` [oxfmt-config] | 10 min | Hidden diffs mean reviewers must still check `gen:check` passed | None needed |
| 12 | Section 13 source offer: `SNIPPLE_SOURCE_URL` config (default the repo URL plus the running tag), a `source_url` field in `GET /v1/config`, and a "Source code" link in the web footer and the Android About screen. **Proposal for the owner:** this changes the contract frozen at A-14 | AGPL section 13 [agpl]. Mastodon: `SOURCE_BASE_URL`, `GITHUB_REPOSITORY` and `SOURCE_TAG` env vars; `source_url` in the instance API "per the AGPL license requirements"; footer link "Source Code" [mastodon-version] [mastodon-instance] [mastodon-footer] | 1 h | None | A contract test could assert the field (only if a human asks for one) |
| 13 | Repo-level secret scanning push protection (free on public repos); gitleaks or trufflehog optional | Secret scanning "runs automatically for free" on public repos [gh-secret-scan]. Push protection for users is on by default; the repo-level setting adds alerts for bypasses [gh-pushprot]. gitleaks-action needs a licence key once the repo moves to an org [gitleaks-action] | 5 min | Bypass by anyone with write access unless restricted [gh-pushprot] | GitHub blocks the push |
| 14 | Image provenance and SBOM: `docker/build-push-action` with `provenance: mode=max` and `sbom: true`, plus `actions/attest` with `push-to-registry: true` for GHCR | BuildKit SBOMs are SPDX in-toto attestations [docker-sbom]. GitHub attestations give "SLSA v1.0 Build Level 2"; Level 3 with reusable workflows [gh-attest]. `attest-build-provenance` is now a wrapper over `actions/attest` [attest-bp]. Free for public repos | 30 min, in C-04a | Needs `id-token: write` and `attestations: write` on that job only | `gh attestation verify` in the deploy job (Kamal-side verification unverified) |
| 15 | `REUSE.toml` (one file, no per-file headers) plus `reuse lint` | REUSE: comment headers are "RECOMMENDED", but `REUSE.toml` may cover a directory tree [reuse-spec]. Per-file headers would break AGENTS.md's "no comments in Go files" lint | 30 min | None | `reuse lint` in CI [reuse-tool] |
| 16 | hadolint for Dockerfiles; Dockerfile `FROM` pinned by digest (Renovate updates it) | hadolint wraps ShellCheck for `RUN` [hadolint]. Docker: a digest pin guarantees the same image [docker-bp] | 10 min, once A-10 lands | None | CI |
| 17 | Android: Spotless + ktlint in L4A-01, Android Lint in CI; detekt optional | Google's Now in Android uses Spotless with ktlint 1.4.0 and Android Lint [nia-spotless] [nia-libs]. detekt 2.0 is "still available only as a pre-release" [detekt] | 30 min | Kotlin 2.4 compatibility of detekt 1.x unverified | Gradle check task |
| 18 | release-please (manifest mode: server images, extension, Android) once self-hosters exist | Builds release PRs and changelogs from Conventional Commits; manifest mode is "for monorepos" [release-please] [rp-manifest]. Turn on GitHub **immutable releases**: tags can't move, and a release attestation is generated [gh-immutable] | 1 h | Releases created with `GITHUB_TOKEN` "will not trigger future GitHub actions workflows" [rp-action], so decision 31's `android-v*` release trigger needs a GitHub App token | Release PR |
| 19 | OpenSSF Scorecard action | Checks token permissions, pinning, dangerous workflows, branch protection and more; recommended in GitHub's hardening guide [gh-secure-use] [scorecard-checks] | 15 min | Score noise; whether Scorecard credits `actions.lock` is unverified | Advisory |
| 20 | Issue forms, PR template, `CODE_OF_CONDUCT.md`, `FUNDING.yml` | GitHub supports all of them as community health files [gh-community] [gh-issueforms] | 30 min | None | None |

Not recommended now:
- **CODEOWNERS.** Owners must have write access, and the value comes from "Require review from Code Owners" [gh-codeowners]. With one maintainer, that blocks the maintainer's own PRs.
- **harden-runner.** Its package protections come from StepSecurity's hosted SaaS registry [harden-runner]: a third-party dependency for what Renovate's age gate and bun's `minimumReleaseAge` already do.
- **cosign signing on top of attestations.** GitHub attestations are already Sigstore-signed [attest-bp]. Add cosign only if a consumer verifies with cosign.

## Switch tools? Questions for the owner

Verdicts only, with nothing applied. Decision 18 fixes the kip stack, so every switch would be a **Proposal for the owner** that reopens that decision.

| Tool in use | Credible alternatives | Verdict |
|---|---|---|
| oxlint 1.97 | ESLint + typescript-eslint + eslint-plugin-svelte; Biome | **Stay.** Type-aware linting covers "60 of the 62" typescript-eslint type-aware rules [oxlint-type-aware]. Gap: oxlint doesn't parse Svelte markup (JS plugins list "Custom file formats and parsers (e.g. Svelte, Vue, Angular)" as not supported yet) [oxlint-jsplugins], and type-aware rules aren't covered by semver [oxlint-versioning]. `svelte-check` covers templates. Pin exact versions, which `bunfig.toml` already does |
| oxfmt 0.82 | Prettier + prettier-plugin-svelte; Biome | **Stay, one fix.** `.svelte` goes through a bundled Prettier and "requires the `svelte` package to be installed and the `svelte` option to be enabled" [oxfmt-langs]. `.oxfmtrc.json` doesn't set it, so `.svelte` files won't be formatted once `apps/web` lands |
| golangci-lint 2.16 | staticcheck plus `go vet` alone | **Stay.** The config is already stricter than Grafana's, Gitea's or Caddy's (all v2 with `default: none` plus a list) [grafana-gl] [gitea-gl] [caddy-gl]. Traefik and Gitea also use gofumpt and gci [traefik-gl]. `govet`, `staticcheck` and `errcheck` are in the `standard` set (`golangci-lint help linters`) |
| Turborepo 2.11 | Nx, moon, just, mise tasks | **Stay.** Already wired (`turbo.json`, `--affected` in `bun run ci`). moon describes itself as "for the web ecosystem" [moon]. Nx's own npm packages were maliciously published in Aug 2025 (GHSA-cxm3-wv7p-598c) [nx-ghsa], a reminder that build orchestrators are a supply-chain surface too. `just` and mise tasks have no affected-graph caching (unverified for mise) |
| bun 1.4 | pnpm | **Stay, with a known gap.** bun blocks dependency lifecycle scripts by default (`trustedDependencies`) [bun-lifecycle] and supports `minimumReleaseAge` [bun-bunfig]. Gap: GitHub's dependency graph supports pnpm (transitive) but lists no bun [gh-depgraph], and Dependabot has no bun security updates [dependabot-eco]. OSV-Scanner closes the gap (ranked item 5). Immich chose pnpm [immich-tree] |
| mise | asdf, devbox/Nix, aqua, proto | **Stay, add `mise.lock`** (checksums plus `mise install --locked`) [mise-lock]. Renovate updates `mise.toml` [renovate-mise]; Dependabot can't [dependabot-eco] |
| Kamal 2.12 | Coolify, Dokku, Compose plus a script | **Stay.** Decision 39 chose it for health-checked switches and rollback. Renovate has no Kamal manager (`lib/modules/manager` lists none) [renovate-managers], so image tags in `config/deploy.yml` need a regex custom manager, or deploy by digest from CI |
| smokescreen 1.0.1 | stdlib `net.Dialer.Control` hook in Go; Envoy or Squid with ACLs | **Stay.** The fetcher runs yt-dlp, deno and ffmpeg as subprocesses (architecture "Fetcher image"); an in-process Go dialer hook can't police a subprocess's sockets, but an egress proxy can. Active: v1.0.1, 2026-11-25 (GitHub API) |
| sqlc 1.31 | bob, go-jet, hand-written pgx | **Stay.** Generated code is committed and `gen:check` holds it (architecture). Decision 56 builds the repository layout around `dbgen` |
| Huma v2.41 | ogen, oapi-codegen (spec-first), Fuego (code-first) | **Stay.** Decision 18 replaced oapi-codegen with Huma. Huma v2.41.0 shipped 2026-11-17; Fuego's last release was v0.18.0 in 2025-02 (GitHub API) |
| fx v1.24 | manual constructors; google/wire | **Stay.** google/wire is **archived** (GitHub API, last push 2025-08). fx's last release is v1.24.0 (2025-05): slow but stable. Manual wiring is the only real alternative, and decision 57 already uses one explicit `fx.Provide` list |
| Supabase | Postgres plus Zitadel, Ory or Logto; Neon | **Stay.** Decision 2 (one auth path; self-hosters bring a Supabase project) and decision 3 (Supabase OAuth for MCP) depend on it. Switching rewrites auth, RLS roles and the self-host story |

Stack facts that came up but aren't switch questions:
- `gcr.io/distroless/static-debian12` (architecture, "API/worker image") is no longer listed. The distroless README says other tags "are considered deprecated and are no longer updated", and only `-debian13` images are published [distroless]. **Proposal for the owner:** use `static-debian13:nonroot`, pinned by digest.
- The fetcher's `debian:bookworm-slim` is still supported: Debian 12 LTS runs to 2028-06-30 [debian-12].

## Findings by topic

### 1. Lint and format

- What mature Go projects run: Kubernetes generates three golangci configs, from permissive to hints (`hack/golangci.yaml`) [k8s-gl]. Grafana runs `default: none` plus depguard, errorlint, exhaustive, gosec and revive [grafana-gl]. Traefik runs `default: all` minus an explicit list, with gofumpt and gci [traefik-gl]. Gitea runs depguard, forbidigo, modernize and revive, with gofumpt and gci [gitea-gl]. Caddy enables gosec and modernize, with gofumpt and gci [caddy-gl]. Snipple's `server/.golangci.yaml` covers all of these and more. The remaining Go-side gaps are CI checks, not linters (topic 9).
- JS/TS: oxlint plus oxfmt (topic "Switch tools?"). Only the `svelte` option in `.oxfmtrc.json` needs fixing.
- Kotlin: Spotless runs ktlint and adds licence headers in Now in Android [nia-spotless]. Note that a licence header is a comment, and the AGENTS.md comment ban covers only Go.
- Shell: actionlint runs shellcheck on workflow `run:` blocks [actionlint]. The repo has no `.sh` files today (`git ls-files`).
- Docker: hadolint (DL3006 "Always tag the version of an image explicitly") [hadolint].

### 2. Commits, PRs, DCO and CLA

- Conventional Commits is already the house rule (AGENTS.md). Nothing enforces it.
- PR title check: `amannn/action-semantic-pull-request`. It recommends squash merge with "Default to PR title for squash merge commits" for release automation [semantic-pr].
- `main` takes merge commits, so every commit in a PR lands on `main`. Either lint them all with commitlint (`--from ${{ github.event.pull_request.base.sha }} --to ${{ github.event.pull_request.head.sha }}`) [commitlint-ci], or switch the repo to squash-only and lint the title. **Open question.**
- `pull_request_target` is blocked by default in public repos from 2026-12-02 unless an Actions event policy allows it [gh-prt-block] [gh-policy]. That rules out the CLA-assistant GitHub *Action*, which triggers on `pull_request_target` [cla-action], unless a policy allows it. The hosted CLA Assistant app [cla-assistant] or EasyCLA (Kubernetes) [k8s-cla] avoid this.
- DCO vs CLA in practice:

| Project | Licence | Mechanism | Source |
|---|---|---|---|
| Grafana | AGPL-3.0 | CLA via CLA assistant | [grafana-contrib] |
| Ghost | MIT | CLA in CONTRIBUTING, with a sublicensable grant incl. "binary, proprietary, or commercial licenses" | [ghost-contrib] |
| Caddy | Apache-2.0 | CLA | [caddy-contrib] |
| Kubernetes | Apache-2.0 | CNCF CLA via EasyCLA | [k8s-cla] |
| Gitea | MIT | DCO; opening a PR counts as sign-off | [gitea-contrib] |
| Mastodon, Immich, Plausible, Umami, Supabase, PocketBase | various | none found in CONTRIBUTING | grep of each CONTRIBUTING.md |

- The DCO certifies only that the contributor has the right to submit "under the open source license indicated in the file" [dco]. It grants no relicensing right. Snipple's `CONTRIBUTING.md` says "open an issue and we can talk about a commercial license". Caygnus can dual-license only code it owns or holds a sublicensable grant for, so the commercial offer needs a CLA like Ghost's or Grafana's. Otherwise the offer has to be limited to code Caygnus wrote. **Owner decision.**

### 3. Dependency hygiene

Renovate vs Dependabot for this stack:

| Need | Renovate | Dependabot |
|---|---|---|
| `mise.toml` | Yes (`mise` manager) [renovate-mise] | No ecosystem [dependabot-eco] |
| `bun.lock` | Yes, incl. catalogs [renovate-bun] | Version updates yes, **security updates no** [dependabot-eco] |
| gomod, gradle (`libs.versions.toml`), Dockerfile, Compose, GitHub Actions | Yes [renovate-managers] | Yes [dependabot-eco] |
| `uv.lock` (bench) | Yes (`pep621`) [renovate-managers] | Yes [dependabot-eco] |
| `actions.lock` | Regenerated with `gh actions-lock` [renovate-gha] | Regenerated in the same PR [gh-lock-ga] |
| Release-age wait | `minimumReleaseAge`, adds a pending status check; per-version, not "quiet period" [renovate-opts] | `cooldown`, default 3 days for version updates; semver-specific days only for semver ecosystems [dependabot-opts] |
| Grouping | `group:recommended`, `group:monorepos`, `packageRules` [renovate-presets] | `groups`, `multi-ecosystem-group` [dependabot-opts] |
| Lockfile refresh | `lockFileMaintenance` (off by default; "before 4am on monday" when on) [renovate-opts] | None found |
| Digest pinning | `docker:pinDigests`, `helpers:pinGitHubActionDigests` [renovate-presets] | None found |
| Go tidy after update | `postUpdateOptions: ["gomodTidy"]` [renovate-opts] | Not checked |

Suggested Renovate shape, after Immich's org preset [immich-renovate-org]: extend `config:best-practices`; `minimumReleaseAge: "3 days"` to match `bunfig.toml`; a weekly schedule; groups for `server/**`, `apps/web/**`, `apps/extension/**`, `apps/android/**` and the toolchain (`mise.toml`); `packageRules` with `matchUpdateTypes: ["major"], enabled: false` until the build ends (architecture: "nobody bumps a major version during the build"); `postUpdateOptions: ["gomodTidy"]`.

Scanners:
- **govulncheck** "only surfaces vulnerabilities that actually affect you", based on call paths [go-vuln]. The official action works, though it is labelled experimental [govulncheck-action].
- **OSV-Scanner** reads `bun.lock`, `go.mod`, `uv.lock`, Go binaries and `gradle.lockfile`, but not a bare `libs.versions.toml` [osv-langs]. Reusable PR and scheduled workflows: `google/osv-scanner-action/.github/workflows/osv-scanner-reusable-pr.yml` [osv-action].
- **bun audit** reads `bun.lock` and queries the npm advisory endpoint; `--audit-level`, `--prod`, `--ignore <GHSA>` [bun-audit].
- **dependency-review-action** has `allow-licenses` and `fail-on-severity` and is free on public repos [dep-review], but it relies on the dependency graph, which doesn't list bun [gh-depgraph]. It still covers `go.mod` and Actions.

Licence checks (AGPL-compatible dependency set):
- Compatible inbound licences: MIT, BSD and ISC; Apache-2.0 (Apache: "Apache 2 software can therefore be included in GPLv3 projects") [apache-gpl]; GPLv3 (combination allowed by AGPL section 13) [agpl]. **Not** GPLv2-only (FSF: GPLv3 is not compatible with GPLv2) [gpl-faq]. The FSF licence list page timed out today, so MPL-2.0 and others are **unverified** here.
- Tools: `osv-scanner --licenses=` covers all ecosystems in one place [osv-license]. `go-licenses check --allowed_licenses=` covers Go [go-licenses]. `license-checker` (davglass) has had no push since 2024-01 (GitHub API); the `license-checker-rseidelsohn` fork is active. licensee only detects a project's *own* licence, not dependencies [licensee]. LicenseFinder is archived (GitHub API).

### 4. Supply chain and CI security

- **Action pinning:** GitHub recommends full-length SHAs [gh-secure-use] and now prefers lockfiles, which pin transitive actions and record repo identity (`owner_id`, `repo_id`) [gh-lockfile]. Policies: "Require lockfile" and "Require actions to be pinned to a full-length commit SHA" [gh-policy]. Scorecard also treats tags backed by immutable releases as pinned [scorecard-checks]. Evidence of need: trivy-action's tags were rewritten 2026-03-19, with a ~12 h exposure window [trivy-ghsa].
- **Permissions:** set read-only by default and raise per job [gh-secure-use]. Immich's pattern is `permissions: {}`, then `contents: read` per job [immich-openapi].
- **zizmor** audits include `dangerous-triggers`, `template-injection`, `cache-poisoning`, `excessive-permissions`, `unpinned-uses`, `unpinned-images`, `secrets-inherit`, `known-vulnerable-actions` and `dependabot-cooldown` [zizmor-audits].
- **actionlint:** syntax, expression types, shellcheck and pyflakes [actionlint].
- **harden-runner:** egress audit or block, and a SaaS "Secure Registry" with a package cooldown [harden-runner]. Backstage runs it in audit mode [backstage-oas]. Optional.
- **Scorecard checks:** Binary-Artifacts, Branch-Protection, CI-Tests, CII-Best-Practices, Code-Review, Contributors, Dangerous-Workflow, Dependency-Update-Tool, Fuzzing, License, Maintained, Packaging, Pinned-Dependencies, SAST, SBOM, Security-Policy, Signed-Releases, Token-Permissions, Vulnerabilities, Webhooks [scorecard-checks].
- **SAST:** CodeQL default setup is free on public repos and covers Go, JS/TS, Kotlin and GitHub Actions workflows [codeql]. It feeds Scorecard's SAST check. Cheap to turn on; not ranked because golangci `gosec` already covers Go.
- **SBOM and provenance:** BuildKit `--sbom=true` and `--provenance=mode=max` [docker-attest]. `build-push-action` takes `sbom` and `provenance` inputs [build-push]. `actions/attest` handles provenance and SBOM (SPDX or CycloneDX) [actions-attest]. GitHub attestations meet SLSA Build L2, or L3 via reusable workflows [gh-attest]. SLSA defines L2 as a hosted build platform with signed provenance, and L3 as a hardened build platform [slsa].
- **cosign keyless:** Fulcio issues short-lived certificates tied to an OIDC identity, and Rekor logs each signature [cosign].
- **Secrets:** GitHub secret scanning is free on public repos [gh-secret-scan], and push protection is on by default for users [gh-pushprot]. gitleaks-action needs a licence key for org-owned repos [gitleaks-action]. trufflehog verifies live credentials with `--results=verified` and emits SARIF [trufflehog]. `.env` holds a live bot token (AGENTS.md), so turn on repo-level push protection before the repo goes to an org.

### 5. Release and changelog

| Tool | Fits | Notes |
|---|---|---|
| release-please | **Yes**: Go and Node strategies, manifest monorepo | Release PR from Conventional Commits; labels `autorelease: pending/tagged` [release-please]. Manifest config for several components [rp-manifest]. Needs `contents: write` and `pull-requests: write`; tags made with `GITHUB_TOKEN` trigger no workflows [rp-action] |
| goreleaser | Partly | For Go binaries and archives. Snipple ships images via Kamal, so it adds little unless the `snipple` CLI binary ships to self-hosters (not checked further) |
| changesets | No | "versioning and changelogs with a focus on monorepos" of packages [changesets]; needs a changeset file in every PR. No published npm packages here |
| git-cliff | Alternative | Changelog only, from Conventional Commits [git-cliff]; no release PR or version bump |

Also turn on **immutable releases** (locked tags and assets, plus a release attestation) [gh-immutable]. The trivy-action tag protected by an immutable release was the one tag the attacker could not move (per Aqua, secondary reporting, so **unverified** from a primary source).

### 6. OpenAPI breaking-change detection

| Tool | State | Real CI use |
|---|---|---|
| oasdiff (CLI and action) | Active; OpenAPI 3.1 GA since v1.15.0 [oasdiff-31]; `breaking`, `changelog`, ignore files, version-bump enforcement [oasdiff-readme] | Immich: `oasdiff-action/breaking` and `validate`, SHA-pinned, `fail-on: ERR`, `review: false`, base taken from `main` over raw URL [immich-openapi]. Backstage: the CLI via its repo tools, with harden-runner [backstage-oas]. Infisical: the CLI pinned to `v1.26.0` [infisical-oas]. Unleash: generates the stable and PR specs from a running server, then diffs them [unleash-oas]. Also ansible/awx, lakeFS, navidrome, cloud_controller_ng (GitHub code search) |
| pb33f openapi-changes | Active; terminal, JSON, Markdown and offline HTML reports [openapi-changes] | Not checked |
| Optic | **Archived** (GitHub API) | Don't adopt |
| buf breaking | Protobuf only [buf] | The *model* to copy: compare against `main`, fail on break, use categories |

Fit for Snipple: the spec is committed (`api/openapi.yaml`, `openapi: 3.1.0`) and `gen:check` proves it matches the code. So a diff of the committed file against `origin/main` is enough, with no server start (unlike Unleash). Security: use action 0.0.51 or later (CVE-2026-53507) and `review: false` [cve-53507] [oasdiff-action]. The same check can guard `api/schemas/saved-post.v1.json`, which decision 34 and the "Platform-neutral data layer" section say only gains optional fields within v1. oasdiff checks OpenAPI, not standalone JSON Schema, so that file needs another tool (**unverified** which).

### 7. Repo hygiene files

| File | Purpose (source) | Snipple today | Advice |
|---|---|---|---|
| `SECURITY.md` | How to report vulnerabilities [gh-community] | Missing | Add; enable private vulnerability reporting |
| `CODEOWNERS` | Auto-review; needs write access [gh-codeowners] | Missing | Skip while there's one maintainer |
| Issue forms (`.github/ISSUE_TEMPLATE/*.yml`) | Typed fields, validations [gh-issueforms] | Missing | Bug and "app I save from" forms (CONTRIBUTING invites both) |
| PR template | Standardise PR bodies [gh-community] | Missing | Mirror AGENTS.md's "what ran, what passed, what was not covered" |
| `CODE_OF_CONDUCT.md` | Community health file [gh-community] | Missing | Add |
| `FUNDING.yml` | Sponsor button [gh-community] | Missing | Optional |
| `.editorconfig` | oxfmt reads the nearest one [oxfmt-config]; ktlint reads it [ktlint] | Missing | Add (Go tabs, 2-space YAML, LF) |
| `.gitattributes` | `linguist-generated`, `eol=lf` [linguist] | Missing | Add, like Immich [immich-gitattr] |

These files can also live in an org-wide `.github` repo once the project moves to the `caygnus` org [gh-community].

### 8. AGPL-3.0 obligations

- **Section 13** applies "if you modify the Program": the modified version "must prominently offer all users interacting with it remotely through a computer network ... an opportunity to receive the Corresponding Source" [agpl]. The FSF says this covers programs "expressly designed to accept user requests and send responses over a network" [gpl-faq]. That includes the API, the web app, the MCP endpoint and the Telegram bot. Corresponding Source includes the libraries it depends on [gpl-faq].
- **Who is bound:** the FSF says the developer "is not bound by it" for its own code [gpl-faq]. Caygnus's hosted copy is safe while Caygnus owns all the code. Once others' AGPL contributions are merged without a CLA, Caygnus is a licensee for that code and section 13 applies to hosted Snipple. Self-hosters who modify Snipple are bound either way.
- **What a well-run AGPL project does:** Mastodon makes the source URL configurable (`SOURCE_BASE_URL`, `GITHUB_REPOSITORY`, `SOURCE_TAG` → `/tree/<tag>`) [mastodon-version] [mastodon-config]. It exposes `source_url` in the instance API, described as the source "per the AGPL license requirements" [mastodon-instance], and shows a "Source Code" footer link [mastodon-footer]. For Snipple, that means a `source_url` in `GET /v1/config` (decision 30's endpoint), a link in the web footer and Android About, a line in the Telegram `/help`, and the URL in the MCP server info (unverified where MCP clients show it). The default is the running image's tag, so self-hosters running a fork only change one env var. **Proposal for the owner** (contract change).
- **Headers:** REUSE wants SPDX info per file via headers, or via `REUSE.toml` covering paths, with `LICENSES/` holding the texts. `reuse lint` checks it [reuse-spec] [reuse-tool]. Use `REUSE.toml` because of the Go no-comments rule. Generated files and docs can get their own entries (docs could be CC-BY-4.0; owner decision).
- **Third-party compatibility:** see topic 3. The Go server's dependencies (MIT, Apache-2.0, BSD) are fine in principle; CI should prove it (ranked item 6).
- **Android / Google Play:** distributing the APK is "conveying object code", so the source must be available. The public repo and the tag `android-v*` satisfy that (interpretation; FSF FAQ not checked on Play specifically). For **F-Droid**, proprietary libraries such as Google Play Services or analytics are "strictly forbidden" unless a FLOSS build flavour exists [fdroid]. Snipple's Android app uses Firebase Messaging and PostHog (architecture), so F-Droid would need a flavour without FCM. Immich ships an F-Droid workflow (`fdroid.yml`) [immich-tree].
- **Extensions:** the Chrome Web Store allows minification but forbids obfuscation, including of fetched code [cws-readability]. Firefox AMO requires source for bundled or minified code, plus build steps that produce an identical build ("There must be no differences") [amo-source]. `wxt zip -b firefox` builds the sources zip. WXT suggests `zip.includeSources` for `.env` files [wxt-publish]. **Never do that in Snipple:** `.env` holds live secrets (AGENTS.md). Pass only public build-time values (the Supabase anon key, the API URL) through the build env.

### 9. Strictness by language

- **Go:** `go vet` already runs via golangci's `govet` (standard set). Add `go mod tidy -diff` [go-mod-ref]. A-11 already plans the race detector (`go test -race ./...` on `main`); its cost is "memory usage may increase by 5-10x and execution time by 2-20x" [race], so main-only is sensible. Don't commit `go.work`: Go calls committing it "generally inadvisable" [go-mod-ref]. gofumpt is already on.
- **Kotlin:** ktlint via Spotless (Now in Android) [nia-spotless]. detekt 1.x is stable and 2.0 still alpha [detekt]. Android Lint ships with AGP [nia-libs].
- **Docker:** hadolint [hadolint]; base images pinned by digest [docker-bp]; distroless debian13 (see the stack facts above) [distroless]. trivy or grype for image CVE scans: both active. After March 2026, consume trivy only by digest or SHA (malicious Docker Hub images v0.69.5 and v0.69.6) [trivy-ghsa]. OSV-Scanner can also scan Go binaries in images [osv-langs], which may be enough for a distroless static image.
- **Shell:** shellcheck via actionlint now, and via hadolint once Dockerfiles exist [actionlint] [hadolint].

### 10. Toolchain and monorepo

Covered in "Switch tools?". The one addition is `mise.lock` with `mise install --locked` in CI [mise-lock]. Immich runs mise in CI with `MISE_ENV: ci` and commits `mise.lock` [immich-openapi] [immich-tree].

## Open questions

1. Merge commits or squash-only on `main`? That decides commitlint over ranges or a title-only check, and how release-please reads history.
2. CLA (Grafana- or Ghost-style), or DCO plus dropping the commercial-licence line from `CONTRIBUTING.md`?
3. Add `source_url` to `GET /v1/config`, plus the UI links, before the A-14 contract freeze?
4. Workflow lockfile (`actions.lock`) or inline SHA pins? Scorecard's handling of lockfiles is unverified, and zizmor's is experimental.
5. Licence allowlist: which SPDX ids? Is MPL-2.0 acceptable (FSF compatibility unverified today)? And which licence covers `docs/` and `docs/brand/` assets?
6. Release cadence: when do self-hosters get tagged images, and does Android release on its own `android-v*` tags (decision 31) or through release-please components?
7. F-Droid at all? If yes, it needs an FCM-free and PostHog-free flavour.
8. distroless `static-debian12` → `static-debian13`, which reopens the decision 16 tools table.
9. When the repo moves to the `caygnus` org: gitleaks licence, org-level `.github` repo, org rulesets for "Require lockfile" and the `pull_request_target` policy.

## Sources

Fetched 2026-12-13. Raw-file URLs point to each repo's default branch.

- [agpl] GNU AGPL v3 text: https://www.gnu.org/licenses/agpl-3.0.txt
- [gpl-faq] FSF GPL FAQ (`#DeveloperViolate`, `#AGPLv3InteractingRemotely`, `#AGPLv3CorrespondingSource`, `#v2v3Compatibility`): https://www.gnu.org/licenses/gpl-faq.html
- [apache-gpl] Apache, GPL compatibility: https://www.apache.org/licenses/GPL-compatibility.html
- [dco] Developer Certificate of Origin 1.1: https://developercertificate.org/
- [reuse-spec] REUSE spec 3.3: https://reuse.software/spec-3.3/
- [reuse-tool] fsfe/reuse-tool README: https://github.com/fsfe/reuse-tool
- [mastodon-version] mastodon `lib/mastodon/version.rb`: https://github.com/mastodon/mastodon/blob/main/lib/mastodon/version.rb
- [mastodon-config] mastodon `config/mastodon.yml`: https://github.com/mastodon/mastodon/blob/main/config/mastodon.yml
- [mastodon-instance] Mastodon docs, Instance entity `source_url`: https://github.com/mastodon/documentation/blob/main/content/en/entities/Instance.md
- [mastodon-footer] mastodon `app/javascript/mastodon/features/navigation_panel/footer_links.tsx`: https://github.com/mastodon/mastodon/blob/main/app/javascript/mastodon/features/navigation_panel/footer_links.tsx
- [fdroid] F-Droid inclusion policy: https://f-droid.org/docs/Inclusion_Policy/
- [cws-readability] Chrome Web Store code readability: https://developer.chrome.com/docs/webstore/program-policies/code-readability
- [amo-source] Firefox source code submission: https://extensionworkshop.com/documentation/publish/source-code-submission/
- [wxt-publish] WXT publishing: https://wxt.dev/guide/essentials/publishing.html
- [gh-secure-use] GitHub, secure use reference for Actions: https://docs.github.com/en/actions/reference/security/secure-use
- [gh-lockfile] GitHub, workflow dependency lockfiles: https://docs.github.com/en/actions/concepts/security/workflow-dependency-lockfiles
- [gh-lock-ga] GitHub changelog 2026-10-28, lockfiles GA: https://github.blog/changelog/2026-10-28-github-actions-workflow-lockfiles-are-generally-available/
- [gh-policy] GitHub, control workflow execution (Require lockfile, SHA pinning, event rules): https://docs.github.com/en/actions/how-tos/administer/control-workflow-execution
- [gh-prt-block] GitHub changelog 2026-11-02, `pull_request_target` blocked by default from Dec 2: https://github.blog/changelog/2026-11-02-pull_request_target-blocked-by-default-december-2/
- [gh-attest] GitHub, artifact attestations for provenance: https://docs.github.com/en/actions/security-for-github-actions/using-artifact-attestations/using-artifact-attestations-to-establish-provenance-for-builds
- [gh-immutable] GitHub, immutable releases: https://docs.github.com/en/code-security/supply-chain-security/understanding-your-software-supply-chain/immutable-releases
- [gh-secret-scan] GitHub, about secret scanning: https://docs.github.com/en/code-security/secret-scanning/introduction/about-secret-scanning
- [gh-pushprot] GitHub, about push protection: https://docs.github.com/en/code-security/secret-scanning/introduction/about-push-protection
- [gh-community] GitHub, default community health files: https://docs.github.com/en/communities/setting-up-your-project-for-healthy-contributions/creating-a-default-community-health-file
- [gh-codeowners] GitHub, about code owners: https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/customizing-your-repository/about-code-owners
- [gh-issueforms] GitHub, issue forms syntax: https://docs.github.com/en/communities/using-templates-to-encourage-useful-issues-and-pull-requests/syntax-for-issue-forms
- [gh-depgraph] GitHub, dependency graph supported ecosystems: https://docs.github.com/en/code-security/supply-chain-security/understanding-your-software-supply-chain/dependency-graph-supported-package-ecosystems
- [dependabot-eco] GitHub, Dependabot supported ecosystems: https://docs.github.com/en/code-security/dependabot/ecosystems-supported-by-dependabot/supported-ecosystems-and-repositories
- [dependabot-opts] GitHub, Dependabot options reference (groups, cooldown): https://docs.github.com/en/code-security/dependabot/working-with-dependabot/dependabot-options-reference
- [dep-review] actions/dependency-review-action README: https://github.com/actions/dependency-review-action
- [codeql] GitHub, about code scanning with CodeQL: https://docs.github.com/en/code-security/code-scanning/introduction-to-code-scanning/about-code-scanning-with-codeql
- [linguist] github-linguist `docs/overrides.md`: https://github.com/github-linguist/linguist/blob/main/docs/overrides.md
- [renovate-opts] Renovate configuration options (`minimumReleaseAge`, `lockFileMaintenance`, `gomodTidy`): https://github.com/renovatebot/renovate/blob/main/docs/usage/configuration-options.md
- [renovate-mra] Renovate, minimum release age: https://github.com/renovatebot/renovate/blob/main/docs/usage/key-concepts/minimum-release-age.md
- [renovate-presets] Renovate config presets: https://docs.renovatebot.com/presets-config/
- [renovate-managers] Renovate manager list: https://github.com/renovatebot/renovate/tree/main/lib/modules/manager
- [renovate-mise] Renovate mise manager: https://github.com/renovatebot/renovate/blob/main/lib/modules/manager/mise/readme.md
- [renovate-bun] Renovate bun manager: https://github.com/renovatebot/renovate/blob/main/lib/modules/manager/bun/readme.md
- [renovate-gha] Renovate github-actions manager (`actions.lock`): https://github.com/renovatebot/renovate/blob/main/lib/modules/manager/github-actions/readme.md
- [go-vuln] Go vulnerability management: https://go.dev/doc/security/vuln/
- [govulncheck-action] golang/govulncheck-action README: https://github.com/golang/govulncheck-action
- [osv-langs] OSV-Scanner supported lockfiles: https://github.com/google/osv-scanner/blob/main/docs/supported_languages_and_lockfiles.md
- [osv-license] OSV-Scanner licence scanning: https://github.com/google/osv-scanner/blob/main/docs/license-scanning.md
- [osv-action] OSV-Scanner GitHub Action: https://github.com/google/osv-scanner/blob/main/docs/github-action.md
- [bun-audit] Bun `bun audit`: https://github.com/oven-sh/bun/blob/main/docs/pm/cli/audit.mdx
- [bun-lifecycle] Bun lifecycle scripts: https://github.com/oven-sh/bun/blob/main/docs/pm/lifecycle.mdx
- [bun-bunfig] Bun `bunfig.toml` (`install.minimumReleaseAge`): https://github.com/oven-sh/bun/blob/main/docs/runtime/bunfig.mdx
- [go-licenses] google/go-licenses README: https://github.com/google/go-licenses
- [licensee] licensee README: https://github.com/licensee/licensee
- [zizmor-audits] zizmor audits: https://github.com/zizmorcore/zizmor/blob/main/docs/audits.md
- [zizmor-usage] zizmor usage (lockfiles, online mode): https://github.com/zizmorcore/zizmor/blob/main/docs/usage.md
- [actionlint] rhysd/actionlint README: https://github.com/rhysd/actionlint
- [harden-runner] step-security/harden-runner README: https://github.com/step-security/harden-runner
- [scorecard-checks] OpenSSF Scorecard checks: https://github.com/ossf/scorecard/blob/main/docs/checks.md
- [trivy-ghsa] Trivy advisory GHSA-69fq-xp46-6x23: https://github.com/aquasecurity/trivy/security/advisories/GHSA-69fq-xp46-6x23
- [nx-ghsa] Nx advisory GHSA-cxm3-wv7p-598c: https://github.com/nrwl/nx/security/advisories/GHSA-cxm3-wv7p-598c
- [attest-bp] actions/attest-build-provenance README: https://github.com/actions/attest-build-provenance
- [actions-attest] actions/attest README: https://github.com/actions/attest
- [docker-attest] Docker build attestations: https://docs.docker.com/build/metadata/attestations/
- [docker-sbom] Docker SBOM attestations: https://docs.docker.com/build/metadata/attestations/sbom/
- [build-push] docker/build-push-action README: https://github.com/docker/build-push-action
- [docker-bp] Docker build best practices, pin base image versions: https://docs.docker.com/build/building/best-practices/#pin-base-image-versions
- [slsa] SLSA v1.1 levels: https://slsa.dev/spec/v1.1/levels
- [cosign] Sigstore, keyless signing overview: https://docs.sigstore.dev/cosign/signing/overview/
- [gitleaks-action] gitleaks/gitleaks-action README: https://github.com/gitleaks/gitleaks-action
- [trufflehog] trufflesecurity/trufflehog README: https://github.com/trufflesecurity/trufflehog
- [semantic-pr] amannn/action-semantic-pull-request README: https://github.com/amannn/action-semantic-pull-request
- [commitlint-ci] commitlint CI setup: https://github.com/conventional-changelog/commitlint/blob/master/docs/guides/ci-setup.md
- [cla-action] cla-assistant/github-action README: https://github.com/cla-assistant/github-action
- [cla-assistant] CLA Assistant: https://github.com/cla-assistant/cla-assistant
- [release-please] googleapis/release-please README: https://github.com/googleapis/release-please
- [rp-manifest] release-please manifest releaser: https://github.com/googleapis/release-please/blob/main/docs/manifest-releaser.md
- [rp-action] googleapis/release-please-action README: https://github.com/googleapis/release-please-action
- [changesets] changesets README: https://github.com/changesets/changesets
- [git-cliff] orhun/git-cliff README: https://github.com/orhun/git-cliff
- [oasdiff-readme] oasdiff docs: https://github.com/oasdiff/oasdiff/blob/main/docs/README.md
- [oasdiff-31] oasdiff OpenAPI 3.1: https://github.com/oasdiff/oasdiff/blob/main/docs/OPENAPI-31.md
- [oasdiff-action] oasdiff/oasdiff-action README: https://github.com/oasdiff/oasdiff-action
- [cve-53507] CVE-2026-53507 (CVE list record): https://github.com/CVEProject/cvelistV5/blob/main/cves/2026/53xxx/CVE-2026-53507.json
- [openapi-changes] pb33f/openapi-changes README: https://github.com/pb33f/openapi-changes
- [buf] buf breaking-change detection: https://buf.build/docs/breaking/
- [immich-openapi] immich `.github/workflows/check-openapi.yml`: https://github.com/immich-app/immich/blob/main/.github/workflows/check-openapi.yml
- [immich-zizmor] immich `.github/workflows/org-zizmor.yml` and `immich-app/devtools/.github/workflows/shared-zizmor.yml`: https://github.com/immich-app/immich/blob/main/.github/workflows/org-zizmor.yml
- [immich-cc] immich `.github/workflows/org-pr-require-conventional-commit.yml`: https://github.com/immich-app/immich/blob/main/.github/workflows/org-pr-require-conventional-commit.yml
- [immich-renovate] immich `renovate.json`: https://github.com/immich-app/immich/blob/main/renovate.json
- [immich-renovate-org] immich-app/.github `renovate-config.json`: https://github.com/immich-app/.github/blob/main/renovate-config.json
- [immich-gitattr] immich `.gitattributes`: https://github.com/immich-app/immich/blob/main/.gitattributes
- [immich-tree] immich repo root (`mise.lock`, `pnpm-lock.yaml`, `CODEOWNERS`) and `.github/workflows/` (`fdroid.yml`): https://github.com/immich-app/immich
- [backstage-oas] backstage `.github/workflows/api-breaking-changes.yml`: https://github.com/backstage/backstage/blob/master/.github/workflows/api-breaking-changes.yml
- [infisical-oas] Infisical `.github/workflows/check-api-for-breaking-changes.yml`: https://github.com/Infisical/infisical/blob/main/.github/workflows/check-api-for-breaking-changes.yml
- [unleash-oas] Unleash `.github/workflows/openapi-diff.yaml`: https://github.com/Unleash/unleash/blob/main/.github/workflows/openapi-diff.yaml
- [grafana-contrib] grafana `CONTRIBUTING.md`: https://github.com/grafana/grafana/blob/main/CONTRIBUTING.md
- [ghost-contrib] Ghost `.github/CONTRIBUTING.md`: https://github.com/TryGhost/Ghost/blob/main/.github/CONTRIBUTING.md
- [caddy-contrib] caddy `.github/CONTRIBUTING.md`: https://github.com/caddyserver/caddy/blob/master/.github/CONTRIBUTING.md
- [k8s-cla] kubernetes/community `CLA.md`: https://github.com/kubernetes/community/blob/master/CLA.md
- [gitea-contrib] gitea `CONTRIBUTING.md` (DCO section): https://github.com/go-gitea/gitea/blob/main/CONTRIBUTING.md
- [k8s-gl] kubernetes `hack/golangci.yaml`: https://github.com/kubernetes/kubernetes/blob/master/hack/golangci.yaml
- [grafana-gl] grafana `.golangci.yml`: https://github.com/grafana/grafana/blob/main/.golangci.yml
- [traefik-gl] traefik `.golangci.yml`: https://github.com/traefik/traefik/blob/master/.golangci.yml
- [gitea-gl] gitea `.golangci.yml`: https://github.com/go-gitea/gitea/blob/main/.golangci.yml
- [caddy-gl] caddy `.golangci.yml`: https://github.com/caddyserver/caddy/blob/master/.golangci.yml
- [go-mod-ref] Go modules reference (`go.work`, `go mod tidy -diff`): https://go.dev/ref/mod
- [race] Go race detector: https://go.dev/doc/articles/race_detector
- [mise-lock] mise lockfile docs: https://github.com/jdx/mise/blob/main/docs/dev-tools/mise-lock.md
- [moon] moonrepo/moon README: https://github.com/moonrepo/moon
- [oxlint-type-aware] oxc website, type-aware linting: https://github.com/oxc-project/website/blob/main/src/docs/guide/usage/linter/type-aware.md
- [oxlint-jsplugins] oxc website, JS plugins: https://github.com/oxc-project/website/blob/main/src/docs/guide/usage/linter/js-plugins.md
- [oxlint-versioning] oxc website, linter versioning: https://github.com/oxc-project/website/blob/main/src/docs/guide/usage/linter/versioning.md
- [oxfmt-langs] oxc website, oxfmt language support: https://github.com/oxc-project/website/blob/main/src/docs/guide/usage/formatter/language-support.md
- [oxfmt-config] oxc website, oxfmt config (`.editorconfig`): https://github.com/oxc-project/website/blob/main/src/docs/guide/usage/formatter/config.md
- [nia-spotless] Now in Android `build-logic/.../Spotless.kt`: https://github.com/android/nowinandroid/blob/main/build-logic/convention/src/main/kotlin/com/google/samples/apps/nowinandroid/Spotless.kt
- [nia-libs] Now in Android `gradle/libs.versions.toml`: https://github.com/android/nowinandroid/blob/main/gradle/libs.versions.toml
- [detekt] detekt README: https://github.com/detekt/detekt
- [ktlint] ktlint README: https://github.com/ktlint/ktlint
- [hadolint] hadolint README: https://github.com/hadolint/hadolint
- [distroless] distroless README and `SUPPORT_POLICY.md`: https://github.com/GoogleContainerTools/distroless
- [debian-12] Debian 12 release page (LTS to 2028-06-30): https://www.debian.org/releases/bookworm/
- GitHub REST API (`gh api repos/<owner>/<repo>` and `/releases/latest`) for archived status, last push and latest release dates: google/wire (archived), opticdev/optic (archived), pivotal/LicenseFinder (archived), uber-go/fx v1.24.0 (2025-05-13), danielgtaylor/huma v2.41.0 (2026-11-17), stripe/smokescreen v1.0.1 (2026-11-25), go-fuego/fuego v0.18.0 (2025-02-05), davglass/license-checker (last push 2024-01-29).
- GitHub code search `oasdiff path:.github/workflows` for the list of projects running oasdiff in CI.
