# L4B-10: Public pages: `/privacy` and `/delete-account` Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Public pages: `/privacy` and `/delete-account`

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-4b-web.md](../../plans/lane-4b-web.md) ("Global Constraints" apply to this ticket).

---

### L4B-10: Public pages: `/privacy` and `/delete-account`

Depends on: L4B-04, L4B-09 · Blocks: L4B-13, L4B-14 · Parallel with: L4B-11 · Size: 1.5 h · Features: F16 (export first)

**Files**
- Create: `apps/web/src/routes/(public)/privacy/+page.svelte`, `apps/web/src/modules/legal/privacy-page.svelte` (placeholder: heading "Privacy policy" and "The policy is published with the first release."; C-08 writes the content in this file and must name PostHog: page views, taps and errors, tied to a random user id, no cookies, no content, switch in Settings → "Share usage data"), `apps/web/src/modules/legal/components/legal-article.svelte`, `apps/web/src/routes/(public)/delete-account/+page.svelte`, `apps/web/src/modules/account/delete-account-page.svelte`, `apps/web/src/modules/account/components/delete-flow.svelte`, `apps/web/src/modules/account/lib/delete.ts`, `apps/web/src/modules/account/lib/delete.test.ts`.

**Interfaces**
```ts
export type DeleteStep = "signed-out" | "export" | "confirm" | "deleting" | "done" | "error";
export function canDelete(typed: string): boolean; // typed.trim() === "DELETE"
export function deleteErrorMessage(e: unknown): string; // 502 → "We couldn't finish deleting your account. Nothing is half-deleted on your side; try again in a minute."; else errorMessage
```
- `/delete-account` is prerendered (works without JS for store reviewers) and reachable signed out. Static part: "Delete your Snipple account", the steps (1 sign in, 2 download your data, 3 type DELETE), and what is deleted: "All your saves, notes, folders and imports, your Telegram link, apps you connected through MCP, and your sign-in. A paid subscription is cancelled. This can't be undone."
- Interactive part (`delete-flow.svelte`, mounted in the browser only): no session → "Sign in to continue" → `/sign-in?next=/delete-account`; signed in → shows the email, `export-buttons` first ("Download your data first"), then the `DELETE` field and a `danger` button enabled only when `canDelete`; `deleteMe({ confirm: "DELETE" })`; 204 → `signOut()` and "Your account is deleted."; error → `deleteErrorMessage` with the button enabled again.
- `/privacy` and `/delete-account` link to each other; the settings page links to both (L4B-08).

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR) (`delete.test.ts`): `canDelete("DELETE")`, `canDelete(" DELETE ")` true; `canDelete("delete")`, `canDelete("")` false; `deleteErrorMessage(new ApiError(502, "bad_gateway", "x"))` is the 502 copy; `(new ApiError(0, "network", ""))` is the network copy.
- [ ] Step 2: FAIL. Step 3: Implement. Step 4: PASS; `bun run --cwd apps/web build` writes `build/privacy.html` and `build/delete-account.html`, and `grep -c "can't be undone" apps/web/build/delete-account.html` = 1.

**Done when:** `bun run --cwd apps/web test -- delete && bun run --cwd apps/web build && grep -q "Privacy policy" apps/web/build/privacy.html` exits 0.
