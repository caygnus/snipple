---
id: C-08a
title: "Privacy policy page"
lane: phase-c-integrate-ship
size_h: 0.5
waits_for: [C-04a]
blocks: [C-08b, C-08c]
features: []
split_from: C-08
---

# C-08a: Privacy policy page

## Why

Every store (Play, Chrome, Firefox) needs a public privacy policy URL before it accepts a submission. This ticket writes the policy into the page Lane 4b already built, so the other store submissions can link to it. Owner: the Lane 4b owner.

## What it must do

- Write the privacy policy into the `/privacy` page, served at `https://<domain>/app/privacy`. Copy follows `docs/brand/voice.md`; the company is Caygnus Tech Pvt. Ltd. (`docs/brand/strategy.md`).
- What is stored:
  - links, captions, page text, transcripts, on-screen text, summaries, tags, notes and folders;
  - the account email;
  - Telegram chat id if linked; device push tokens.
- No media files are kept. Audio and frames sit on the server only while an item is processed, and are deleted after it; a sweep removes any left over after 24 hours.
- Name every processor and what it gets:
  - Supabase (database and sign-in);
  - Google (sign-in, when the user picks it);
  - Vercel AI Gateway and its model providers (Anthropic, Voyage AI, OpenAI transcription);
  - Dodo Payments (merchant of record for the paid plan);
  - Firebase Cloud Messaging (push);
  - Telegram (if linked);
  - PostHog;
  - Cloudflare R2 (encrypted nightly backups);
  - the VPS host named in `deploy/README.md` "Host" (C-01).
- For PostHog say: product analytics and error reports, EU project, tied to a random user id, page views, taps and errors, no cookies, no content, with an opt-out switch (Settings → "Share usage data").
- Retention:
  - content is kept until the user deletes it or the account;
  - account deletion erases the account and all rows at once;
  - backups that hold them age out within 30 days.
- Export (JSON and CSV in Settings) and deletion (in the apps, or `https://<domain>/app/delete-account`).
- Contact: the support address the owner picks. This is an open decision in the Phase C overview, and the page is not merged before it is made.
- Replace the placeholder text ("The policy is published with the first release.").
- The change goes to `main` by PR and ships through C-04a's deploy job.

## Gives

- Policy content in `apps/web/src/modules/legal/privacy-page.svelte` (the file L4B-10 names for it), live at `https://<domain>/app/privacy`.

## Uses

- The `/privacy` route, `privacy-page.svelte` placeholder and `legal-article.svelte` from L4B-10 (its text calls this ticket "C-08").
- The live hosted instance and deploy job from C-04a; the VPS host from C-01.
- The extension's `store/privacy.md` from L5-09, so both say the same; `media_sweep` (24 h) from L2-14; backups (30 days) from C-04c.

## Out of scope

- Play data-safety form and account-deletion URL: C-08b.
- Chrome and Firefox privacy practices tabs: C-08c.
- The `/delete-account` page itself: L4B-10.

## Done when

`curl -s https://<domain>/app/privacy` shows the policy with what is stored, every processor listed above, retention, export and deletion, and the contact address:

- `curl -s https://<domain>/app/privacy | grep -o -e PostHog -e Cloudflare -e 'Dodo Payments' | sort -u | wc -l` prints 3 (the page is prerendered, L4B-10);
- the placeholder sentence is gone.

## Read first

- Lane overview: [docs/plans/phase-c-integrate-ship.md](../../plans/phase-c-integrate-ship.md)
- Plan: [plan.md](plan.md)
- `docs/architecture.md`: Product analytics, errors and flags (PostHog); Account deletion; AI price table (model providers); Decision log 35
- `docs/plans/README.md`: Decisions taken D33
- `docs/brand/voice.md`, `docs/brand/strategy.md`
- [L4B-10 plan](../L4B-10-public-pages-privacy-and-delete/plan.md)
