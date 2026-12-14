# C-08b: Google Play closed test Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Google Play closed test (split from C-08: Store submissions and Dodo live)

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/phase-c-integrate-ship.md](../../plans/phase-c-integrate-ship.md) ("Global Constraints" apply to this ticket).

---

### C-08b: Google Play closed test

Split from C-08 · Depends on: C-08a (privacy policy URL live; C-04a's deletion URL and deploy job before it) · Blocks: nothing · Size: 2 h (was 1.25 h; +0.75 h for the listing text, screenshots, data-safety file and the sign-in fingerprint, which no earlier ticket provides) · Owner: Lane 4a owner

**Files:** Create: `docs/store/play-listing.md`, `docs/store/play-data-safety.md`, `docs/store/play/feature-graphic.png`, `docs/store/play/screenshot-1.png` … `screenshot-4.png`.

- [ ] **Step 1: Listing.** Write `docs/store/play-listing.md`:
  - App name "Snipple".
  - Short description (≤ 80 characters) and full description (≤ 4,000 characters) in `docs/brand/voice.md`'s voice. The full description covers: save from the share sheet, Telegram and the browser; find by describing what you remember; Folders; reminders and the weekly digest; export and delete any time; no social logins.
  - Category: Productivity. Tags: none.
  - Contact email: the support address (open owner decision, as in C-08a). Website: `https://snipple.caygnus.com`.
  - Privacy policy: `https://<web-host>/app/privacy`.
  - Target audience: 18 and over. Ads: no. App access: all features need sign-in. Reviewer test account: the owner enters it in Play Console only, never in git.
  - Content rating (IARC): category "Utility, Productivity, Communication or Other". Answers no to violence, sexuality, language, controlled substances and gambling. Users don't interact with each other in the app, and it shares no location. Public folder links are read-only pages.
  Graphics:
  - `rsvg-convert -w 1024 -h 500 docs/brand/store/feature-graphic.svg -o docs/store/play/feature-graphic.png`.
  - 4 phone screenshots (1080×2400 PNG) from a debug build signed in as the bench account (C-04a) on the hosted instance: Find with results, an item, the share sheet's "Saved to Snipple", Folders. They show no real user's data.
- [ ] **Step 2: Data safety.** Write `docs/store/play-data-safety.md` with exactly these answers, then enter them in Play Console → App content → Data safety:
  - Collects or shares user data: **yes**. Encrypted in transit: **yes**. Users can request deletion: **yes** (in-app, and `https://<web-host>/app/delete-account`).
  - Data shared with third parties: **none**. Supabase, the AI Gateway and model providers, Firebase, PostHog, Dodo and Cloudflare act as service providers on our behalf, which Play does not count as sharing.
  - Collected, by type:

  | Type | Purpose | Required? |
  |---|---|---|
  | Personal info → Email address | Account management, app functionality | Required |
  | Personal info → User IDs | Account management, analytics | Required |
  | App activity → Other user-generated content (saved links, notes, folders) | App functionality | Required |
  | App activity → App interactions | Analytics | Optional ("Share usage data" off) |
  | App info and performance → Crash logs, Diagnostics | Analytics | Optional ("Share usage data" off) |
  | Device or other IDs (FCM token) | App functionality (push) | Optional (notifications off) |
  | Financial info → Purchase history (plan and subscription status only; card data stays with Dodo) | App functionality | Required for paid users |

  - Not collected: location, contacts, photos and videos (media is processed and deleted, C-08a), audio files, health, messages, web browsing history.
- [ ] **Step 3: Release.** Publish a GitHub release tagged `android-v1.0.0` (architecture decision 31). Lane 4a's release workflow builds the signed AAB and APK and attaches the APK to the release for sideloading:
  - versionName comes from the tag, versionCode from the run number;
  - the signing key, `google-services.json`, the API origin (`ANDROID_DEFAULT_SERVER_URL`) and the web host for App Links (`ANDROID_APP_LINK_HOST`) come from Infisical `prod` `/android`; set both before publishing, or the build fails.
  Then in Play Console:
  - Create the app "Snipple" (`com.caygnus.snipple`, free) and enter the listing, graphics, content rating, data safety, and account-deletion URL `https://<web-host>/app/delete-account`.
  - Upload the AAB to the **internal testing** track, with the team as testers.
  - Promote the same release to a **closed testing** track with 12+ testers invited (team and friends). Production access only after 14 days.
- [ ] **Step 4: App Links** (D41). Copy the Play App Signing key's SHA-256 (Play Console → Test and release → App integrity → App signing) into Infisical `SNIPPLE_ANDROID_CERT_SHA256`, comma-separated after the upload key's. Redeploy ("Change an env value and redeploy", `deploy/README.md`). Then `curl -s https://<web-host>/.well-known/assetlinks.json` lists both fingerprints.
- [ ] **Step 5: Google sign-in in the Play build.**
  1. In the Google Cloud project that owns the web client id: APIs & Services → Credentials → Create OAuth client ID → Android, package `com.caygnus.snipple`, SHA-1 = the Play App Signing key's SHA-1 (same App integrity page).
  2. In Firebase → Project settings → the Android app, add the same SHA-1.
  Credential Manager's Google option passes the web client id, but Google still checks that an Android client matches the installed app's signature.
- [ ] **Step 6: Check on a phone** with the internal-test build from Play:
  - `adb shell pm verify-app-links --re-verify com.caygnus.snipple`, then `adb shell pm get-app-links com.caygnus.snipple` → `<web-host>: verified`;
  - tapping `https://<web-host>/app/items/<id>` in a chat opens the app on that item;
  - "Continue with Google" signs in.

**Done when:**
- The closed test is submitted with its tester list, in review or published; record the date, since Google's review can outlast day 2.
- Step 6's `pm get-app-links` shows `<web-host>: verified`.
- Google sign-in succeeds in the Play build.
