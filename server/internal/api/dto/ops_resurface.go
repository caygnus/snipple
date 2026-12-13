package dto

import (
	"time"

	"github.com/google/uuid"
)

// CreateReminderInput is POST /v1/reminders; exactly one of days and due_at.
type CreateReminderInput struct {
	Body struct {
		ItemID uuid.UUID  `json:"item_id" format:"uuid"`
		Days   *int       `json:"days,omitempty" minimum:"1" maximum:"365"`
		DueAt  *time.Time `json:"due_at,omitempty"`
	}
}

// CreateReminderOutput is the new reminder: 201.
type CreateReminderOutput struct{ Body Reminder }

// ListRemindersInput is GET /v1/reminders.
type ListRemindersInput struct{}

// ListRemindersOutput is the unsent reminders, by due_at.
type ListRemindersOutput struct{ Body []Reminder }

// DeleteReminderInput is DELETE /v1/reminders/{id}.
type DeleteReminderInput struct {
	ID uuid.UUID `path:"id" format:"uuid"`
}

// DeleteReminderOutput is empty: 204.
type DeleteReminderOutput struct{}

// GetLatestDigestInput is GET /v1/digests/latest.
type GetLatestDigestInput struct{}

// GetLatestDigestOutput is the newest digest.
type GetLatestDigestOutput struct{ Body Digest }

// MarkDigestOpenedInput is POST /v1/digests/{id}/opened.
type MarkDigestOpenedInput struct {
	ID uuid.UUID `path:"id" format:"uuid"`
}

// MarkDigestOpenedOutput is empty: 204.
type MarkDigestOpenedOutput struct{}

// RegisterDeviceInput is POST /v1/devices (Android only; the web app has no push in v1).
type RegisterDeviceInput struct {
	Body struct {
		FCMToken string `json:"fcm_token" minLength:"1" maxLength:"4096"`
	}
}

// RegisterDeviceOutput is empty: 204.
type RegisterDeviceOutput struct{}

// UnregisterDeviceInput is DELETE /v1/devices.
type UnregisterDeviceInput struct {
	FCMToken string `query:"fcm_token" required:"true"`
}

// UnregisterDeviceOutput is empty: 204.
type UnregisterDeviceOutput struct{}
