package dto

// CreateTelegramLinkCodeInput is POST /v1/telegram/link-code.
type CreateTelegramLinkCodeInput struct{}

// CreateTelegramLinkCodeOutput is an 8-character code valid for 15 minutes: 201.
type CreateTelegramLinkCodeOutput struct{ Body TelegramLinkCode }

// UnlinkTelegramInput is DELETE /v1/telegram/link.
type UnlinkTelegramInput struct{}

// UnlinkTelegramOutput is empty: 204.
type UnlinkTelegramOutput struct{}
