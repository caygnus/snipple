package imports

import (
	"context"

	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/api"
	"github.com/omkar273/snipple/server/internal/api/dto"
	"github.com/omkar273/snipple/server/internal/auth"
	domain "github.com/omkar273/snipple/server/internal/domain/imports"
	svc "github.com/omkar273/snipple/server/internal/service/imports"
)

func Handlers(s *svc.Service) api.Handlers {
	return api.Handlers{
		CreateImport: createImport(s), ListImports: listImports(s), GetImport: getImport(s), ListPlatforms: listPlatforms(s),
	}
}

func createImport(s *svc.Service) func(context.Context, *dto.CreateImportInput) (*dto.CreateImportOutput, error) {
	return func(ctx context.Context, in *dto.CreateImportInput) (*dto.CreateImportOutput, error) {
		form := in.RawBody.Data()

		defer form.File.Close() //nolint:errcheck // a close failure on a read-only upload part changes nothing

		im, err := s.Create(ctx, auth.UserID(ctx), form.File, form.File.Size, form.File.Filename, form.Platform)
		if err != nil {
			return nil, err //nolint:wrapcheck // service errors are already classified
		}

		return &dto.CreateImportOutput{Body: toImport(im)}, nil
	}
}

func listImports(s *svc.Service) func(context.Context, *dto.ListImportsInput) (*dto.ListImportsOutput, error) {
	return func(ctx context.Context, _ *dto.ListImportsInput) (*dto.ListImportsOutput, error) {
		rows, err := s.List(ctx, auth.UserID(ctx))
		if err != nil {
			return nil, err //nolint:wrapcheck // service errors are already classified
		}

		return &dto.ListImportsOutput{Body: lo.Map(rows, func(r domain.Import, _ int) dto.Import { return toImport(r) })}, nil
	}
}

func getImport(s *svc.Service) func(context.Context, *dto.GetImportInput) (*dto.GetImportOutput, error) {
	return func(ctx context.Context, in *dto.GetImportInput) (*dto.GetImportOutput, error) {
		im, err := s.Get(ctx, auth.UserID(ctx), string(in.ID))
		if err != nil {
			return nil, err //nolint:wrapcheck // service errors are already classified
		}

		return &dto.GetImportOutput{Body: toImport(im)}, nil
	}
}

func listPlatforms(s *svc.Service) func(context.Context, *dto.ListPlatformsInput) (*dto.ListPlatformsOutput, error) {
	return func(context.Context, *dto.ListPlatformsInput) (*dto.ListPlatformsOutput, error) {
		return &dto.ListPlatformsOutput{Body: lo.Map(s.Platforms(), func(p svc.Platform, _ int) dto.PlatformInfo {
			return dto.PlatformInfo{Slug: p.Slug, Name: p.Name, IconURL: p.IconURL}
		})}, nil
	}
}

func toImport(i domain.Import) dto.Import {
	return dto.Import{
		ID: dto.ImportID(i.ID), Platform: i.Platform, Format: i.Format, Filename: i.Filename, Status: i.Status,
		Total: i.Total, Searchable: i.Searchable, Waiting: i.Waiting(), Failed: i.Failed, Error: i.Error,
		CreatedAt: i.CreatedAt, FinishedAt: i.FinishedAt,
	}
}
