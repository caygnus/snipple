package dto

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"go.uber.org/zap"

	"github.com/caygnus/snipple/server/internal/analytics"
	"github.com/caygnus/snipple/server/internal/reqctx"
)

// APIError is every error body: {status, code, message, errors}.
type APIError struct {
	Status  int                 `json:"status"`
	Code    string              `json:"code"`
	Message string              `json:"message"`
	Errors  []*huma.ErrorDetail `json:"errors,omitempty"`
}

func (e *APIError) Error() string  { return e.Message }
func (e *APIError) GetStatus() int { return e.Status }

// Err is what a handler returns for a specific code, so clients can branch on it.
func Err(status int, code, message string) error {
	return &APIError{Status: status, Code: code, Message: message}
}

// codeOf is the snake-case status text: 404 is not_found.
func codeOf(status int) string {
	return strings.ReplaceAll(strings.ToLower(http.StatusText(status)), " ", "_")
}

// UseErrorShape makes every error an APIError; a 5xx body hides its cause, which is logged as api_failed and sent to PostHog.
// shortcut: Huma keeps these hooks global, so the last API built wins; fine for one API per process.
func UseErrorShape(an *analytics.Client, logger *zap.Logger) {
	huma.NewError = func(status int, msg string, errs ...error) huma.StatusError {
		if status >= http.StatusInternalServerError {
			return &APIError{Status: status, Code: "internal_error", Message: "internal error"}
		}

		out := &APIError{Status: status, Code: codeOf(status), Message: msg}

		for _, err := range errs {
			var detail huma.ErrorDetailer

			if errors.As(err, &detail) {
				out.Errors = append(out.Errors, detail.ErrorDetail())
			} else if err != nil {
				out.Errors = append(out.Errors, &huma.ErrorDetail{Message: err.Error()})
			}
		}

		return out
	}

	huma.NewErrorWithContext = func(ctx huma.Context, status int, msg string, errs ...error) huma.StatusError {
		if status >= http.StatusInternalServerError {
			var cause error
			if len(errs) > 0 {
				cause = errs[0]
			}

			reportFailure(ctx, an, logger, cause)
		}

		return huma.NewError(status, msg, errs...)
	}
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
