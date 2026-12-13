---
id: L4B-09
title: "Export and billing"
lane: lane-4b-web
size_h: 1.5
waits_for: [L4B-08]
blocks: [L4B-10, L4B-13, L4B-14]
features: [F16]
---

# L4B-09: Export and billing

## Why

People can download everything they saved as JSON or CSV at any time, and on the hosted service they can upgrade or manage their plan. Both live in Settings; the export buttons are also reused on the account deletion page.

## What it must do

- Export buttons "Download JSON" and "Download CSV", each busy while downloading; errors as an error alert with `errorMessage`.
- `fetchExport` calls `GET /v1/export?format=<json|csv>` through the API client as a blob and returns `{ blob, filename }`; `saveBlob` saves it with an object URL and `<a download>`, then revokes the URL; `downloadExport` runs one then the other. The split keeps the request testable in the `node` test environment (no `document`).
- Known limit (state it in the PR, no code comment): the whole export is held in memory as a Blob; fine for v1 libraries (text only), switch to a streamed save if exports pass ~200 MB.
- `exportFilename` uses the `Content-Disposition` filename, else `snipple-export-YYYY-MM-DD.<format>` with `today`'s local date; a filename with path separators falls back to the default.
- `billingView(me, config)` decides the billing card, and the card renders only what it returns:
  - `null` when `config.billing_enabled` is not true (no card);
  - plan label "Free" or "Snipple Plus" (docs/brand/voice.md names the paid plan Snipple Plus);
  - free and `config.upgrade_enabled` true: action `upgrade`, an "Upgrade" button that calls `createCheckoutSession`, then `location.assign(url)`;
  - free and `config.upgrade_enabled` false (D34): action `coming_soon`, a disabled "Paid plan coming soon" button and no checkout call (its own Vitest case);
  - paid: action `manage`, "Manage subscription" calls `createPortalSession`, then `location.assign(url)`.
- Errors: 409 `no_customer`: "No subscription found for this account."; 409 `upgrade_unavailable` (upgrades closed after the page loaded): "Paid plan coming soon."; 404 `billing_disabled`: hide the card.
- Landing on `/settings?billing=return` invalidates `getMe` and shows info alert "Your plan updates within a minute of payment."

## Gives

- `lib/export.ts`: `exportFilename`, `fetchExport`, `saveBlob`, `downloadExport`.
- `modules/settings/lib/billing.ts`: `BillingView`, `billingView`.
- `lib/components/export-buttons.svelte` (used by settings and `/delete-account`).
- `modules/settings/components/billing-card.svelte`, added to `settings-page.svelte`.

## Uses

- `settings-page.svelte` from L4B-08.
- `Runtime`, `errorMessage`, `ApiError` from L4B-03.
- `exportData` (`GET /v1/export`) from L7-11 (was L1-12); `createCheckoutSession`, `createPortalSession` from L7-04; `getMe` and `getConfig` (`billing_enabled`, `upgrade_enabled`) from L7-10.
- `Button`, `Alert` from L5-11.

## Out of scope

- The `/delete-account` page that reuses the export buttons: L4B-10.
- The Dodo webhook that sets the plan: Lane 7 (L7-05a).
- The `export_download`, `upgrade` and `manage_subscription` taps: L4B-14.

## Done when

`bun run --cwd apps/web test -- export billing && bun run --cwd apps/web check-types` passes.

## Read first

- Lane overview: [docs/plans/lane-4b-web.md](../../plans/lane-4b-web.md) ("Decisions (README D21)" covers D34)
- Plan: [plan.md](plan.md)
- [docs/architecture.md](../../architecture.md): "Billing and quotas (hosted only)", "API server (`server/`, mode `api`)" (error codes `billing_disabled`, `no_customer`); decision 36.
- [docs/plans/README.md](../../plans/README.md): D34.
- [docs/brand/voice.md](../../brand/voice.md) "Tone rules".
