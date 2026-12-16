package waitlist

import (
	"context"

	"github.com/omkar273/snipple/server/internal/api"
	"github.com/omkar273/snipple/server/internal/api/dto"
	svc "github.com/omkar273/snipple/server/internal/service/waitlist"
)

func Handlers(s svc.WaitlistService) api.Handlers { return api.Handlers{JoinWaitlist: joinWaitlist(s)} }

func joinWaitlist(s svc.WaitlistService) func(context.Context, *dto.JoinWaitlistInput) (*dto.JoinWaitlistOutput, error) {
	return func(ctx context.Context, in *dto.JoinWaitlistInput) (*dto.JoinWaitlistOutput, error) {
		if in.Body.Website != "" {
			return &dto.JoinWaitlistOutput{}, nil
		}

		if err := s.JoinIOS(ctx, in.Body.Email); err != nil {
			return nil, err
		}

		return &dto.JoinWaitlistOutput{}, nil
	}
}
