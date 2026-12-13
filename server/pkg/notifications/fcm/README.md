# pkg/notifications/fcm

Sends one push through Firebase Cloud Messaging HTTP v1 straight from our server (decision 20). It implements `notifications.Sender`, imports only `pkg/notifications`, the stdlib and `golang.org/x/oauth2`, and knows nothing about digests or items. It doesn't log.

- `fcm.Config{ProjectID, ServiceAccountJSON, BaseURL, Timeout, HTTPClient}`. The caller supplies it. An empty `ProjectID` makes `New` return `(nil, nil)`: push is off. A set `HTTPClient` is used as is and no Google credentials are built. Otherwise `ServiceAccountJSON` must be valid, or `New` fails at start. The access token is fetched on the first send.
- `Send` needs `to.Channel == "fcm"` and posts to `<BaseURL>/v1/projects/<ProjectID>/messages:send`, under a `Timeout` context (default 10 s).
- `m.ID` becomes the Android notification `tag`, so a repeated send replaces the shown notification. A title over 65 runes is cut to 64 plus `…`; a body over 200 to 199 plus `…`.
- Outcomes: 200 is `delivered`. 404, `UNREGISTERED`, or a 400 `INVALID_ARGUMENT` mentioning `registration token` is `gone` (nil error). Every other response or a transport error is `failed` with an error naming the HTTP and FCM status, never the token.
- `Module()` provides `*fcm.Sender`, never `notifications.Sender`.
