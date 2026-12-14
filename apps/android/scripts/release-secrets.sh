#!/usr/bin/env bash
set -euo pipefail

: "${RUNNER_TEMP:?}"
: "${ANDROID_KEYSTORE_BASE64:?set ANDROID_KEYSTORE_BASE64 in Infisical prod /android}"
: "${ANDROID_GOOGLE_SERVICES_JSON:?set ANDROID_GOOGLE_SERVICES_JSON in Infisical prod /android}"
: "${ANDROID_DEFAULT_SERVER_URL:?set ANDROID_DEFAULT_SERVER_URL in Infisical prod /android}"
: "${ANDROID_APP_LINK_HOST:?set ANDROID_APP_LINK_HOST in Infisical prod /android}"

umask 077
printf '%s' "$ANDROID_KEYSTORE_BASE64" | base64 --decode > "$RUNNER_TEMP/upload.jks"
printf '%s' "$ANDROID_GOOGLE_SERVICES_JSON" > "$(dirname "$0")/../app/google-services.json"
