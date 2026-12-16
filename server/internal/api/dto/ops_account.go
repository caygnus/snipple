package dto

import (
	"github.com/danielgtaylor/huma/v2"
)

type GetConfigInput struct{}

type GetConfigOutput struct{ Body ServerConfig }

type GetMeInput struct{}

type GetMeOutput struct{ Body Me }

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
