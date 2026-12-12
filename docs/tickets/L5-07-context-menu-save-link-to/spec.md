---
id: L5-07
title: "Context menu 'Save link to Snipple'"
lane: lane-5-extension
size_h: 0.5
waits_for: [L5-05b]
blocks: [L5-10]
features: [F04]
---

# L5-07: Context menu "Save link to Snipple"

## Why

Users often see a post in a feed and want to save it without opening it. A right-click entry on any link saves that link's URL; the server fills in the rest.

## What it must do

- On `runtime.onInstalled`, call `contextMenus.create` once with `{ id: 'save-link', title: 'Save link to Snipple', contexts: ['link'] }`.
- On `contextMenus.onClicked` with `menuItemId: 'save-link'`, call `saveUrl(linkUrl, tab?.id)`. When `tab` or `tab.id` is undefined, the save still runs, with no badge and no stored state.
- The result shows only as the badge of the tab where the user right-clicked (`…`, `✓`, `!`); that badge describes the link, not the page. The popup's Result screen matches by tab URL, so it never shows a link save. A save while signed out ends as `signed_out` with badge `!`, and opening the popup then shows SignIn.
- Test in `src/contextmenu.test.ts` with `fakeBrowser`.

## Gives

- The `save-link` context-menu entry in `background.ts`. Nothing other tickets import.

## Uses

- `saveUrl(url, tabId?)` and the per-tab badge from L5-05b.
- The `contextMenus` permission from L5-01.

## Out of scope

- How the URL is saved, its errors and the badge itself (L5-05b).
- Showing link-save results in the popup's Result screen (not done in v1; see above).
- Reading the linked page: only the URL is sent.

## Done when

`bun run --cwd apps/extension test -- contextmenu` passes; right-clicking a link in the dev build shows the item and the badge turns `✓` against the local server or stub.

## Read first

- Lane overview: [docs/plans/lane-5-extension.md](../../plans/lane-5-extension.md)
- Plan: [plan.md](plan.md)
- Brand: [docs/brand/journeys.md](../../brand/journeys.md) "Extension and Telegram", [docs/brand/voice.md](../../brand/voice.md) "Tone rules".
- `docs/architecture.md` "Device-side capture".
