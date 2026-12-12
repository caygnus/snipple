---
id: L5-01
title: "Scaffold, manifest and builds"
lane: lane-5-extension
size_h: 1.5
waits_for: [A-GATE, L5-11]
blocks: [L5-02, L5-03a, L5-04a, L5-06, L5-10]
features: [F04]
---

# L5-01: Scaffold, manifest and builds

## Why

The extension needs one WXT project that builds for Chrome and Firefox with the smallest set of permissions, so it passes store review and every later ticket has a place to land. It also fixes the message types both tracks of the lane code against.

## What it must do

- Create `apps/extension` (package name `extension`, `version` `1.0.0`, which the store zip names use) with scripts `dev`, `dev:firefox`, `build`, `zip`, `check-types`, `test`, `postinstall`, as the plan lists them.
- Build MV3 for both browsers (`manifestVersion: 3`; WXT defaults Firefox to MV2).
- Install-time permissions, exactly: `activeTab`, `contextMenus`, `identity`, `scripting`, `storage`. No `content_scripts`, no `host_permissions`, no `optional_host_permissions` in any build (D27).
- Firefox: `gecko.id = "snipple@snipple.extension"`, `strict_min_version = "140.0"`.
- Chrome dev builds carry a committed public `key` (private key discarded); store builds (`SNIPPLE_STORE_BUILD` set) omit it.
- Manifest `name: 'Snipple'` (user-facing), `action.default_title: 'Save to Snipple'`.
- Config throws only when `SNIPPLE_STORE_BUILD` is set and `WXT_DEFAULT_SERVER_URL` is not; otherwise the server URL defaults to `http://localhost:8080`, so `test` passes in CI with no env.
- Store builds write to their own folders (`outDirTemplate` ends in `-store`, for example `.output/chrome-mv3-store`), so a store zip never overwrites the dev build that the manifest tests read.
- Empty background, placeholder popup, Tailwind plus `@snipple/ui/styles`, placeholder icons, `.env.example`.
- Vitest through WXT's plugin (`WxtVitest()`), so `fakeBrowser` and `#imports` work.
- Tests: `built manifests have exactly the five permissions`, `no build has host permissions`, `dev build pins ids`.

## Gives

- `src/lib/messages.ts`: types `Capture`, `SaveErrorCode`, `SaveState`, `Msg`, `ConnectReply`, `SignInReply`, and `send<T>(m: Msg)`.
- The WXT project, build scripts and `vitest.config.ts` every later ticket uses.

## Uses

- Monorepo, bun workspaces and `@snipple/api-client` from Phase A (A-GATE).
- `@snipple/ui` and its styles from L5-11.

## Out of scope

- Server connection and sign-in (L5-03a, L5-03b); page reading (L5-04a, L5-04b, L5-04c); the save itself (L5-05a, L5-05b); the real popup (L5-06).
- Store zips, Firefox `data_collection_permissions` (L5-01 omits it; L5-09 adds it) and the check that store builds have no `key` (L5-09).

## Done when

`bun run --cwd apps/extension test` passes, and `.output/chrome-mv3` loads unpacked in Chrome with no manifest warning on `chrome://extensions`.

## Read first

- Lane overview: [docs/plans/lane-5-extension.md](../../plans/lane-5-extension.md)
- Plan: [plan.md](plan.md)
- `docs/architecture.md` "Tools and packages (final, 2026-12-13)" > "Browser extension (`apps/extension`)" and "Monorepo and tooling"; decisions 16 and 21.
- `docs/plans/README.md` D27.
