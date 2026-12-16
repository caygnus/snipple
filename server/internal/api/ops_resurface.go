package api

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

func CreateReminderOp() huma.Operation {
	return op("createReminder", http.MethodPost, "/v1/reminders", "resurface", "Remind me about an item",
		status(http.StatusCreated), errs("404, 422 `days_or_due_at`, 422 `invalid_due_at`", http.StatusNotFound))
}

func ListRemindersOp() huma.Operation {
	return op("listReminders", http.MethodGet, "/v1/reminders", "resurface", "List unsent reminders")
}

func DeleteReminderOp() huma.Operation {
	return op("deleteReminder", http.MethodDelete, "/v1/reminders/{id}", "resurface", "Archive a reminder",
		status(http.StatusNoContent), errs("404", http.StatusNotFound))
}

func GetLatestDigestOp() huma.Operation {
	return op("getLatestDigest", http.MethodGet, "/v1/digests/latest", "resurface", "Get the latest digest",
		errs("404", http.StatusNotFound))
}

func MarkDigestOpenedOp() huma.Operation {
	return op("markDigestOpened", http.MethodPost, "/v1/digests/{id}/opened", "resurface", "Mark a digest opened",
		status(http.StatusNoContent), errs("404", http.StatusNotFound))
}

func RegisterDeviceOp() huma.Operation {
	return op("registerDevice", http.MethodPost, "/v1/devices", "resurface", "Register a push token",
		status(http.StatusNoContent))
}

func UnregisterDeviceOp() huma.Operation {
	return op("unregisterDevice", http.MethodDelete, "/v1/devices", "resurface", "Drop a push token",
		status(http.StatusNoContent))
}

func registerResurface(api huma.API, h Handlers) {
	reg(api, CreateReminderOp(), h.CreateReminder)
	reg(api, ListRemindersOp(), h.ListReminders)
	reg(api, DeleteReminderOp(), h.DeleteReminder)
	reg(api, GetLatestDigestOp(), h.GetLatestDigest)
	reg(api, MarkDigestOpenedOp(), h.MarkDigestOpened)
	reg(api, RegisterDeviceOp(), h.RegisterDevice)
	reg(api, UnregisterDeviceOp(), h.UnregisterDevice)
}
