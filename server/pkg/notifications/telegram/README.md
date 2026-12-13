# pkg/notifications/telegram

Sends one plain-text message through the Telegram Bot API (`sendMessage`). It implements `notifications.Sender`, imports only `pkg/notifications`, the stdlib, `go-telegram/bot` and `fx`, and knows nothing about Snipple. It doesn't log.

- `telegram.Config{Token, ServerURL}`. The caller supplies it. An empty `Token` makes `New` return a disabled sender: `Enabled()` is false and `Send` returns `(failed, ErrDisabled)` without a call. An empty `ServerURL` means `https://api.telegram.org`. `New` never touches the network (`WithSkipGetMe`).
- `Send` needs `to.Channel == "telegram"` and an int64 chat id in `to.Address`; otherwise it returns `failed` and sends nothing.
- The text is `Title + "\n\n" + Body`, or `Body` with no title, cut by `CapText` to `MaxText` (4000) UTF-16 units without splitting a rune. `parse_mode` is never set. `Data`, `AndroidChannel` and `ID` are ignored.
- Outcomes: success is `delivered`; a 403 is `gone` (nil error); anything else is `failed` with an error whose text has the token replaced by `<token>`.
- `Module()` provides `*telegram.Sender`, never `notifications.Sender`. `internal/app/services.go` provides the `Config`.
- `telegramtest.New(t, token)` is a fake Bot API (`QueueUpdates`, `FailNext`, `HoldPolls`, `PollsCancelled`, `Sent`, `Calls`, `URL`) for other packages' tests.

Tests need no database: `cd server && go test ./pkg/notifications/telegram/...`.
