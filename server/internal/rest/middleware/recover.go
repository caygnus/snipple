package middleware

import (
	"errors"
	"fmt"
	"net/http"
	"runtime/debug"

	"go.uber.org/zap"

	"github.com/caygnus/snipple/server/internal/analytics"
	"github.com/caygnus/snipple/server/internal/reqctx"
)

// internalError is the A-03 error shape, written as literal JSON because the contract package comes later.
const internalError = `{"status":500,"code":"internal_error","message":"internal error"}`

// errPanic wraps a recovered panic value so it can be reported as an error.
var errPanic = errors.New("panic")

// Recover turns a panic into a logged, reported, generic 500. It sits inside RequestLog.
func Recover(an *analytics.Client, logger *zap.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					report(w, r, an, logger, rec)
				}
			}()

			next.ServeHTTP(w, r)
		})
	}
}

func report(w http.ResponseWriter, r *http.Request, an *analytics.Client, logger *zap.Logger, rec any) {
	// net/http's own signal to drop the connection, not a failure.
	if err, ok := rec.(error); ok && errors.Is(err, http.ErrAbortHandler) {
		panic(rec) //nolint:forbidigo // ErrAbortHandler must keep unwinding
	}

	id := ""
	if info := reqctx.From(r.Context()); info != nil {
		id = info.RequestID
	}

	logger.Error("panic_recovered", zap.String("request_id", id), zap.Any("panic", rec), zap.ByteString("stack", debug.Stack()))
	an.CaptureError(r.Context(), fmt.Errorf("%w: %v", errPanic, rec), map[string]string{"request_id": id})

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusInternalServerError)
	_, _ = w.Write([]byte(internalError))
}
