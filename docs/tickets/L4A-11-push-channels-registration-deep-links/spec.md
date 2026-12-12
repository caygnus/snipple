---
id: L4A-11
title: "Push: channels, registration, deep links"
lane: lane-4a-android
size_h: 1.25
waits_for: [L4A-03, L4A-10]
blocks: [L4A-12, L4A-13a, L4A-16]
features: [F13]
---

# L4A-11: Push: channels, registration, deep links

## Why

Digests and reminders reach people as push notifications, and a tap must open the right save even when the app was killed. This ticket registers the phone for FCM, shows messages in the `digest` and `reminders` channels, and routes taps.

## What it must do

- Two channels, `digest` and `reminders`, created at app start: this ticket adds `services.pushTray.channels()` to `SnippleApplication.onCreate` (L4A-01 leaves it out); muting one keeps the other.
- `Channels.of`: `channel_id` wins, else `kind`, else the link target, else `reminders`.
- `PushMessage.from` keeps `link`, `notification_id` and `kind` (`digest` | `reminder`; anything else → null, still shown). A foreign link becomes `snipple://` (Home). No title and body → null.
- `PushService.handleIntent` builds the notification itself; the tap intent is `ACTION_VIEW` with the `snipple://` link plus from-push and notification-id extras. `MainActivity` routes `LinkIntent` to the item or digest.
- Register (`POST /v1/devices` `{"fcm_token": ...}`) only when `push_enabled`, Firebase is set up (`google-services.json` present) and notifications are allowed: after sign-in, after the permission answer, on a new token while signed in, and on foreground if the token changed.
- Sign-out unregisters first (`DELETE /v1/devices?fcm_token=...`), then logs out of Supabase.
- Ask for notification permission (Android 13+) after the first successful save, not at first open, with the reason on screen first ("Get your weekly 5 and the reminders you set"). Declining is remembered; You → Notifications can ask again.
- Debug builds have a Settings row "Copy FCM token"; the token is never logged.

## Gives

- `PushKind`, `PushMessage.from`, `Channels` (`DIGEST`, `REMINDERS`, `of`).
- `PushRegistration` (`signedIn`, `tokenChanged`, `unregister`, `forget`), `PushApi` (`registerDevice`, `unregisterDevice`), `PushService`, `PushTray`, `NotificationPermission`.
- The `beforeSignOut` hook for `AuthRepository` (`{ push.unregister() }`); `forget()` for account deletion (L4A-13).

## Uses

- `LinkTarget`, `LinkIntent`, `AuthRepository`, `ServerConfig.push_enabled` from L4A-03.
- The digest screen and route from L4A-10; the item route from L4A-06a/L4A-07.
- The first successful save from L4A-04a (permission timing).

## Out of scope

- Sending pushes: Lane 6 (L6-07, L6-08, L6-09). The notification settings rows in You: L4A-13.

## Done when

the Step 2 command passes and Step 5 works on a real phone.

## Read first

- Lane overview: [docs/plans/lane-4a-android.md](../../plans/lane-4a-android.md)
- Plan: [plan.md](plan.md)
- Lane 4a "Global Constraints" (push payload, channels) and "Review Focus" item 2 (tap while killed).
- `docs/architecture.md`: "Push notifications"; decision 20. `docs/plans/phase-a-foundation.md` "Push payload".
- `docs/plans/README.md`: D47.
- `docs/brand/journeys.md` (J7), `docs/brand/voice.md` ("Tone rules").
