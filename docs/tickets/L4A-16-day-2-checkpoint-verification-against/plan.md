# L4A-16: Day-2 checkpoint verification against staging Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Day-2 checkpoint verification against staging

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-4a-android.md](../../plans/lane-4a-android.md) ("Global Constraints" apply to this ticket).

---

### L4A-16: Day-2 checkpoint verification against staging

Depends on: C-01, L4A-03, L4A-04a, L4A-04b, L4A-04c, L4A-08, L4A-09, L4A-11, L4A-12, L4A-13, L4A-14 · Blocks: L4A-17 · Parallel with: L4A-15 · Size: 0.75 h · Features: all screens

Day 2 morning (D2). Debug build on a real phone, server URL = the C-01 staging domain, hosted Supabase. Read `docs/plans/checkpoint-day1.md` first: a lane not merged there keeps its screens on MockWebServer until C-02.

- [ ] Step 1: Remove the debug `getConfig` 501 shortcut from `ServerConnection` (and the `DEBUG_SUPABASE_*` fields) once staging's `/v1/config` answers.
- [ ] Step 2: Walk each screen; tick when the real response decodes and the screen behaves:

| Screen | Operations | Lane |
|---|---|---|
| Server, sign-in (Google + magic link) | `getConfig`, Supabase Auth | 1, C-04 |
| Share sheet, library, search (4 modes), item, transcribe, export, delete account | `createItem`, `listItems`, `search`, `getItem`, `openItem`, `updateItem`, `deleteItem`, `transcribeItems`, `exportData`, `getMe`, `updateMe`, `deleteMe` | 1 |
| Import, platform names | `createImport`, `listImports`, `getImport`, `listPlatforms` | 2 |
| Telegram link | `createTelegramLinkCode`, `unlinkTelegram` | 3 |
| Ask, collections, reminders, digest, device registration | `ask`, collection ops, reminder ops, `getLatestDigest`, `markDigestOpened`, `registerDevice`, `unregisterDevice` | 6 |
| Plan | `createCheckoutSession`, `createPortalSession` (Dodo test mode) | 7 |

- [ ] Step 3: Any decode failure or field mismatch: capture the response, fix the Kotlin class if the app misread `api/openapi.yaml`, else post a contract bug to the integration owner with the operationId; add the real response as a fixture so `ContractJsonTest` covers it.

**Done when:** every row whose lane is merged at C-01 is ticked, and the rest are listed in the lane PR as "verified at C-02/C-03".
