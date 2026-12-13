# L4B-06: Item detail (minimal) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Item detail (minimal)

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-4b-web.md](../../plans/lane-4b-web.md) ("Global Constraints" apply to this ticket).

---

### L4B-06: Item detail (minimal)

Depends on: L4B-05a · Blocks: L4B-13, L4B-14 · Parallel with: L4B-07 · Size: 1.5 h · Features: F09

**Files**
- Create: `apps/web/src/modules/item/item-page.svelte`, `apps/web/src/modules/item/lib/item.ts`, `apps/web/src/modules/item/lib/item.test.ts`, `apps/web/src/routes/(app)/(shell)/items/[id]/+page.svelte`.

**Interfaces**
```ts
export function itemRefetchInterval(item: ItemDetail | undefined): number | false; // 5000 while status is queued|fetching|processing, else false
export function sourceMeta(item: Item): string | undefined;   // subtype · community · site_name, joined with " · "
export function linkCardView(item: Item): { title?: string; description?: string; href?: string } | undefined; // href = safeHref(card.url); never an image
export function quoteViews(item: Item): { label: "Quoting" | "Replying to"; handle?: string; text?: string; href?: string }[]; // text = PostRef text, else title
```
- On mount, one `openItem` mutation (sets `opened_at`; deepens imported text-only items); it returns `{ item: ItemCard, deepening: boolean }` and the page reads `open.data?.deepening` from the mutation state (`ItemDetail` has no such field). `deepening: true` → `Alert tone="info"` "Getting the transcript and on-screen text. This can take a minute." and `getItem` refetches on `itemRefetchInterval`.
- Shows, in this order (design-language.md page rule 5, minus the quote card and transcript web doesn't have): title (or URL host), `platform-badge` followed by `sourceMeta` as plain metadata text, a "Sensitive" label when `sensitive` (the page loads no image, so there is nothing to blur), `authorLabel(author)` (linked to `safeHref(author.url)`; `avatar_url` never loaded), saved date, status line (L4B-05a's copy); then "Open original" (`safeHref(url)`, new tab); then summary; then the link card as a link row (`linkCardView`: title, description and URL as text, the row links to `href` in a new tab; `card.image_url` is not loaded), the quoted post and the post it replies to as small indented blocks (`quoteViews`: label, `@handle`, plain text, linked to `href` in a new tab like "Open original"); then the note editor (`<textarea maxlength="5000">`, Save → `updateItem({ note })`, which returns an `ItemCard`; `queryClient.setQueryData(["item", id], (old) => old && { ...old, ...card })` merges it into the `ItemDetail` entry; error shown as `Alert tone="error"`). 404 → "This save doesn't exist or was deleted." No transcript, key points or related items on web v1.

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR) `item.test.ts`: interval 5000 for `queued`, `fetching`, `processing`; `false` for `ready`, `failed`, `blocked`, `over_quota`, `needs_retry`, `undefined`. `linkCardView` of `card {url: "https://a.test/x", title: "T", description: "D", image_url: "https://cdn.test/i.jpg"}` → exactly `{ title: "T", description: "D", href: "https://a.test/x" }` (no image key); a `javascript:` card URL → no `href`; no card → `undefined`. `quoteViews` of `quote {url, text: "q", author: {handle: "h"}}` → `[{ label: "Quoting", handle: "h", text: "q", href: url }]`; an `in_reply_to` with only a title → its `text` is the title. `sourceMeta` of `subtype "short"`, `community "r/cooking"` → `"short · r/cooking"`, of none → `undefined`.
- [ ] Step 2: FAIL. Step 3: Implement. Step 4: PASS.

**Done when:** `bun run --cwd apps/web test -- item && bun run --cwd apps/web check-types` passes.
