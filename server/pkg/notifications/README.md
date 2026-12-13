# pkg/notifications

The push interface: `Recipient`, `Message`, `Outcome` and `Sender`. It imports no Snipple code.

Each channel is its own module: `notifications/fcm` (L6-07) and `notifications/telegram` (L3-03a). A module provides its concrete type (`*fcm.Sender`), never `notifications.Sender`; code that wants the interface asks for the concrete type and stores it as `notifications.Sender`.
