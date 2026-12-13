---
id: L6-07
title: "`pkg/notifications/fcm` block"
lane: lane-6-find-resurface
size_h: 1.5
waits_for: [A-GATE]
blocks: [L6-08b]
features: [F13]
---

# L6-07: `pkg/notifications/fcm` block

## Why

Digests and reminders reach Android phones through Firebase Cloud Messaging, sent straight from our server with no relay (decision 20). This ticket builds the generic sender block that posts one FCM HTTP v1 message and reports whether it was delivered, whether the token is dead, or whether it failed.

## What it must do

- Implements Phase A's `notifications.Sender`. Imports only `pkg/notifications`, the stdlib and `golang.org/x/oauth2`. Knows nothing about digests or items; doesn't log.
- `New`: empty `ProjectID` → `(nil, nil)` (push off). `HTTPClient` set → used as is, no Google credentials built (`ServiceAccountJSON` ignored). Otherwise builds Google credentials with scope `https://www.googleapis.com/auth/firebase.messaging` and an `oauth2` client; every send runs under a `Timeout` context (default 10 s) whichever client is used; empty or bad JSON → error at start. Takes no context; the token is fetched on first send. The caller passes an empty `ProjectID` when it has no service account (L6-08b does this in api mode).
- `Send` requires `to.Channel == "fcm"` (else error) and posts to `<BaseURL>/v1/projects/<ProjectID>/messages:send` with the JSON body in the plan: `notification {title, body}`, `android {priority: "high", notification {channel_id, tag: m.ID}}`, `data`.
- `tag = m.ID`, so a repeated send replaces the shown notification. A title over 65 runes becomes its first 64 runes + `…` (65 in all); a body over 200 runes becomes its first 199 + `…`.
- Outcomes:
  - 200 → `delivered`;
  - 404, or `errorCode == "UNREGISTERED"` → `gone`;
  - 400 `INVALID_ARGUMENT` whose message contains `registration token` → `gone`;
  - anything else (other 400s, 401, 403, 429, 5xx, transport errors) → `failed`, with an error naming the HTTP and FCM status, never the token.
- README for the block.
- Tests: `TestPayloadGolden`, `TestOutcomes`, `TestInvalidMessageIsNotGone`, `TestTimeout`, `TestDisabledWhenNoProject`, `TestNewNeedsCredentials`, `TestRejectsOtherChannel`.

## Gives

- `fcm.Config{ProjectID, ServiceAccountJSON, BaseURL, Timeout, HTTPClient}`
- `func New(cfg Config) (*Sender, error)`
- `func (s *Sender) Send(ctx context.Context, to notifications.Recipient, m notifications.Message) (notifications.Outcome, error)`
- `func Module() fx.Option { return fx.Module("notifications/fcm", fx.Provide(New)) }`, providing `*fcm.Sender` (never `notifications.Sender`).
- `server/pkg/notifications/fcm/README.md`

## Uses

- `pkg/notifications` (`Sender`, `Recipient`, `Message`, `Outcome`) and the `notifications/fcm` skeleton module listed in api and worker modes, from A-07.
- The depguard rule from A-01.

## Out of scope

- Which devices to send to, the push payload's deep links, and archiving `gone` devices: L6-08b.
- Telegram sending: Lane 3 (`pkg/notifications/telegram`, L3-03a).
- Real delivery on a phone: C-03.

## Done when

`cd server && go test ./pkg/notifications/fcm/ -count=1 && golangci-lint run ./pkg/notifications/...` → `ok` and no issues.

## Read first

- Lane overview: [docs/plans/lane-6-find-resurface.md](../../plans/lane-6-find-resurface.md) ("Review Focus" 4)
- Plan: [plan.md](plan.md)
- [docs/architecture.md](../../architecture.md): "Push notifications", "Blocks and layers"; decisions 20, 33.
- [docs/plans/phase-a-foundation.md](../../plans/phase-a-foundation.md): "Block and package ownership", "Item lifecycle contract (Lanes 1, 2, 3, 6, 7 build against this)" (Push payload).
