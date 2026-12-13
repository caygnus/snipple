# A-01: Toolchain and repo skeleton Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Toolchain and repo skeleton

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/phase-a-foundation.md](../../plans/phase-a-foundation.md) ("Global Constraints" apply to this ticket).

---

### A-01: Toolchain and repo skeleton

Depends on: nothing · Blocks: A-02, A-03, A-08, A-14 · Parallel with: A-12, A-13 · Size: 45 min

Copy kip's toolchain files and adapt names; don't invent new conventions.

**Files:**
- Create: `mise.toml` (copy `/Users/omkar/src-code/kip/mise.toml`: `[settings] idiomatic_version_file_enable_tools = ["bun"]`; `[tools]` `node = "24"`, `go = "1.27.5"`, `golangci-lint = "2.16.0"`, `infisical = "0.43.138"`, plus `supabase = "3.6.0"` (mise registry `aqua:supabase/cli`) and `java = "temurin-21"` (a JDK for Gradle) unless Runable v3's Android build says otherwise), root `package.json` (`"packageManager": "bun@1.4.2"` (kip's pin); workspaces `apps/*`, `packages/*`, `server` (globs as kip, so a missing `apps/extension` is fine); devDependencies `turbo`, `oxlint`, `oxlint-tsgolint`, `oxfmt`, `typescript`; scripts below), `bunfig.toml`, `turbo.json` (tasks `build`, `check-types`, `test`, `dev`, `gen`, and `"@snipple/api-client#gen": {"dependsOn": ["server#gen"]}` so the TS client is generated after `api/openapi.yaml`), `.oxlintrc.json` and `.oxfmtrc` (from kip, Svelte/Drizzle/Hono plugins removed), `server/go.mod` (module `github.com/omkar273/snipple/server`; `tool` directive for `github.com/sqlc-dev/sqlc/cmd/sqlc`), `server/package.json` (name `server`; scripts `dev`, `check-types` = `go mod tidy -diff && golangci-lint run`, `test` = `go test ./...`, `gen` = `go run ./cmd/snipple openapi`; `gen` fails until A-03 adds the `openapi` mode and A-05 prepends `go tool sqlc generate && `, and nothing runs it before A-03), `server/turbo.json` (inputs as kip's `backend/turbo.json`), `server/.golangci.yaml` (copy of kip's `backend/.golangci.yaml`, plus `depguard` rules: files under `pkg/**` may not import `github.com/omkar273/snipple/server/internal`; `pkg/<x>/...` may not import another block `pkg/<y>/...` (packages inside one block, such as `pkg/notifications/fcm` → `pkg/notifications` or `pkg/sources/youtube` → `pkg/sources`, are fine), except `pkg/mcpgw` → `pkg/authjwt`; a test file `server/pkg/depguard_test.go` is not needed, CI's lint is the check), `server/cmd/snipple/main.go` (prints usage), `supabase/config.toml` (from `supabase init`), `supabase/signing_keys.json` (from `supabase gen signing-key --algorithm ES256`; local dev key only, committed) with `[auth] signing_keys_path = "./signing_keys.json"`, `packages/ui` (package name `@snipple/ui`; skeleton copied from kip's `packages/ui`: Tailwind 4 styles, `class-variance-authority`, `bits-ui`, an empty `index.ts`; owned by Lane 4b after A-14, consumed by Lane 5), `.gitignore` additions (`node_modules/`, `.turbo/`, `apps/web/build/`, `apps/extension/.output/`, `apps/android/build/`, `apps/android/app/build/`, `apps/android/local.properties`, `deploy/.env`, `.wxt/`, `.svelte-kit/`).
- Create the two placeholder workspaces (their lanes replace them; `apps/extension` is created by L5-01):
  - `apps/web/package.json`: `{"name": "web", "private": true, "scripts": {"build": "mkdir -p build && printf '<!doctype html><meta charset=utf-8><title>Snipple</title>' > build/index.html"}}`. The server image (A-10) builds it in Phase A; L4B-02 replaces the file with the SvelteKit app.
  - `apps/android/package.json`: `{"name": "android", "private": true}` (no scripts, so turbo skips it and `--filter='!android'` resolves); L4A-01 replaces it with the Gradle scripts.
- Do not move the Python code yet (C-07 moves it once the benchmark runner no longer imports it).

**Root scripts (exact names; CI and lanes call them):** `gen` (`turbo run gen`: sqlc, `snipple openapi`, then openapi-typescript in `packages/api-client`), `gen:check` (`bun run gen && git diff --exit-code`), `lint` (`oxlint … --max-warnings 0 . && turbo run check-types --filter='!android'`; push CI never runs Gradle, decision 31), `format` / `format:check` (`oxfmt`), `test` (`turbo run test`), `ci` (`bun run format:check && bun run lint && bun run gen:check && TURBO_SCM_BASE=origin/main turbo run check-types test --affected --filter='!android'`), `db:reset` (`supabase db reset && bun run --cwd server migrate:local`), `up` (A-10).

- [ ] **Step 1:** Create the files above; `cd server && go mod tidy`.
- [ ] **Step 2:** `mise install && bun install`; `bun run --cwd apps/web build` writes `apps/web/build/index.html`.
- [ ] **Step 3:** `supabase start`; `curl -s http://127.0.0.1:54321/auth/v1/.well-known/jwks.json` returns an ES256 key.

**Done when:** `mise install && bun install && turbo run check-types` passes (roadmap) and the JWKS curl shows `"alg":"ES256"`.
