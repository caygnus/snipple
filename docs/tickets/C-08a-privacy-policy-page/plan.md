# C-08a: Privacy policy page Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Privacy policy page (split from C-08: Store submissions and Dodo live)

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/phase-c-integrate-ship.md](../../plans/phase-c-integrate-ship.md) ("Global Constraints" apply to this ticket).

---

### C-08a: Privacy policy page

Split from C-08 · Depends on: C-04a (hosted instance and deploy job live; C-02 before it) · Blocks: C-08b, C-08c · Size: 0.5 h · Owner: Lane 4b owner

**Files:** Modify: `apps/web/src/modules/legal/privacy-page.svelte` (L4B-10's placeholder), rendered inside `legal-article.svelte`. The change goes by PR to `main` and deploys through C-04a's job.

- [ ] **Step 1: Write the policy** (voice: `docs/brand/voice.md`; company: Caygnus Tech Pvt. Ltd., `docs/brand/strategy.md`). Sections:
  1. **What we store:**
     - links, captions, page text, transcripts, on-screen text, summaries, tags, notes and folders;
     - the account email;
     - the Telegram chat id if linked; device push tokens.
     No media files are kept: audio and frames sit on the server only while an item is processed and are deleted after it, and a sweep removes leftovers within 24 hours (L2-14 `media_sweep`).
  2. **Who processes it:**
     - Supabase (database, sign-in);
     - Google (sign-in, if chosen);
     - Vercel AI Gateway and its model providers (Anthropic, Voyage AI, OpenAI transcription);
     - Dodo Payments (merchant of record for the paid plan);
     - Firebase Cloud Messaging (push);
     - Telegram (if linked);
     - PostHog: product analytics and error reports, EU project, tied to a random user id; page views, taps and errors; no cookies, no content; switch in Settings → "Share usage data";
     - Cloudflare R2 (encrypted nightly backups);
     - the VPS host named in `deploy/README.md` "Host".
  3. **How long:**
     - content is kept until the user deletes it or the account;
     - account deletion erases the account and every row at once;
     - nightly backups that still hold them are deleted within 30 days (D33, C-04c).
  4. **Your controls:**
     - export JSON and CSV in Settings;
     - delete the account in the apps or at `https://<domain>/app/delete-account`;
     - turn analytics off with "Share usage data".
  5. **Contact:** the support address the owner chose (open decision, Phase C overview). Don't merge without it.
  Keep the processor list the same as `apps/extension/store/privacy.md` (L5-09).
- [ ] **Step 2:** Run `cd apps/web && bun run check-types && bun run build`. `grep -c PostHog build/privacy.html` (or `build/privacy/index.html`, whichever the prerender writes) prints 1 or more, and `grep -c "published with the first release" <same file>` prints 0.
- [ ] **Step 3:** Open the PR to `main`, merge it, and wait for `deploy.yml` to go green.

**Done when:** after the deploy, `curl -s https://<domain>/app/privacy | grep -o -e PostHog -e Cloudflare -e 'Dodo Payments' | sort -u | wc -l` prints 3, `curl -s https://<domain>/app/privacy | grep -c "published with the first release"` prints 0, and the page shows what is stored, every processor in Step 1, retention, export and deletion, and the contact address.
