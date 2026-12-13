# L4B-09: Export and billing Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Export and billing

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-4b-web.md](../../plans/lane-4b-web.md) ("Global Constraints" apply to this ticket).

---

### L4B-09: Export and billing

Depends on: L4B-08 · Blocks: L4B-10, L4B-13, L4B-14 · Parallel with: L4B-07, L4B-11 · Size: 1.5 h · Features: F16

**Files**
- Create: `apps/web/src/lib/export.ts`, `apps/web/src/lib/export.test.ts`, `apps/web/src/lib/components/export-buttons.svelte` (used by settings and `/delete-account`), `apps/web/src/modules/settings/components/billing-card.svelte`, `apps/web/src/modules/settings/lib/billing.ts`, `apps/web/src/modules/settings/lib/billing.test.ts`.
- Modify: `apps/web/src/modules/settings/settings-page.svelte`.

**Interfaces**
```ts
export function exportFilename(contentDisposition: string | null, format: "json" | "csv", today: Date): string; // the header's filename, else `snipple-export-YYYY-MM-DD.<format>` from today's local date (getFullYear/getMonth/getDate)
export function fetchExport(rt: Runtime, format: "json" | "csv"): Promise<{ blob: Blob; filename: string }>; // unwrap(api.GET("/v1/export", { params: { query: { format } }, parseAs: "blob" })); filename from response's Content-Disposition via exportFilename(…, new Date())
export function saveBlob(blob: Blob, filename: string): void; // object URL → <a download> click → revokeObjectURL (DOM only, not unit-tested)
export function downloadExport(rt: Runtime, format: "json" | "csv"): Promise<void>; // saveBlob(...(await fetchExport(rt, format)))

// modules/settings/lib/billing.ts
export type BillingView = { plan: "Free" | "Snipple Plus"; action: "upgrade" | "coming_soon" | "manage" };
export function billingView(me: Me, config: ServerConfig): BillingView | null;
// !config.billing_enabled → null; me.plan "paid" → { "Snipple Plus", "manage" }; free + upgrade_enabled → { "Free", "upgrade" }; free + !upgrade_enabled → { "Free", "coming_soon" } (D34)
```
- Known limit (state it in the PR): the whole export is held in memory as a Blob; fine for v1 libraries (text only), switch to a streamed save if exports pass ~200 MB.
- Export buttons: "Download JSON", "Download CSV", each `Button busy` while downloading; errors as `Alert tone="error"` with `errorMessage`.
- Billing card renders `billingView(me, config)` and nothing when it is `null`: plan label; `upgrade` → "Upgrade" → `createCheckoutSession` → `location.assign(url)`; `coming_soon` → a disabled `Button` "Paid plan coming soon" (D34; no request); `manage` → "Manage subscription" → `createPortalSession` → `location.assign(url)`; 409 `no_customer` → "No subscription found for this account."; 409 `upgrade_unavailable` → "Paid plan coming soon."; 404 `billing_disabled` → hide the card. Landing on `/settings?billing=return` invalidates `getMe` and shows `Alert tone="info"` "Your plan updates within a minute of payment." (the webhook sets the plan, Lane 7).

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR) (`export.test.ts`): `exportFilename('attachment; filename="snipple-2026-12-13.json"', "json", d)` = `"snipple-2026-12-13.json"`; `exportFilename(null, "csv", new Date("2026-12-13T10:00:00"))` = `"snipple-export-2026-12-13.csv"`; a header with `filename="../../x"` → the default name (no path separators); `fetchExport` with stubbed `fetch` (`vi.stubGlobal`) requests `https://a.example/v1/export?format=csv` with `Authorization: Bearer tok` and returns the header's filename. `billing.test.ts`: `billingView(freeMe, { ...config, billing_enabled: false })` = `null`; `(freeMe, { billing_enabled: true, upgrade_enabled: true })` = `{ plan: "Free", action: "upgrade" }`; `upgrade coming soon when upgrade disabled` (D34): `(freeMe, { billing_enabled: true, upgrade_enabled: false })` = `{ plan: "Free", action: "coming_soon" }`; `(paidMe, { billing_enabled: true, upgrade_enabled: false })` = `{ plan: "Snipple Plus", action: "manage" }`.
- [ ] Step 2: FAIL. Step 3: Implement. Step 4: PASS.

**Done when:** `bun run --cwd apps/web test -- export billing && bun run --cwd apps/web check-types` passes.
