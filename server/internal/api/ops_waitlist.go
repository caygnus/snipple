package api

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

func JoinWaitlistOp() huma.Operation {
	return op("joinWaitlist", http.MethodPost, "/v1/waitlist/ios", "waitlist", "Join the iPhone waitlist",
		public, status(http.StatusAccepted), maxBody(4*1024),
		errs("404 `waitlist_disabled`, 429 `rate_limited`, 502 `upstream_failed`",
			http.StatusNotFound, http.StatusTooManyRequests, http.StatusBadGateway))
}

func registerWaitlist(api huma.API, h Handlers) {
	reg(api, JoinWaitlistOp(), h.JoinWaitlist)
}
