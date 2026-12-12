---
id: L5-09
title: "Store package"
lane: lane-5-extension
size_h: 1.75
waits_for: [L5-06]
blocks: [L5-10]
features: [F04]
---

# L5-09: Store package

## Why

The Chrome Web Store and Firefox Add-ons need listing text, a privacy statement, permission reasons and clean zips. This ticket makes what C-08 uploads, so submission day is only filling forms.

## What it must do

- `store/chrome.md`: name, summary ≤ 132 characters, description, category Productivity, the single-purpose statement and data-use answers worded as the plan, the permission table, remote code "No", privacy policy URL `https://snipple.caygnus.com/privacy` (L4B-10's page, filled at C-08a).
- `store/firefox.md`: summary ≤ 250 characters, description, categories, reviewer notes with build steps, and a note that the owner enters a reviewer test account in the AMO form at C-08 and never commits it.
- `store/privacy.md`: what is sent (saved URL, title, text, the page's description, site name and language, author, publish date, media links, note, and audio and one frame when captured; the Google account email used to sign in) and that nothing is read on pages the user doesn't save.
- The permission table, one reason per permission (`activeTab`, `scripting`, `storage`, `identity`, `contextMenus`), worded as the plan.
- `wxt.config.ts`: zip names `snipple-{{version}}-{{browser}}.zip` and `snipple-{{version}}-sources.zip`, `sourcesRoot: '../..'`, `includeSources` / `excludeSources` exactly as the plan; the sources zip holds `apps/extension/**`, `packages/ui/**`, `packages/api-client/**`, root `package.json`, `bun.lock`, `turbo.json`, `mise.toml`, and no `node_modules`, `.output` or `.env`. Only the Firefox run writes a sources zip (WXT zips sources for Firefox only).
- Firefox store builds add `browser_specific_settings.gecko.data_collection_permissions.required = ['authenticationInfo', 'browsingActivity', 'personallyIdentifyingInfo', 'websiteContent']` (Mozilla's categories for what `store/privacy.md` lists: the session, the saved URL, the sign-in email, the page text).
- Tests in `src/store.test.ts`: `every manifest permission has a justification`, `chrome summary fits`, `sources zip is complete`, `store manifest has no key` (and no `host_permissions` or `optional_host_permissions`), `firefox store manifest declares data collection`. The file builds the zips itself in `beforeAll` (with `WXT_DEFAULT_SERVER_URL` set inside the test), so plain `bun run test` in CI runs it with no env; store builds write to `*-mv3-store` folders (L5-01), so they never touch the dev build other tests read.

## Gives

- `apps/extension/store/{chrome,firefox,privacy}.md`.
- `snipple-1.0.0-chrome.zip`, `snipple-1.0.0-firefox.zip`, `snipple-1.0.0-sources.zip` from `bun run zip`, for C-08.

## Uses

- The manifest, permissions, `zip` script and the `-store` output folders from L5-01.
- The finished popup (L5-06), so the zips hold the real extension.

## Out of scope

- The 1280×800 screenshots (L5-10).
- Submitting to the stores and the reviewer account (C-08).
- The web privacy page (Lane 4b).

## Done when

`WXT_DEFAULT_SERVER_URL=https://snipple.example bun run --cwd apps/extension zip && ls apps/extension/.output/*.zip` lists `snipple-1.0.0-chrome.zip`, `snipple-1.0.0-firefox.zip`, `snipple-1.0.0-sources.zip`.

## Read first

- Lane overview: [docs/plans/lane-5-extension.md](../../plans/lane-5-extension.md)
- Plan: [plan.md](plan.md)
- Brand: [docs/brand/voice.md](../../brand/voice.md) "Tone rules" and "Words".
- `docs/architecture.md` "Device-side capture" and "Tools and packages (final, 2026-12-13)" > "Browser extension (`apps/extension`)".
- `docs/plans/phase-c-integrate-ship.md` C-08; `docs/plans/README.md` D27.
