---
id: C-08c
title: "Chrome and Firefox submissions"
lane: phase-c-integrate-ship
size_h: 0.5
waits_for: [C-08a]
blocks: []
features: []
split_from: C-08
---

# C-08c: Chrome and Firefox submissions

## Why

Extension reviews take days, so both submissions must start on day 2 for the extension to reach users soon after launch. Owner: the Lane 5 owner.

## What it must do

- Prerequisites the owner sets up first: a Chrome Web Store developer account (one-time $5 fee) and an addons.mozilla.org developer account.
- Build the store zips from the repo root: `cd apps/extension && WXT_DEFAULT_SERVER_URL=https://snipple.caygnus.com bun run zip`. The `zip` script sets `SNIPPLE_STORE_BUILD=1`, so there is no Chrome `key`; the store rejects one. It writes, in `apps/extension/.output/`:
  - `snipple-<version>-chrome.zip`;
  - `snipple-<version>-firefox.zip`;
  - `snipple-<version>-sources.zip`.
- Chrome Web Store: upload `snipple-<version>-chrome.zip`, with the listing and permission justifications from `apps/extension/store/`. Fill the privacy practices tab and give the privacy policy URL `https://<domain>/privacy`. Add test instructions for the reviewer (sign in with the test account, save a post).
- Firefox Add-ons: upload `snipple-<version>-firefox.zip` and `snipple-<version>-sources.zip`, with reviewer notes giving the build steps.
- Reviewer test account: the owner enters it in the Chrome and AMO forms and never commits it.
- After the first Chrome upload, copy the store-assigned extension id (Developer Dashboard → the item → "Item ID"). The integration owner, who has the hosted Supabase dashboard, adds `https://<store-id>.chromiumapp.org/**` to the redirect URLs. Store builds have no `key`, so this id differs from the dev id and is known only now. The Firefox redirect (`https://<hash>.extensions.allizom.org/**`) is fixed by the gecko id and already listed (C-01, C-04a).

## Gives

- A Chrome Web Store submission and a Firefox Add-ons submission, both pending review.

## Uses

- Store package (listing, permission justifications, reviewer notes, `store/privacy.md`) from L5-09.
- Extension builds merged at C-02.
- `/privacy` content from C-08a; hosted Supabase redirect URLs from C-04a Step 3.

## Out of scope

- Writing the listing and store files: L5-09.
- Google Play: C-08b. Dodo live: C-08d.

## Done when

- The Chrome and Firefox submissions show "pending review".
- The hosted Supabase redirect URLs include `https://<store-id>.chromiumapp.org/**`.

## Read first

- Lane overview: [docs/plans/phase-c-integrate-ship.md](../../plans/phase-c-integrate-ship.md)
- Plan: [plan.md](plan.md)
- `docs/architecture.md`: Tools and packages (Browser extension (`apps/extension`)); Product analytics, errors and flags (PostHog)
- `docs/roadmap.md`: Risks accepted with the 2-day target
- `docs/brand/voice.md`
- [L5-09 plan](../L5-09-store-package/plan.md)
