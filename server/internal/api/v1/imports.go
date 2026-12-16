package v1

import (
	"context"

	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/api/dto"
	domain "github.com/omkar273/snipple/server/internal/domain/imports"
	svc "github.com/omkar273/snipple/server/internal/service/imports"
)

type ImportHandler struct{ service svc.ImportService }

func NewImportHandler(service svc.ImportService) *ImportHandler {
	return &ImportHandler{service: service}
}

func (h *ImportHandler) Create(ctx context.Context, in *dto.CreateImportInput) (*dto.CreateImportOutput, error) {
	form := in.RawBody.Data()

	defer form.File.Close() //nolint:errcheck // a close failure on a read-only upload part changes nothing

	im, err := h.service.Create(ctx, form)
	if err != nil {
		return nil, err
	}

	return &dto.CreateImportOutput{Body: toImport(*im)}, nil
}

func (h *ImportHandler) List(ctx context.Context, _ *dto.ListImportsInput) (*dto.ListImportsOutput, error) {
	rows, err := h.service.List(ctx)
	if err != nil {
		return nil, err
	}

	return &dto.ListImportsOutput{Body: lo.Map(rows, func(r domain.Import, _ int) dto.Import { return toImport(r) })}, nil
}

func (h *ImportHandler) Get(ctx context.Context, in *dto.GetImportInput) (*dto.GetImportOutput, error) {
	im, err := h.service.Get(ctx, string(in.ID))
	if err != nil {
		return nil, err
	}

	return &dto.GetImportOutput{Body: toImport(*im)}, nil
}

func (h *ImportHandler) ListPlatforms(context.Context, *dto.ListPlatformsInput) (*dto.ListPlatformsOutput, error) {
	return &dto.ListPlatformsOutput{Body: lo.Map(h.service.Platforms(), func(p svc.Platform, _ int) dto.PlatformInfo {
		return dto.PlatformInfo{Slug: p.Slug, Name: p.Name, IconURL: p.IconURL}
	})}, nil
}

func toImport(i domain.Import) dto.Import {
	return dto.Import{
		ID: dto.ImportID(i.ID), Platform: i.Platform, Format: i.Format, Filename: i.Filename, Status: i.Status,
		Total: i.Total, Searchable: i.Searchable, Waiting: i.Waiting(), Failed: i.Failed, Error: i.Error,
		CreatedAt: i.CreatedAt, FinishedAt: i.FinishedAt,
	}
}
