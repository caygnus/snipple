package dto

import (
	"reflect"
	"time"

	"github.com/danielgtaylor/huma/v2"

	ierr "github.com/omkar273/snipple/server/internal/errors"
)

type Page struct {
	Cursor string `query:"cursor" doc:"next_cursor of the previous page."`
	Limit  int    `query:"limit" default:"30" minimum:"1" maximum:"100"`
}

type Optional[T any] struct {
	Value T
	IsSet bool
}

func (o *Optional[T]) Receiver() reflect.Value { return reflect.ValueOf(&o.Value).Elem() }

func (o *Optional[T]) OnParamSet(isSet bool, _ any) { o.IsSet = isSet }

func (Optional[T]) Schema(r huma.Registry) *huma.Schema {
	return huma.SchemaFromType(r, reflect.TypeFor[T]())
}

type CreateReminderRequest struct {
	ItemID ItemID     `json:"item_id"`
	Days   *int       `json:"days,omitempty" minimum:"1" maximum:"365"`
	DueAt  *time.Time `json:"due_at,omitempty"`
}

const maxDueIn = 366 * 24 * time.Hour

func (r *CreateReminderRequest) Validate() error {
	if (r.Days == nil) == (r.DueAt == nil) {
		return ierr.New(ierr.CodeDaysOrDueAt, "give exactly one of days or due_at")
	}

	if now := time.Now(); r.DueAt != nil && (!r.DueAt.After(now) || r.DueAt.After(now.Add(maxDueIn))) {
		return ierr.New(ierr.CodeInvalidDueAt, "due_at must be in the future and within 366 days")
	}

	return nil
}

type CreateReminderInput struct{ Body CreateReminderRequest }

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

type RegisterDeviceRequest struct {
	FCMToken string `json:"fcm_token" minLength:"1" maxLength:"4096"`
}

type RegisterDeviceInput struct{ Body RegisterDeviceRequest }

type RegisterDeviceOutput struct{}

type UnregisterDeviceInput struct {
	FCMToken string `query:"fcm_token" required:"true"`
}

type UnregisterDeviceOutput struct{}

type GetConfigInput struct{}

type GetConfigOutput struct{ Body ServerConfig }

type GetMeInput struct{}

type GetMeOutput struct{ Body Me }

type UpdateDigestRequest struct {
	Enabled *bool `json:"enabled,omitempty"`
	Day     *int  `json:"day,omitempty" minimum:"0" maximum:"6"`
	Hour    *int  `json:"hour,omitempty" minimum:"0" maximum:"23"`
}

type UpdateMeRequest struct {
	Timezone       *string              `json:"timezone,omitempty" doc:"An IANA zone."`
	Digest         *UpdateDigestRequest `json:"digest,omitempty"`
	ShareUsageData *bool                `json:"share_usage_data,omitempty"`
	AutoFile       *bool                `json:"auto_file,omitempty"`
}

func (r *UpdateMeRequest) Validate() error {
	if r.Timezone == nil {
		return nil
	}

	if _, err := time.LoadLocation(*r.Timezone); err != nil || *r.Timezone == "" || *r.Timezone == "Local" {
		return ierr.New(ierr.CodeBadTimezone, "timezone must be an IANA zone such as Asia/Kolkata")
	}

	return nil
}

type UpdateMeInput struct{ Body UpdateMeRequest }

type UpdateMeOutput struct{ Body Me }

type DeleteMeInput struct {
	Body struct {
		Confirm string `json:"confirm" enum:"DELETE"`
	}
}

type DeleteMeOutput struct{}

type ExportDataInput struct {
	Format string `query:"format" enum:"json,csv" required:"true"`
}

type ExportDataOutput = huma.StreamResponse

type ListPlatformsInput struct{}

type ListPlatformsOutput struct{ Body []PlatformInfo }

type CreateImportForm struct {
	File     huma.FormFile `form:"file" required:"true" doc:"At most 100 MB: .zip, .json, .ndjson or .csv."`
	Platform string        `form:"platform" required:"false" pattern:"^[a-z0-9][a-z0-9-]{0,39}$" doc:"A slug; detected when absent."`
}

type CreateImportInput struct {
	RawBody huma.MultipartFormFiles[CreateImportForm]
}

type CreateImportOutput struct{ Body Import }

type ListImportsInput struct{}

type ListImportsOutput struct{ Body []Import }

type GetImportInput struct {
	ID ImportID `path:"id"`
}

type GetImportOutput struct{ Body Import }

type CreateCheckoutSessionInput struct{}

type CreateCheckoutSessionOutput struct{ Body UrlResponse }

type CreatePortalSessionInput struct{}

type CreatePortalSessionOutput struct{ Body UrlResponse }

type DodoWebhookInput struct {
	WebhookID        string `header:"webhook-id"`
	WebhookTimestamp string `header:"webhook-timestamp"`
	WebhookSignature string `header:"webhook-signature"`
	RawBody          []byte
}

type DodoWebhookOutput struct{}

type JoinWaitlistRequest struct {
	Email   string `json:"email" format:"email" maxLength:"320" doc:"Where to send word when the iPhone app is ready."`
	Website string `json:"website,omitempty" maxLength:"200" doc:"Leave empty. A filled value marks a bot and is dropped."`
}

type JoinWaitlistInput struct{ Body JoinWaitlistRequest }

type JoinWaitlistOutput struct{}

type CreateTelegramLinkCodeInput struct{}

type CreateTelegramLinkCodeOutput struct{ Body TelegramLinkCode }

type UnlinkTelegramInput struct{}

type UnlinkTelegramOutput struct{}
