package waitlist

import (
	"context"
	"strings"

	"golang.org/x/time/rate"

	"github.com/omkar273/snipple/server/internal/api/dto"
	"github.com/omkar273/snipple/server/internal/config"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	"github.com/omkar273/snipple/server/pkg/resend"
)

type WaitlistService interface {
	Enabled() bool
	JoinIOS(ctx context.Context, req dto.JoinWaitlistRequest) error
}

type waitlistService struct {
	contacts  *resend.Client
	segmentID string
	limiter   *rate.Limiter
}

func NewWaitlistService(contacts *resend.Client, cfg *config.Configuration) WaitlistService {
	perMinute := cfg.Waitlist.JoinsPerMinute

	return &waitlistService{
		contacts:  contacts,
		segmentID: cfg.Waitlist.IOSSegmentID,
		limiter:   rate.NewLimiter(rate.Limit(perMinute)/60, perMinute),
	}
}

func (s *waitlistService) Enabled() bool { return s.contacts.Enabled() && s.segmentID != "" }

func (s *waitlistService) JoinIOS(ctx context.Context, req dto.JoinWaitlistRequest) error {
	if req.Website != "" {
		return nil
	}

	if !s.Enabled() {
		return ierr.New(ierr.CodeWaitlistDisabled, "the waitlist is not open")
	}

	if !s.limiter.Allow() {
		return ierr.New(ierr.CodeRateLimited, "too many sign-ups, try again in a minute")
	}

	err := s.contacts.AddToSegment(ctx, strings.ToLower(strings.TrimSpace(req.Email)), s.segmentID)
	if err != nil {
		return ierr.Wrap(err, ierr.CodeUpstreamFailed, "could not add you to the waitlist")
	}

	return nil
}
