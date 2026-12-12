# C-08c: Chrome and Firefox submissions Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Chrome and Firefox submissions (split from C-08: Store submissions and Dodo live)

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/phase-c-integrate-ship.md](../../plans/phase-c-integrate-ship.md) ("Global Constraints" apply to this ticket).

---

### C-08c: Chrome and Firefox submissions

Split from C-08 · Depends on: C-08a (privacy policy URL live; C-02 store builds come before it) · Blocks: nothing · Size: 0.5 h · Owner: Lane 5 owner (Step 3's Supabase change: integration owner)

Prerequisites (the owner, once): a Chrome Web Store developer account (one-time $5 fee) and an addons.mozilla.org developer account.

**Files:** none in git.

- [ ] **Step 1: Store build.** `cd apps/extension && WXT_DEFAULT_SERVER_URL=https://snipple.caygnus.com bun run zip`. The `zip` script sets `SNIPPLE_STORE_BUILD=1`: no Chrome `key`, which the store would reject (L5-01). `ls .output/` shows `snipple-<version>-chrome.zip`, `snipple-<version>-firefox.zip` and `snipple-<version>-sources.zip` (L5-09's `zip.artifactTemplate` and `sourcesTemplate`). `unzip -p .output/snipple-<version>-chrome.zip manifest.json | jq .key` prints `null`.
- [ ] **Step 2: Chrome Web Store** (Lane 5 owner):
  - Upload `snipple-<version>-chrome.zip`.
  - Listing and permission justifications from `apps/extension/store/`.
  - Privacy practices tab, privacy policy URL `https://snipple.caygnus.com/privacy`.
  - Test instructions: sign in with the reviewer test account (entered in the form only, never committed), open a public YouTube video, click "Save to Snipple".
  - Submit for review.
- [ ] **Step 3: Store redirect URL.** Copy the item id (Developer Dashboard → the item → "Item ID"). The integration owner adds `https://<store-id>.chromiumapp.org/**` to the hosted Supabase redirect URLs (Authentication → URL Configuration).
- [ ] **Step 4: Firefox Add-ons** (Lane 5 owner):
  - Upload `snipple-<version>-firefox.zip` and the sources zip `snipple-<version>-sources.zip`.
  - Reviewer notes with the build steps: `bun install --frozen-lockfile`, then `cd apps/extension && WXT_DEFAULT_SERVER_URL=https://snipple.caygnus.com bun run zip`, with the bun version from `mise.toml`.
  - The reviewer test account in the AMO form only.
  - Submit.

**Done when:**
- The Chrome and Firefox submissions show "pending review".
- The hosted Supabase redirect URLs include `https://<store-id>.chromiumapp.org/**`.
