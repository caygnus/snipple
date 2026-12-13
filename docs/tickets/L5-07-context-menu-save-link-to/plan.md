# L5-07: Context menu "Save link to Snipple" Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Context menu "Save link to Snipple"

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-5-extension.md](../../plans/lane-5-extension.md) ("Global Constraints" apply to this ticket).

---

### L5-07: Context menu "Save link to Snipple"

Depends on: L5-05b · Blocks: L5-10 · Parallel with: L5-06 · Size: 0.5 h · Features: F04

**Files:** Modify `apps/extension/src/entrypoints/background.ts`; test `src/contextmenu.test.ts`.

- [ ] **Step 1: proposed tests** (written only when asked, each justified in the PR) (`fakeBrowser`): after `runtime.onInstalled` fires, `contextMenus.create` was called once with `{ id: 'save-link', title: 'Save link to Snipple', contexts: ['link'] }`; firing `contextMenus.onClicked` with `{ menuItemId: 'save-link', linkUrl: 'https://www.tiktok.com/@a/video/1' }` and tab `{ id: 3 }` calls `saveUrl('https://www.tiktok.com/@a/video/1', 3)`; the same click with no tab calls `saveUrl('https://www.tiktok.com/@a/video/1', undefined)`; a click with another `menuItemId` calls nothing.
- [ ] **Step 2:** FAIL. **Step 3:** Register in `onInstalled`; the click handler calls `saveUrl(info.linkUrl, tab?.id)`; the result shows as that tab's badge only (the popup's Result screen matches by tab URL, so it never shows a link save). **Step 4:** PASS.

**Done when:** `bun run --cwd apps/extension test -- contextmenu` passes; right-clicking a link in the dev build shows the item and the badge turns `✓` against the local server or stub.
