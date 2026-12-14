---
id: C-08b
title: "Google Play closed test"
lane: phase-c-integrate-ship
size_h: 2.0
waits_for: [C-08a]
blocks: []
features: []
split_from: C-08
---

# C-08b: Google Play closed test

## Why

New personal Play accounts need a 14-day closed test with 12+ testers before production, so the clock must start on day 2. This ticket writes the Play listing and data-safety answers, ships the first signed release to Play, and makes shared item links and Google sign-in work in the Play build. Owner: the Lane 4a owner.

## What it must do

- Publish a GitHub release tagged `android-v1.0.0`. Lane 4a's release workflow builds the signed AAB and APK and attaches the APK for sideloading:
  - versionName comes from the tag, versionCode from the run number;
  - the signing key and `google-services.json` come from Infisical.
- Write `docs/store/play-listing.md` (new). It holds:
  - app name "Snipple";
  - short description (≤ 80 characters) and full description (≤ 4,000 characters), both in `docs/brand/voice.md`'s voice;
  - category Productivity; contact email = the support address (open owner decision, as in C-08a); privacy policy URL;
  - target audience 18+; "contains ads: no";
  - the content-rating questionnaire answers (no violence, sexual content, profanity, drugs, gambling or user-to-user chat; shares no location).
- Store graphics in `docs/store/play/`:
  - the feature graphic exported to `feature-graphic.png` at 1024×500 from `docs/brand/store/feature-graphic.svg`;
  - 4 phone screenshots (Find, item, share sheet "Saved to Snipple", Folders), taken from a debug build against the hosted instance with the bench account (C-04a). No real user's data.
- Write `docs/store/play-data-safety.md` (new) with the answers listed in the plan, and enter them in the form so the two match.
- Before the release, `ANDROID_DEFAULT_SERVER_URL` (`https://<api-host>`) and `ANDROID_APP_LINK_HOST` (`<web-host>`) are set in Infisical `prod` `/android` (`docs/secrets.md`); the release build fails without them.
- Create the Play Console app and upload the AAB. Account-deletion URL `https://<domain>/delete-account`; privacy policy URL `https://<domain>/privacy`.
- Internal testing track first (installs within minutes, so the App Links and sign-in checks can run on day 2). Then a closed testing track with 12+ testers invited (team and friends). Production access only after 14 days.
- App Links (D41): copy the Play App Signing key's SHA-256 (Play Console → App integrity) into Infisical `SNIPPLE_ANDROID_CERT_SHA256`, next to the upload key's, and redeploy.
- Google sign-in in the Play build: in the Google Cloud project that holds the web client id, add an Android OAuth client for `com.caygnus.snipple` with the Play App Signing key's SHA-1. Add the same SHA-1 to the Firebase Android app. Credential Manager with the web client id still needs an Android client that matches the installed app's signature.
- On a phone with the Play build:
  - `https://<web-host>/app/items/<id>` tapped in a chat opens the app on that item;
  - Google sign-in works.

## Gives

- The `android-v1.0.0` GitHub release with the APK.
- `docs/store/play-listing.md`, `docs/store/play-data-safety.md`, `docs/store/play/feature-graphic.png` and `docs/store/play/screenshot-{1..4}.png`.
- A Play internal test and a closed test with its tester list.
- Both signing fingerprints in `SNIPPLE_ANDROID_CERT_SHA256`; the Play signing key's SHA-1 on an Android OAuth client and the Firebase app.

## Uses

- The release workflow and the upload key's SHA-256 from L4A-15.
- `/privacy` content from C-08a; `/delete-account` route.
- `/.well-known/assetlinks.json`; the deploy job and the bench account from C-04a; "Change an env value and redeploy" from C-01's `deploy/README.md`.
- `docs/brand/voice.md`, `docs/brand/store/feature-graphic.svg`.

## Out of scope

- Chrome and Firefox: C-08c. Dodo live: C-08d.
- Play production release: after the 14-day closed test, post day 2.

## Done when

- The closed test is submitted with its tester list, in review or published. Google's review can take longer than day 2; record the date.
- `adb shell pm get-app-links com.caygnus.snipple` on a phone with the internal-test build shows `<web-host>: verified`. This works only after the redeploy that carries the Play key, and once Android's verification has run.
- Google sign-in succeeds in that build.

## Read first

- Lane overview: [docs/plans/phase-c-integrate-ship.md](../../plans/phase-c-integrate-ship.md)
- Plan: [plan.md](plan.md)
- `docs/architecture.md`: Android app (`apps/android`, Kotlin + Jetpack Compose); Account deletion; Product analytics, errors and flags (PostHog); Decision log 31, 43
- `docs/plans/README.md`: Decisions taken D41
- `docs/roadmap.md`: Risks accepted with the 2-day target
- `docs/brand/voice.md`, `docs/brand/store/` (feature graphic)
