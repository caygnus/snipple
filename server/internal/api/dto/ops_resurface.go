package dto

import (
	"time"
)

// CreateReminderInput is POST /v1/reminders; exactly one of days and due_at.
type CreateReminderInput struct {
	Body struct {
		ItemID ItemID     `json:"item_id"`
		Days   *int       `json:"days,omitempty" minimum:"1" maximum:"365"`
		DueAt  *time.Time `json:"due_at,omitempty"`
	}
}

type CreateReminderOutput struct{ Body Reminder }

type ListRemindersInput struct{}

type ListRemindersOutput struct{ Body []Reminder }

type DeleteReminderInput struct {
	ID ReminderID `path:"id"`
}

type DeleteReminderOutput struct{}

type GetLatestDigestInput struct{}

type GetLatestDigestOutput struct{ Body Digest }

type MarkDigestOpenedInput struct {
	ID DigestID `path:"id"`
}

type MarkDigestOpenedOutput struct{}

// RegisterDeviceInput is POST /v1/devices (Android only; the web app has no push in v1).
type RegisterDeviceInput struct {
	Body struct {
		FCMToken string `json:"fcm_token" minLength:"1" maxLength:"4096"`
	}
}

type RegisterDeviceOutput struct{}

type UnregisterDeviceInput struct {
	FCMToken string `query:"fcm_token" required:"true"`
}

type UnregisterDeviceOutput struct{}
