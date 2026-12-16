package v1

import (
	"context"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/omkar273/snipple/server/internal/api/dto"
	domain "github.com/omkar273/snipple/server/internal/domain/export"
	svc "github.com/omkar273/snipple/server/internal/service/export"
)

type ExportHandler struct{ service svc.ExportService }

func NewExportHandler(service svc.ExportService) *ExportHandler {
	return &ExportHandler{service: service}
}

func (h *ExportHandler) Export(ctx context.Context, in *dto.ExportDataInput) (*huma.StreamResponse, error) {
	now := time.Now().UTC()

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

		_ = h.service.Export(ctx, sink)
	}}, nil
}
