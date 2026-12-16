package fetch

import (
	"context"
	"errors"
	"strings"

	"github.com/samber/lo"
)

func classify(exit error, stderr string, t Target) (blocked bool, reason BlockReason, code ErrorCode) { //nolint:nonamedreturns // the results are documented by name
	if t.Blocked != nil && t.Blocked(stderr) {
		return true, BlockPlatform, ""
	}

	low := strings.ToLower(stderr)
	has := func(subs ...string) bool {
		return lo.SomeBy(subs, func(s string) bool { return strings.Contains(low, strings.ToLower(s)) })
	}

	switch {
	case has("HTTP Error 429"):
		return true, BlockRateLimited, ""
	case has("Private video", "This video is private", "login required", "This account is private"):
		return false, "", ErrPrivate
	case has("Video unavailable", "has been removed", "HTTP Error 404", "does not exist", "content isn't available"):
		return false, "", ErrGone
	case has("Unsupported URL", "No suitable extractor"):
		return false, "", ErrUnsupported
	case has("larger than max-filesize"):
		return false, "", ErrTooLarge
	case errors.Is(exit, context.DeadlineExceeded):
		return false, "", ErrTimeout
	default:
		return false, "", ErrFetchFailed
	}
}
