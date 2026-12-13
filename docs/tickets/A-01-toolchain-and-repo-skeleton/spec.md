---
id: A-01
title: "Toolchain and repo skeleton"
lane: phase-a-foundation
size_h: 0.75
waits_for: []
blocks: [A-02, A-03, A-08, A-14]
features: []
---

# A-01: Toolchain and repo skeleton

## Why

The team gets one pinned toolchain and one repo layout, copied from kip, so every person and lane builds, lints and tests the same way from hour 0. Every other ticket starts from this.

## What it must do

- Copy kip's toolchain files and change names only. No new conventions.
- `mise.toml` pins `node = "24"`, `go = "1.27.5"`, `golangci-lint = "2.16.0"`, `infisical = "0.43.138"`, `supabase = "3.6.0"`, `java = "temurin-21"`; bun comes from `packageManager` (`bun@1.4.2`, kip's pin), as in kip.
- Root `package.json` with workspaces `apps/*`, `packages/*`, `server` (globs, as kip), and the root scripts with these exact names: `gen`, `gen:check`, `lint`, `format`, `format:check`, `test`, `ci`, `db:reset`, `up`.
- Two placeholder workspaces so Phase A builds and filters resolve before the client lanes start: `apps/web/package.json` (name `web`, one script `build` that writes `build/index.html`, so the server image builds in Phase A; L4B-02 replaces it) and `apps/android/package.json` (`{"name": "android", "private": true}`, no scripts, so `--filter='!android'` names a real package; L4A-01 replaces it).
- `lint` and `ci` run turbo with `--filter='!android'`: push CI never runs Gradle.
- `turbo.json` with tasks `build`, `check-types`, `test`, `dev`, `gen`; oxlint and oxfmt config from kip without the Svelte/Drizzle/Hono plugins.
- `server/go.mod` with module `github.com/omkar273/snipple/server` and sqlc as a `tool`; `server/package.json` (name `server`) scripts `dev`, `check-types`, `test`, `gen`. `gen` is not expected to pass until A-03 adds the `openapi` mode (A-05 adds sqlc to it).
- `server/.golangci.yaml` with `depguard`: `pkg/**` may not import `internal`; one block may not import another, except `pkg/mcpgw` → `pkg/authjwt`.
- `server/cmd/snipple/main.go` that prints usage.
- `supabase init`, plus a committed local-only ES256 signing key in `supabase/signing_keys.json`.
- `packages/ui` skeleton (`@snipple/ui`) copied from kip.
- `.gitignore` additions from the plan.
- Leave the Python code where it is.

## Gives

- The root scripts above (CI and every lane call them by name).
- `server/go.mod`, `server/package.json`, `server/.golangci.yaml` (depguard rules), `turbo.json`, `mise.toml`.
- `server/cmd/snipple/main.go` (usage only).
- `supabase/config.toml` and the local ES256 key in `supabase/signing_keys.json`.
- `packages/ui` (`@snipple/ui`), owned by Lane 4b after A-14.
- The placeholder `apps/web` (replaced by L4B-02) and `apps/android/package.json` (replaced by L4A-01).

## Uses

- Nothing from other tickets. Source files come from kip (`/Users/omkar/src-code/kip`).

## Out of scope

- The real `main.go` (config, logger, modes): A-02 and A-07.
- What `up` runs: A-10. What `migrate:local` runs: A-04.
- The CI workflow: A-11.
- The real `apps/web`, `apps/extension`, `apps/android`: L4B-02, L5-01, L4A-01.
- Moving the Python code: C-07.

## Done when

`mise install && bun install && turbo run check-types` passes (roadmap) and the JWKS curl shows `"alg":"ES256"`.

## Read first

- Lane overview: [docs/plans/phase-a-foundation.md](../../plans/phase-a-foundation.md)
- Plan: [plan.md](plan.md)
- Architecture: [docs/architecture.md](../../architecture.md) sections "Repository layout", "Monorepo and tooling", "Blocks and layers"; decisions 16, 18, 31, 33, 43.
