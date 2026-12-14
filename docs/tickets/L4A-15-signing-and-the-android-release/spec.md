---
id: L4A-15
title: "Signing and the `android-release` workflow"
lane: lane-4a-android
size_h: 1.0
waits_for: []
blocks: [L4A-17]
features: []
---

# L4A-15: Signing and the `android-release` workflow

## Why

People install a signed APK, and Play needs a signed AAB. Release builds are slow and need the signing key, so they run only when an `android-v*` GitHub release is published (architecture decision 31), never on every push.

## What it must do

- Signing config `upload` from Gradle properties `snipple.signing.storeFile`, `.storePassword`, `.keyAlias`, `.keyPassword`, used for `release` when present.
- With `-Psnipple.requireSigning=true` and no signing config, `assembleRelease`/`bundleRelease` fail naming `snipple.signing.storeFile`, so CI never ships a debug-signed APK.
- `scripts/release-secrets.sh` writes the keystore and `google-services.json` from env.
- Workflow `.github/workflows/android-release.yml`: on a published release whose tag starts with `android-v`; `permissions: contents: write`.
- Steps: checkout; mise (JDK); Infisical login with the CI machine identity; secrets from Infisical `prod` path `/android`; `VERSION` = tag minus `android-v`; `versionCode` = run number; `testReleaseUnitTest assembleRelease bundleRelease`; `apksigner verify`; upload `snipple-$VERSION.apk` to the release; AAB as an artifact `snipple-$VERSION-aab`.
- Secrets are never echoed; the keystore file is deleted in an `if: always()` step.
- The workflow passes `ANDROID_DEFAULT_SERVER_URL` and `ANDROID_APP_LINK_HOST` to Gradle as `snipple.defaultServerUrl` and `snipple.appLinkHost`. With `requireSigning=true` the release build fails when either is missing, empty or a placeholder (`localhost`, `example`, `<api-host>`, `<web-host>`), so a placeholder never ships. Debug builds keep the defaults.
- R8 check: the release APK signs in, opens an item and shares a link; add `-keep` lines only for what fails.
- A prerelease `android-v0.9.0-rc1` run is green, then the prerelease is deleted.
- The upload key's SHA-256 is stored in Infisical prod as `SNIPPLE_ANDROID_CERT_SHA256` for `assetlinks.json` (D41).

## Gives

- `.github/workflows/android-release.yml`, `apps/android/scripts/release-secrets.sh`, the `upload` signing config and `requireSigning` task.
- `SNIPPLE_ANDROID_CERT_SHA256` in Infisical prod.

## Uses

- The Gradle project and `versionName`/`versionCode` properties.
- GitHub OIDC login to Infisical (`id-token: write`, the `INFISICAL_PROJECT_ID` and identity-id variables; no stored client secret, `docs/secrets.md`) and the eight `ANDROID_*` keys in Infisical `prod` `/android` (six signing and Firebase values, plus `ANDROID_DEFAULT_SERVER_URL` and `ANDROID_APP_LINK_HOST`) (user, before hour 0).

## Out of scope

- Play App Signing key, Play closed test and `android-v1.0.0`: C-08. Push CI runs no Android build.

## Done when

the `android-v0.9.0-rc1` run is green with the APK attached and `apksigner verify --print-certs snipple-0.9.0-rc1.apk` shows the upload key's SHA-256 from Infisical, and that SHA-256 is stored in Infisical prod as `SNIPPLE_ANDROID_CERT_SHA256` for the api's `assetlinks.json` (D41; C-08 adds the Play App Signing key).

## Read first

- Lane overview: [docs/plans/lane-4a-android.md](../../plans/lane-4a-android.md)
- Plan: [plan.md](plan.md)
- Lane 4a "Contract changes requested" (the workflow file is shared; the integration owner merges it).
- `docs/architecture.md`: "Deployment", "Infrastructure and operations"; decisions 31, 43.
- `docs/plans/README.md`: D41.
