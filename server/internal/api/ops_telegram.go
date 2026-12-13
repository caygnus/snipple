package api

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

func CreateTelegramLinkCodeOp() huma.Operation {
	return op("createTelegramLinkCode", http.MethodPost, "/v1/telegram/link-code", "telegram", "Get a code to link Telegram",
		status(http.StatusCreated), errs("404 `telegram_disabled`", http.StatusNotFound))
}

func UnlinkTelegramOp() huma.Operation {
	return op("unlinkTelegram", http.MethodDelete, "/v1/telegram/link", "telegram", "Unlink Telegram",
		status(http.StatusNoContent))
}

func registerTelegram(api huma.API, h Handlers) {
	reg(api, CreateTelegramLinkCodeOp(), h.CreateTelegramLinkCode)
	reg(api, UnlinkTelegramOp(), h.UnlinkTelegram)
}
