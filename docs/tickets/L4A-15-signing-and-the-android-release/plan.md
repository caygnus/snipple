# L4A-15: Signing and the `android-release` workflow Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Signing and the `android-release` workflow

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-4a-android.md](../../plans/lane-4a-android.md) ("Global Constraints" apply to this ticket).

---

### L4A-15: Signing and the `android-release` workflow

Depends on: nothing · Blocks: L4A-17 · Size: 1 h · Features: —

Architecture decision 31. The workflow file is new; it lives in a shared directory, so the integration owner reviews it (Contract changes requested 1).

**Files** Create `.github/workflows/android-release.yml`, `apps/android/scripts/release-secrets.sh` (writes the keystore and `google-services.json` from env into `$RUNNER_TEMP` / `app/`); modify `apps/android/app/build.gradle.kts` (signing config `upload` from Gradle properties `snipple.signing.storeFile`, `.storePassword`, `.keyAlias`, `.keyPassword`, used for `release` when present; task `requireSigning` failing `assembleRelease`/`bundleRelease` when `-Psnipple.requireSigning=true` and the config is missing, so CI never ships a debug-signed APK).

Workflow:
- `on: release: types: [published]`; job `if: startsWith(github.event.release.tag_name, 'android-v')`; `permissions: contents: write`.
- Steps: checkout; `jdx/mise-action` (JDK); Infisical CLI login with GitHub OIDC (`infisical login --method=oidc-auth`, the job needs `id-token: write`; no client secret is stored); `infisical run --env=prod --path=/android -- ./scripts/release-secrets.sh` (secrets `ANDROID_KEYSTORE_BASE64`, `ANDROID_KEYSTORE_PASSWORD`, `ANDROID_KEY_ALIAS`, `ANDROID_KEY_PASSWORD`, `ANDROID_GOOGLE_SERVICES_JSON`, `ANDROID_GOOGLE_WEB_CLIENT_ID`, `ANDROID_DEFAULT_SERVER_URL`, `ANDROID_APP_LINK_HOST`); `VERSION="${TAG#android-v}"`; `infisical run … -- ./gradlew testReleaseUnitTest assembleRelease bundleRelease -Psnipple.versionName=$VERSION -Psnipple.versionCode=${{ github.run_number }} -Psnipple.requireSigning=true -Psnipple.signing.storeFile=$RUNNER_TEMP/upload.jks …`; `apksigner verify app/build/outputs/apk/release/app-release.apk`; `gh release upload "$TAG" app/build/outputs/apk/release/app-release.apk#snipple-$VERSION.apk`; `actions/upload-artifact` for `app/build/outputs/bundle/release/app-release.aab` named `snipple-$VERSION-aab`.
- Secrets never echoed; the keystore file is deleted in an `if: always()` step.
- The two config keys go to Gradle as `-Psnipple.defaultServerUrl` and `-Psnipple.appLinkHost`; `requireSigning` also fails the release build when either is missing or a placeholder (`localhost`, `example`, `<api-host>`, `<web-host>`). Check locally: `assembleRelease` with the signing properties but without the two fails naming the missing one; with throwaway values it succeeds.

- [ ] Step 1: Local check with a throwaway keystore (`keytool -genkeypair -keystore /tmp/test.jks …`): `./gradlew assembleRelease -Psnipple.requireSigning=true` without signing properties → FAIL naming `snipple.signing.storeFile`; with them → `BUILD SUCCESSFUL` and `apksigner verify --print-certs` shows the throwaway certificate.
- [ ] Step 2: R8 check: install that release APK; sign in, open an item, share a link (R8 strips what serialization needs; kotlinx-serialization ships its rules, add `-keep` lines only for what fails).
- [ ] Step 3: Write the workflow; publish a **prerelease** `android-v0.9.0-rc1` on the repo → the run is green, the release has `snipple-0.9.0-rc1.apk`, the run has the AAB artifact. Delete the prerelease afterwards.

**Done when:** the `android-v0.9.0-rc1` run is green with the APK attached and `apksigner verify --print-certs snipple-0.9.0-rc1.apk` shows the upload key's SHA-256 from Infisical, and that SHA-256 is stored in Infisical prod as `SNIPPLE_ANDROID_CERT_SHA256` for the api's `assetlinks.json` (D41; C-08 adds the Play App Signing key).
