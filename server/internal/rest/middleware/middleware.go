package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/analytics"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	"github.com/omkar273/snipple/server/internal/types"
)

const requestIDHeader = "X-Request-ID"

type statusWriter struct {
	http.ResponseWriter

	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func RequestLog(logger *zap.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			id := strings.NewReplacer("\n", "", "\r", "").Replace(r.Header.Get(requestIDHeader))
			if id == "" {
				id = newRequestID()
			}

			w.Header().Set(requestIDHeader, id)

			ctx, info := types.WithRequestInfo(r.Context(), id)
			sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}

			next.ServeHTTP(sw, r.WithContext(ctx))

			fields := []zap.Field{
				zap.String("request_id", id),
				zap.String("method", r.Method),
				zap.String("route", r.Pattern),
				zap.Int("status", sw.status),
				zap.Int64("duration_ms", time.Since(start).Milliseconds()),
			}
			if info.UserID != "" {
				fields = append(fields, zap.String("user_id", info.UserID))
			}

			logger.Info("http_request", fields...)
		})
	}
}

func newRequestID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)

	return hex.EncodeToString(b)
}

var errPanic = errors.New("panic")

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
	if err, ok := rec.(error); ok && errors.Is(err, http.ErrAbortHandler) {
		panic(rec) //nolint:forbidigo // ErrAbortHandler must keep unwinding
	}

	id := ""
	if info := types.RequestInfoFrom(r.Context()); info != nil {
		id = info.RequestID
	}

	logger.Error("panic_recovered", zap.String("request_id", id), zap.Any("panic", rec), zap.ByteString("stack", debug.Stack()))
	an.CaptureError(r.Context(), fmt.Errorf("%w: %v", errPanic, rec), map[string]string{"request_id": id})

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusInternalServerError)
	_ = json.NewEncoder(w).Encode(ierr.Respond(nil)) //nolint:errchkjson // the generic body has no details
}

func CORS(webOrigin string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if strings.HasPrefix(r.URL.Path, "/v1/") && (isExtension(origin) || origin == webOrigin) {
			h := w.Header()
			h.Add("Vary", "Origin")
			h.Set("Access-Control-Allow-Origin", origin)
			h.Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE")
			h.Set("Access-Control-Allow-Headers", "Authorization, Content-Type")

			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)

				return
			}
		}

		next.ServeHTTP(w, r)
	})
}

func isExtension(origin string) bool {
	return strings.HasPrefix(origin, "chrome-extension://") || strings.HasPrefix(origin, "moz-extension://")
}
