# L5-09: Store package Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Store package

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-5-extension.md](../../plans/lane-5-extension.md) ("Global Constraints" apply to this ticket).

---

### L5-09: Store package

Depends on: L5-06 · Blocks: L5-10 · Parallel with: L5-07 · Size: 1.75 h · Features: F04

Store submission itself is C-08. This ticket produces what C-08 uploads.

**Files**
- Create: `apps/extension/store/chrome.md` (name, summary ≤ 132 characters, description, category Productivity, single-purpose statement, a permission-justification table, remote code "No", privacy-practices answers), `store/firefox.md` (summary ≤ 250 characters, description, categories, reviewer notes with build steps, note that the owner enters a reviewer test account in the AMO form at C-08 and never commits it), `store/privacy.md` (what the extension sends: the saved URL, title, text, the page's description, site name and language, author, publish date, media links, note, and audio and one frame when captured; the Google account email used to sign in; nothing read on pages the user doesn't save).
- Modify: `wxt.config.ts`:
  - `zip.artifactTemplate: 'snipple-{{version}}-{{browser}}.zip'`, `zip.sourcesTemplate: 'snipple-{{version}}-sources.zip'`, `zip.sourcesRoot: '../..'`.
  - `zip.excludeSources: ['**']` and `zip.includeSources: ['apps/extension/{src,store}/**', 'apps/extension/{package.json,wxt.config.ts,tsconfig.json,vitest.config.ts,.env.example}', 'packages/ui/{src/**,package.json,tsconfig.json}', 'packages/api-client/{src/**,package.json,tsconfig.json}', 'package.json', 'bun.lock', 'turbo.json', 'mise.toml']` (WXT keeps a file `includeSources` matches even when `excludeSources` matches it; the `sources zip is complete` test is the check, so adjust the globs, not the test, if WXT differs). Only `wxt zip -b firefox` writes the sources zip; the Chrome run writes only `snipple-1.0.0-chrome.zip`.
  - Firefox store build only (`SNIPPLE_STORE_BUILD` set): `browser_specific_settings.gecko.data_collection_permissions = { required: ['authenticationInfo', 'browsingActivity', 'personallyIdentifyingInfo', 'websiteContent'] }`: the sign-in session, the saved URL, the Google account email, the page's text (`store/privacy.md`).
- Test: `src/store.test.ts`.

Permission justifications (copied into `chrome.md`):

| Permission | Why |
|---|---|
| `activeTab` | Reads the post the user is looking at, only after they click the toolbar button or the menu item. |
| `scripting` | Runs the page reader in that tab at that moment; no script runs on any page otherwise. |
| `storage` | Keeps the sign-in session, the server address and the last save's status. |
| `identity` | Opens Google sign-in in a browser window. |
| `contextMenus` | Adds "Save link to Snipple" to the right-click menu on links. |

Single-purpose statement (copied into `chrome.md`): "Save the post or page in the current tab, or a right-clicked link, to the user's Snipple library so they can find it later."

Data-use answers (copied into `chrome.md`): collects website content (the saved page's text, title, author, date and media links), web history (only the URL the user saves) and authentication information (the sign-in session); only to provide the save; not sold, not used for ads, credit or lending, not read by people except to fix a reported problem.

- [ ] **Step 1: proposed tests** (written only when asked, each justified in the PR) (`src/store.test.ts`): `beforeAll(() => execFileSync('bun', ['run', 'zip'], { cwd: <apps/extension>, env: { ...process.env, WXT_DEFAULT_SERVER_URL: 'https://snipple.example' } }), 180_000)`, so the test needs no env from CI. `every manifest permission has a justification` (each permission in `.output/chrome-mv3/manifest.json` appears in the first column of `chrome.md`'s table); `chrome summary fits` (the line after `## Summary` ≤ 132 characters); `sources zip is complete` (`snipple-1.0.0-sources.zip` lists `packages/api-client/src/index.ts`, `packages/ui/src/index.ts` and `apps/extension/wxt.config.ts`, and no path containing `node_modules/`, `.output/`, `server/` or `apps/web/`, and none ending in `/.env`); `store manifest has no key` (the `manifest.json` inside `snipple-1.0.0-chrome.zip` has no `key`, no `host_permissions` and no `optional_host_permissions`); `firefox store manifest declares data collection` (the `manifest.json` inside `snipple-1.0.0-firefox.zip` has `browser_specific_settings.gecko.data_collection_permissions.required` deep-equal to `['authenticationInfo', 'browsingActivity', 'personallyIdentifyingInfo', 'websiteContent']`). The zips build into `.output/*-mv3-store` (L5-01's `outDirTemplate`), so the dev build in `.output/chrome-mv3` is untouched.
- [ ] **Step 2:** FAIL. **Step 3:** Write the files and zip config; screenshots (1280×800) are taken in L5-10. **Step 4:** PASS.

**Done when:** `WXT_DEFAULT_SERVER_URL=https://snipple.example bun run --cwd apps/extension zip && ls apps/extension/.output/*.zip` lists `snipple-1.0.0-chrome.zip`, `snipple-1.0.0-firefox.zip`, `snipple-1.0.0-sources.zip`.
