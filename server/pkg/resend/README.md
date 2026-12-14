# pkg/resend

Adds an email address to a [Resend](https://resend.com) segment. It imports only the stdlib and `fx`, knows nothing about Snipple, and doesn't log.

- `resend.Config{APIKey, ServerURL}`. The caller supplies it. An empty `APIKey` makes a disabled client: `Enabled()` is false and `AddToSegment` returns `ErrDisabled` without a call. An empty `ServerURL` means `https://api.resend.com`.
- `AddToSegment(ctx, email, segmentID)` creates the contact with `POST /contacts` and `"segments": [{"id": segmentID}]`. When Resend answers 409 or 422 (the contact may already exist), it adds the existing contact with `POST /contacts/{email}/segments/{segmentID}`. Any other answer of 400 or more is an `ErrRequest`, with the key never in the error text.
- Requests time out after 10 seconds.
- `Module()` provides `*resend.Client`. `internal/app/services.go` provides the `Config`.
