# L4B-05b: Search page, URL state and filters Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Search page, URL state and filters (part 2 of L4B-05 "Search and browse")

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-4b-web.md](../../plans/lane-4b-web.md) ("Global Constraints" apply to this ticket).

---

### L4B-05b: Search page, URL state and filters (split from L4B-05)

Depends on: L4B-05a · Blocks: L4B-13, L4B-14, L4B-15 · Parallel with: L4B-04, L4B-06, L4B-07 · Size: 1.5 h · Features: F09, F10

**Files**
- Create: `apps/web/src/modules/search/search-page.svelte`, `apps/web/src/modules/search/components/filters.svelte`, `apps/web/src/modules/search/lib/params.ts`, `apps/web/src/modules/search/lib/params.test.ts`. No route file: `/` is owned by L4B-15 (`routes/+page.svelte`), which renders `search-page.svelte` for a signed-in visitor (decision 51).

**Interfaces**
```ts
export type SearchState = { q: string; mode?: SearchMode; platforms: string[]; author?: string; tag?: string; from?: string; to?: string }; // from/to are YYYY-MM-DD
export function parseSearch(p: URLSearchParams): SearchState; // drops unknown modes, platform values not matching PLATFORM_SLUG, empty strings, bad dates; unknown but valid slugs are kept
export function searchHref(s: SearchState): string;          // "/?q=…&mode=…&platform=a&platform=b…", stable key order
export function toFilterQuery(s: SearchState): { platform?: string[]; author?: string; tag?: string; from?: string; to?: string }; // dates → local midnight / 23:59:59.999 as ISO
export function emptyKind(s: SearchState): "no_saves" | "no_results"; // "no_saves" only when q is "" and platforms, author, tag, from, to are all empty
```
- Search box: `<h1>` "What do you remember?"; `<form role="search">` with `<input type="search" name="q" maxlength="500" placeholder="Type what you remember">` (`inputVariants`) and `Button type="submit"` "Search"; `onsubmit` → `goto(searchHref({ ...state, q: input.value.trim() }))`. No debounce or live search. Filter and mode changes → `goto(searchHref(next), { keepFocus: true, noScroll: true })`.
- `search-page.svelte` takes the prop `rt: Runtime` (L4B-15's route passes `data.rt`). State lives in the URL (kip rule). `q` non-empty → `createQuery` on `search` with `{ q, mode, limit: 30, ...toFilterQuery }` (no cursor on `search`: at most 30 results, no "Show more", intended); `q` empty → `createInfiniteQuery` on `listItems` with the same filters, `limit: 30`, `getNextPageParam: (p) => p.next_cursor`, "Show more" button (30 rows a page; kip's "never render a long list whole").
- Mode select (`inputVariants` on `<select>`): "Default" (param omitted: server's `DEFAULT_SEARCH_MODE`), "Exact words" (`keyword`), "Meaning" (`embedding`), "Words + meaning" (`hybrid`), "Best match (slower)" (`rerank`; voice.md rule 4: no "AI" in UI copy). When `fell_back_to_keyword`: `Alert tone="info"` "Matched on words only: meaning search is unavailable right now."
- Filters: one checkbox per `listPlatforms` entry (icon + name), plus any slug already in the URL that the list lacks (shown by slug); author ("Name or @handle"; matches either on the server), tag, from and to dates. Collections filter is left out (no collections on web).
- Each result is an `item-row` (L4B-05a).
- Empty states (docs/brand/voice.md "Empty states"), chosen by `emptyKind(state)` when the answer is empty: `no_saves` → heading "Nothing here yet", text "Share a reel to Snipple, or bring in the saves you already have.", link "Bring in my saves" → `/import` (no "How to share" on web); `no_results` → heading "Nothing matches that yet", text "Try another detail: a place, a dish, something someone said."

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR). `params.test.ts`: `parseSearch(new URLSearchParams("q=pasta&mode=rerank&platform=instagram&platform=mastodon&platform=Bad%20Slug&from=2026-01-05&to=nope"))` → `{ q: "pasta", mode: "rerank", platforms: ["instagram", "mastodon"], from: "2026-01-05" }`; `mode=fast` dropped; `searchHref(parseSearch(x))` round-trips; `toFilterQuery({ ..., from: "2026-01-05" }).from` equals `new Date("2026-01-05T00:00:00").toISOString()`; `q` longer than 500 characters is cut to 500; `emptyKind(parseSearch(new URLSearchParams("")))` = `"no_saves"`; `emptyKind` with only `platform=instagram` = `"no_results"`; with only `q=pasta` = `"no_results"`.
- [ ] Step 2: FAIL. Step 3: Implement. Step 4: PASS.

**Done when:** `bun run --cwd apps/web test -- params && bun run --cwd apps/web check-types` passes.
