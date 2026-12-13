package app_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	"github.com/caygnus/snipple/server/internal/app"
	"github.com/caygnus/snipple/server/internal/reqctx"
)

func jsonDecode(b []byte, v any) error { return json.Unmarshal(b, v) }

// serve runs one GET /healthz through RequestLog around inner and returns the log entries and response.
func serve(t *testing.T, inner http.HandlerFunc, header string) (*observer.ObservedLogs, *httptest.ResponseRecorder) {
	t.Helper()

	core, logs := observer.New(zap.InfoLevel)
	mux := http.NewServeMux()
	mux.Handle("GET /healthz", app.RequestLog(zap.New(core))(inner))

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/healthz", nil)
	if header != "" {
		req.Header.Set("X-Request-ID", header)
	}

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	return logs, rec
}

func TestRequestLogFields(t *testing.T) {
	logs, rec := serve(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }, "req-123")

	entries := logs.FilterMessage("http_request").All()
	if len(entries) != 1 {
		t.Fatalf("want one http_request entry, got %d", len(entries))
	}

	f := entries[0].ContextMap()
	if f["request_id"] != "req-123" || f["route"] != "GET /healthz" || f["method"] != "GET" || f["status"] != int64(200) {
		t.Fatalf("fields = %v", f)
	}

	if _, ok := f["duration_ms"]; !ok {
		t.Fatal("duration_ms missing")
	}

	if rec.Header().Get("X-Request-ID") != "req-123" {
		t.Fatalf("X-Request-ID not echoed: %q", rec.Header().Get("X-Request-ID"))
	}
}

func TestRequestLogGeneratesID(t *testing.T) {
	_, rec := serve(t, func(http.ResponseWriter, *http.Request) {}, "")

	if got := rec.Header().Get("X-Request-ID"); len(got) != 32 {
		t.Fatalf("generated id = %q, want 32 hex chars", got)
	}
}

func TestRequestLogUserFromHolder(t *testing.T) {
	logs, _ := serve(t, func(_ http.ResponseWriter, r *http.Request) { reqctx.From(r.Context()).UserID = "u-1" }, "")

	if got := logs.All()[0].ContextMap()["user_id"]; got != "u-1" {
		t.Fatalf("user_id = %v", got)
	}

	logs, _ = serve(t, func(http.ResponseWriter, *http.Request) {}, "")
	if _, ok := logs.All()[0].ContextMap()["user_id"]; ok {
		t.Fatal("user_id must be omitted when empty")
	}
}
