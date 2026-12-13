package middleware

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"go.uber.org/zap"

	"github.com/caygnus/snipple/server/internal/analytics"
	ierr "github.com/caygnus/snipple/server/internal/errors"
	"github.com/caygnus/snipple/server/internal/reqctx"
)

// UseErrorShape sends every API error through ierr.Respond; a 5xx is logged and reported, never shown.
// shortcut: Huma keeps these hooks global, so the last API built wins; fine for one API per process.
func UseErrorShape(an *analytics.Client, logger *zap.Logger) {
	huma.NewError = newError
	huma.NewErrorWithContext = func(ctx huma.Context, status int, msg string, errs ...error) huma.StatusError {
		var cause error
		if len(errs) > 0 {
			cause = errs[0]
		}

		if _, classified := errors.AsType[*ierr.Error](cause); classified {
			resp := ierr.Respond(cause)
			if resp.Status >= http.StatusInternalServerError {
				reportFailure(ctx, an, logger, cause)
			}

			return resp
		}

		if status >= http.StatusInternalServerError {
			reportFailure(ctx, an, logger, cause)
		}

		return newError(status, msg, errs...)
	}
}

// newError is Huma's own errors (validation, routing): the generic code for the status.
func newError(status int, msg string, errs ...error) huma.StatusError { //nolint:ireturn // the signature of huma.NewError
	if status >= http.StatusInternalServerError {
		return ierr.Respond(nil)
	}

	out := &ierr.APIError{Status: status, Code: ierr.ForStatus(status).String(), Message: msg}

	for _, err := range errs {
		var detail huma.ErrorDetailer

		if errors.As(err, &detail) {
			d := detail.ErrorDetail()
			out.Errors = append(out.Errors, ierr.Detail{Message: d.Message, Location: d.Location, Value: d.Value})
		} else if err != nil {
			out.Errors = append(out.Errors, ierr.Detail{Message: err.Error()})
		}
	}

	return out
}

func reportFailure(ctx huma.Context, an *analytics.Client, logger *zap.Logger, cause error) {
	id := ""
	if info := reqctx.From(ctx.Context()); info != nil {
		id = info.RequestID
	}

	logger.Error("api_failed", zap.String("request_id", id), zap.String("path", ctx.URL().Path), zap.String("error", goType(cause)))

	if cause != nil {
		an.CaptureError(ctx.Context(), cause, map[string]string{"request_id": id})
	}
}

// goType names the innermost error by its Go type, never by its text.
func goType(err error) string {
	for inner := errors.Unwrap(err); inner != nil; inner = errors.Unwrap(err) {
		err = inner
	}

	return fmt.Sprintf("%T", err)
}
