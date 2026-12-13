# L4B-05a: Search result row Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Search result row (part 1 of L4B-05 "Search and browse")

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-4b-web.md](../../plans/lane-4b-web.md) ("Global Constraints" apply to this ticket).

---

### L4B-05a: Search result row (split from L4B-05)

Depends on: L4B-03 · Blocks: L4B-05b, L4B-06, L4B-07, L4B-13, L4B-14 · Parallel with: L4B-04 · Size: 1.25 h · Features: F09

**Files**
- Create: `apps/web/src/modules/search/components/item-row.svelte`, `apps/web/src/lib/components/platform-badge.svelte` (slug as prop, reads the platforms query; `<img src={iconUrl} alt="" referrerpolicy="no-referrer">` or the generic `Link` icon, then the name), `apps/web/src/modules/search/lib/thumb.ts`, `apps/web/src/modules/search/lib/thumb.test.ts`, `apps/web/src/lib/format.ts`.

**Interfaces**
```ts
export function formatDate(iso: string): string; // Intl.DateTimeFormat(undefined, { dateStyle: "medium" })
export function thumbView(card: ItemCard, revealed: boolean): { src?: string; blurred: boolean; sensitiveLabel: boolean }; // src = safeHref(thumbnail_url)
```
- `item-row.svelte` (item only as prop, kip rule): thumbnail from `thumbView` (`safeHref`, `referrerpolicy="no-referrer"`, `loading="lazy"`, `onerror` → platform icon placeholder: signed CDN links expire, architecture "Data model"; a `sensitive` card's thumbnail is blurred with CSS `filter: blur(16px)` under a "Sensitive" label until clicked, revealed state local to the row), `title ?? url host`, `platform-badge`, `authorLabel(author)` (linked to `safeHref(author.url)` when present), `formatDate(saved_at)`, summary clamped to 2 lines, tags; status line when not `ready`: `queued`/`fetching`/`processing` "Processing…", `over_quota` "Waiting: monthly limit reached", `blocked` "Couldn't fetch the post; saved with its text", `failed` "Couldn't process", `needs_retry` "Will retry". Links: the row to `/items/<id>`, "Open original" to `safeHref(url)` in a new tab. All text via `{}` interpolation.

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR). `thumb.test.ts`: `sensitive: false` → `{ src, blurred: false, sensitiveLabel: false }`; `sensitive: true`, not revealed → `{ src, blurred: true, sensitiveLabel: true }`; revealed → not blurred, no label; `thumbnail_url` `javascript:x` → no `src`.
- [ ] Step 2: FAIL. Step 3: Implement. Step 4: PASS.

**Done when:** `bun run --cwd apps/web test -- thumb && bun run --cwd apps/web check-types` passes.
