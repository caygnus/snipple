package export

import (
	"context"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/omkar273/snipple/server/internal/api"
	"github.com/omkar273/snipple/server/internal/api/dto"
	"github.com/omkar273/snipple/server/internal/auth"
	domain "github.com/omkar273/snipple/server/internal/domain/export"
	svc "github.com/omkar273/snipple/server/internal/service/export"
)

func Handlers(s svc.ExportService) api.Handlers { return api.Handlers{ExportData: exportData(s)} }

func exportData(s svc.ExportService) func(context.Context, *dto.ExportDataInput) (*huma.StreamResponse, error) {
	return func(ctx context.Context, in *dto.ExportDataInput) (*huma.StreamResponse, error) {
		userID, now := auth.UserID(ctx), time.Now().UTC()

		return &huma.StreamResponse{Body: func(hc huma.Context) {
			var (
				w    = hc.BodyWriter()
				sink domain.Sink
				mime string
			)

			if in.Format == "csv" {
				sink, mime = newCSV(w), "text/csv; charset=utf-8"
			} else {
				sink, mime = newJSON(w, now), "application/json"
			}

			hc.SetHeader("Content-Type", mime)
			hc.SetHeader("Content-Disposition", `attachment; filename="snipple-export-`+now.Format(time.DateOnly)+"."+in.Format+`"`)
			hc.SetHeader("Cache-Control", "no-store")

			_ = s.Export(ctx, userID, sink)
		}}, nil
	}
}
