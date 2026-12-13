// Package middleware holds the net/http middleware every mode shares.
package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"time"

	"go.uber.org/zap"

	"github.com/caygnus/snipple/server/internal/reqctx"
)

// requestIDHeader carries the id in and back out.
const requestIDHeader = "X-Request-ID"

// statusWriter remembers the status the handler wrote.
type statusWriter struct {
	http.ResponseWriter

	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

// Unwrap lets http.ResponseController reach the real writer.
func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// RequestLog gives each request an id, echoes it, and logs one http_request line
// when the handler returns. user_id comes from the reqctx holder that auth fills.
func RequestLog(logger *zap.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			id := r.Header.Get(requestIDHeader)
			if id == "" {
				id = newRequestID()
			}

			w.Header().Set(requestIDHeader, id)

			ctx, info := reqctx.With(r.Context(), id)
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

// newRequestID is 16 random bytes in hex.
func newRequestID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b) // never fails on supported platforms

	return hex.EncodeToString(b)
}
