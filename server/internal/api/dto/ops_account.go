package dto

import (
	"github.com/danielgtaylor/huma/v2"
)

// GetConfigInput is GET /v1/config.
type GetConfigInput struct{}

// GetConfigOutput is what a client needs before it signs in.
type GetConfigOutput struct{ Body ServerConfig }

// GetMeInput is GET /v1/me.
type GetMeInput struct{}

// GetMeOutput is the signed-in user.
type GetMeOutput struct{ Body Me }

// UpdateMeInput is PATCH /v1/me; every field is optional.
type UpdateMeInput struct {
	Body struct {
		Timezone *string `json:"timezone,omitempty" doc:"An IANA zone."`
		Digest   *struct {
			Enabled *bool `json:"enabled,omitempty"`
			Day     *int  `json:"day,omitempty" minimum:"0" maximum:"6"`
			Hour    *int  `json:"hour,omitempty" minimum:"0" maximum:"23"`
		} `json:"digest,omitempty"`
		ShareUsageData *bool `json:"share_usage_data,omitempty"`
		AutoFile       *bool `json:"auto_file,omitempty"`
	}
}

// UpdateMeOutput is the updated user.
type UpdateMeOutput struct{ Body Me }

// DeleteMeInput is POST /v1/me/delete.
type DeleteMeInput struct {
	Body struct {
		Confirm string `json:"confirm" enum:"DELETE"`
	}
}

// DeleteMeOutput is empty: 204.
type DeleteMeOutput struct{}

// ExportDataInput is GET /v1/export.
type ExportDataInput struct {
	Format string `query:"format" enum:"json,csv" required:"true"`
}

// ExportDataOutput streams the file with Content-Disposition: attachment.
type ExportDataOutput = huma.StreamResponse
